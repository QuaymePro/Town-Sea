package auth

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
	userspkg "github.com/townandsea/townandsea/internal/users"
)

type Handler struct {
	q   *db.Queries
	cfg *config.Config
}

func NewHandler(q *db.Queries, cfg *config.Config) *Handler {
	return &Handler{q: q, cfg: cfg}
}

// --- Request / Response types ---

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type createUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

type userResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

func toUserResponse(u db.User) userResponse {
	return userResponse{ID: u.ID.String(), Email: u.Email, Name: u.Name, Role: u.Role}
}

func isValidRole(r string) bool {
	switch strings.ToLower(r) {
	case "admin", "agent", "client":
		return true
	}
	return false
}

func isValidEmail(email string) bool {
	email = strings.TrimSpace(email)
	if email == "" || len(email) > 254 {
		return false
	}
	// minimal check: contains @ and .
	at := strings.Index(email, "@")
	if at < 1 || at == len(email)-1 {
		return false
	}
	dot := strings.LastIndex(email, ".")
	if dot < at+2 {
		return false
	}
	return true
}

// Register POST /api/v1/auth/register — public, creates client user + auto-login
func (h *Handler) Register(c echo.Context) error {
	var req registerRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Name = strings.TrimSpace(req.Name)

	if !isValidEmail(req.Email) {
		return observe.RespondError(c, http.StatusBadRequest, "valid email is required", nil)
	}
	if req.Name == "" {
		return observe.RespondError(c, http.StatusBadRequest, "name is required", nil)
	}
	if len(req.Password) < 8 {
		return observe.RespondError(c, http.StatusBadRequest, "password must be at least 8 characters", nil)
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}

	user, err := h.q.CreateUser(c.Request().Context(), db.CreateUserParams{
		ID:           id,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         "client",
		Name:         req.Name,
	})
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return observe.RespondError(c, http.StatusConflict, "email already registered", err)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "failed to create user", err)
	}

	// Auto-login: create session and set cookie
	token, err := GenerateToken()
	if err != nil {
		// User created but session failed — still return user, client can login separately
		return c.JSON(http.StatusCreated, toUserResponse(user))
	}
	tokenHash := HashToken(token)
	_, err = h.q.CreateSession(c.Request().Context(), db.CreateSessionParams{
		TokenHash: tokenHash,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(SessionDuration),
	})
	if err != nil {
		return c.JSON(http.StatusCreated, toUserResponse(user))
	}
	SetSessionCookie(c, token, CookieSecureForEnv(h.cfg.Environment))

	return c.JSON(http.StatusCreated, toUserResponse(user))
}

// Login POST /api/v1/auth/login — public
func (h *Handler) Login(c echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Email == "" || req.Password == "" {
		return observe.RespondError(c, http.StatusUnauthorized, "invalid credentials", nil)
	}

	user, err := h.q.GetUserByEmail(c.Request().Context(), req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return observe.RespondError(c, http.StatusUnauthorized, "invalid credentials", nil)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}

	ok, err := VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		return observe.RespondError(c, http.StatusUnauthorized, "invalid credentials", err)
	}

	// Stage-11C: reject deactivated users at login.
	if user.DeactivatedAt.Valid {
		return observe.RespondError(c, http.StatusUnauthorized, "account deactivated", nil)
	}

	token, err := GenerateToken()
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	tokenHash := HashToken(token)
	_, err = h.q.CreateSession(c.Request().Context(), db.CreateSessionParams{
		TokenHash: tokenHash,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(SessionDuration),
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to create session", err)
	}
	SetSessionCookie(c, token, CookieSecureForEnv(h.cfg.Environment))

	return c.JSON(http.StatusOK, toUserResponse(user))
}

// Logout POST /api/v1/auth/logout
func (h *Handler) Logout(c echo.Context) error {
	cookie, err := c.Cookie(SessionCookieName)
	if err == nil && cookie.Value != "" {
		tokenHash := HashToken(cookie.Value)
		_ = h.q.DeleteSession(c.Request().Context(), tokenHash)
	}
	ClearSessionCookie(c, CookieSecureForEnv(h.cfg.Environment))
	return c.JSON(http.StatusOK, map[string]string{"message": "logged out"})
}

// Me GET /api/v1/auth/me — returns current user if authenticated
func (h *Handler) Me(c echo.Context) error {
	u := CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"user": u})
}

// AdminCreateUser POST /api/v1/admin/users — admin only
func (h *Handler) AdminCreateUser(c echo.Context) error {
	var req createUserRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Name = strings.TrimSpace(req.Name)
	req.Role = strings.TrimSpace(strings.ToLower(req.Role))

	if !isValidEmail(req.Email) {
		return observe.RespondError(c, http.StatusBadRequest, "valid email is required", nil)
	}
	if req.Name == "" {
		return observe.RespondError(c, http.StatusBadRequest, "name is required", nil)
	}
	if len(req.Password) < 8 {
		return observe.RespondError(c, http.StatusBadRequest, "password must be at least 8 characters", nil)
	}
	if !isValidRole(req.Role) {
		return observe.RespondError(c, http.StatusBadRequest, "role must be one of: admin, agent, client", nil)
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	user, err := h.q.CreateUser(c.Request().Context(), db.CreateUserParams{
		ID:           id,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         req.Role,
		Name:         req.Name,
	})
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return observe.RespondError(c, http.StatusConflict, "email already registered", err)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "failed to create user", err)
	}
	// Stage-12A: auto-generate slug for agents and admins.
	if req.Role == "agent" || req.Role == "admin" {
		slugExistsFn := func(slug string) (bool, error) {
			return h.q.SlugExists(c.Request().Context(), sql.NullString{String: slug, Valid: true})
		}
		if slug, err := userspkg.ResolveSlug(req.Name, slugExistsFn); err == nil && slug != "" {
			_ = h.q.UpdateUserSlug(c.Request().Context(), db.UpdateUserSlugParams{
				ID:   id,
				Slug: sql.NullString{String: slug, Valid: true},
			})
		}
	}
	return c.JSON(http.StatusCreated, toUserResponse(user))
}
