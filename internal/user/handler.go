// Package user serves the authenticated user profile endpoints (Stage-12B).
package user

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/sqlc-dev/pqtype"

	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
	"github.com/townandsea/townandsea/internal/storage"
	"github.com/townandsea/townandsea/internal/users"
)

// Handler serves authenticated user profile endpoints.
type Handler struct {
	q       *db.Queries
	cfg     *config.Config
	storage storage.Storage
	urls    *storage.URLResolver
}

func NewHandler(q *db.Queries, cfg *config.Config, st storage.Storage) *Handler {
	if st == nil {
		st = storage.Disabled{}
	}
	return &Handler{q: q, cfg: cfg, storage: st, urls: cfg.URLResolver(st)}
}

// avatarURL maps a stored avatar reference (a key, or a legacy public URL) to
// a fetchable URL: the public base when configured, otherwise a presigned URL
// (Stage-15). ?og=1 is not honored here — standard TTL for account pages.
func (h *Handler) avatarURL(ctx context.Context, stored string) string {
	return h.urls.ResolveStored(ctx, stored)
}

// --- Request / Response types ---

type meResponse struct {
	ID          string      `json:"id"`
	Email       string      `json:"email"`
	Name        string      `json:"name"`
	Role        string      `json:"role"`
	Slug        string      `json:"slug,omitempty"`
	Bio         string      `json:"bio,omitempty"`
	SocialLinks interface{} `json:"social_links,omitempty"`
	AvatarURL   string      `json:"avatar_url,omitempty"`
	CreatedAt   string      `json:"created_at"`
}

type patchMeRequest struct {
	Name        *string          `json:"name"`
	Bio         *string          `json:"bio"`
	SocialLinks *json.RawMessage `json:"social_links"`
	Slug        *string          `json:"slug"`
}

// GetMe GET /api/v1/users/me — authenticated
func (h *Handler) GetMe(c echo.Context) error {
	userID := authUserID(c)
	if userID == uuid.Nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}

	user, err := h.q.GetUserByID(c.Request().Context(), userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return observe.RespondError(c, http.StatusNotFound, "user not found", err)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "failed to load user", err)
	}

	return c.JSON(http.StatusOK, meResponse{
		ID:          user.ID.String(),
		Email:       user.Email,
		Name:        user.Name,
		Role:        user.Role,
		Slug:        nullToEmpty(user.Slug),
		Bio:         nullToEmpty(user.Bio),
		SocialLinks: nullSocialLinks(user.SocialLinks),
		AvatarURL:   h.avatarURL(c.Request().Context(), nullToEmpty(user.AvatarUrl)),
		CreatedAt:   user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

// PatchMe PATCH /api/v1/users/me — authenticated
func (h *Handler) PatchMe(c echo.Context) error {
	userID := authUserID(c)
	if userID == uuid.Nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}

	var req patchMeRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}

	// Load current user
	user, err := h.q.GetUserByID(c.Request().Context(), userID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to load user", err)
	}

	// Apply updates
	name := user.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if name == "" {
			return observe.RespondError(c, http.StatusBadRequest, "name must not be empty", nil)
		}
	}

	bio := user.Bio
	if req.Bio != nil {
		bio = sql.NullString{String: *req.Bio, Valid: *req.Bio != ""}
	}

	socialLinks := user.SocialLinks
	if req.SocialLinks != nil {
		socialLinks = pqtype.NullRawMessage{RawMessage: *req.SocialLinks, Valid: true}
	}

	// Slug update (agents/admins only)
	if req.Slug != nil && (user.Role == "agent" || user.Role == "admin") {
		newSlug := strings.TrimSpace(strings.ToLower(*req.Slug))
		if newSlug == "" {
			return observe.RespondError(c, http.StatusBadRequest, "slug must not be empty", nil)
		}

		if err := users.ValidateSlug(newSlug); err != nil {
			return observe.RespondError(c, http.StatusBadRequest, err.Error(), nil)
		}

		// If slug changed, handle redirect
		if user.Slug.String != newSlug {
			// Check collision
			exists, err := h.q.SlugExists(c.Request().Context(), sql.NullString{String: newSlug, Valid: true})
			if err != nil {
				return observe.RespondError(c, http.StatusInternalServerError, "failed to check slug", err)
			}
			if exists {
				return observe.RespondError(c, http.StatusConflict, "slug already taken", nil)
			}

			// Insert redirect for old slug
			if user.Slug.Valid {
				expiresAt := time.Now().AddDate(0, 0, h.cfg.SlugRedirectDays)
				if err := h.q.InsertSlugRedirect(c.Request().Context(), db.InsertSlugRedirectParams{
					OldSlug:   user.Slug.String,
					UserID:    user.ID,
					ExpiresAt: expiresAt,
				}); err != nil {
					slog.Error("user: failed to insert slug redirect", "error", err.Error(), "old_slug", user.Slug.String)
				}
			}

			// Update slug
			if err := h.q.UpdateUserSlug(c.Request().Context(), db.UpdateUserSlugParams{
				ID:   user.ID,
				Slug: sql.NullString{String: newSlug, Valid: true},
			}); err != nil {
				return observe.RespondError(c, http.StatusInternalServerError, "failed to update slug", err)
			}
		}
	}

	// Update profile
	if err := h.q.UpdateUserProfile(c.Request().Context(), db.UpdateUserProfileParams{
		ID:          user.ID,
		Name:        name,
		Bio:         bio,
		SocialLinks: socialLinks,
	}); err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to update profile", err)
	}

	// Reload and return
	updated, err := h.q.GetUserByID(c.Request().Context(), user.ID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to reload user", err)
	}

	return c.JSON(http.StatusOK, meResponse{
		ID:          updated.ID.String(),
		Email:       updated.Email,
		Name:        updated.Name,
		Role:        updated.Role,
		Slug:        nullToEmpty(updated.Slug),
		Bio:         nullToEmpty(updated.Bio),
		SocialLinks: nullSocialLinks(updated.SocialLinks),
		AvatarURL:   h.avatarURL(c.Request().Context(), nullToEmpty(updated.AvatarUrl)),
		CreatedAt:   updated.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

// UploadAvatar POST /api/v1/users/me/avatar — authenticated, multipart
func (h *Handler) UploadAvatar(c echo.Context) error {
	userID := authUserID(c)
	if userID == uuid.Nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}

	// Check storage is configured
	if _, ok := h.storage.(storage.Disabled); ok {
		return observe.RespondError(c, http.StatusNotImplemented, "object storage is not configured", nil)
	}

	// Parse multipart form (max 10MB)
	if err := c.Request().ParseMultipartForm(10 << 20); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "failed to parse form", err)
	}

	file, header, err := c.Request().FormFile("avatar")
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "avatar file required", err)
	}
	defer file.Close()

	// Validate content type
	contentType := header.Header.Get("Content-Type")
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}
	if !allowedTypes[contentType] {
		return observe.RespondError(c, http.StatusBadRequest, "only JPEG, PNG, and WebP images are allowed", nil)
	}

	// Determine extension
	ext := ".jpg"
	switch contentType {
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	}

	// Storage key
	key := fmt.Sprintf("avatars/%s/avatar%s", userID.String(), ext)

	// Load current user to check for existing avatar
	user, err := h.q.GetUserByID(c.Request().Context(), userID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to load user", err)
	}

	// Delete old avatar if exists
	if user.AvatarUrl.Valid && user.AvatarUrl.String != "" {
		oldKey := storage.KeyFromStoredValue(user.AvatarUrl.String)
		if oldKey != "" {
			_ = h.storage.Delete(c.Request().Context(), oldKey)
		}
	}

	// Upload new avatar
	stored, err := h.storage.Put(c.Request().Context(), key, file, contentType)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to upload avatar", err)
	}

	// Update user record
	if err := h.q.UpdateUserAvatar(c.Request().Context(), db.UpdateUserAvatarParams{
		ID:        userID,
		AvatarUrl: sql.NullString{String: stored, Valid: true},
	}); err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to update avatar", err)
	}

	return c.JSON(http.StatusOK, map[string]string{"avatar_url": h.avatarURL(c.Request().Context(), stored)})
}

// DeleteAvatar DELETE /api/v1/users/me/avatar — authenticated
func (h *Handler) DeleteAvatar(c echo.Context) error {
	userID := authUserID(c)
	if userID == uuid.Nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}

	user, err := h.q.GetUserByID(c.Request().Context(), userID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to load user", err)
	}

	if !user.AvatarUrl.Valid || user.AvatarUrl.String == "" {
		return observe.RespondError(c, http.StatusNotFound, "no avatar to delete", nil)
	}

	// Delete from storage
	oldKey := storage.KeyFromStoredValue(user.AvatarUrl.String)
	if oldKey != "" {
		_ = h.storage.Delete(c.Request().Context(), oldKey)
	}

	// Clear column
	if err := h.q.UpdateUserAvatar(c.Request().Context(), db.UpdateUserAvatarParams{
		ID:        userID,
		AvatarUrl: sql.NullString{},
	}); err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to clear avatar", err)
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "avatar deleted"})
}

// --- Helpers ---

// authUserID extracts the user ID from the request context (set by auth middleware).
// SessionMiddleware stores user_id as string; also handles uuid.UUID for test contexts.
func authUserID(c echo.Context) uuid.UUID {
	v := c.Get("user_id")
	if v == nil {
		return uuid.Nil
	}
	switch id := v.(type) {
	case uuid.UUID:
		return id
	case string:
		parsed, err := uuid.Parse(id)
		if err != nil {
			return uuid.Nil
		}
		return parsed
	}
	return uuid.Nil
}

func nullToEmpty(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func nullSocialLinks(n pqtype.NullRawMessage) interface{} {
	if n.Valid {
		var v interface{}
		if err := json.Unmarshal(n.RawMessage, &v); err == nil {
			return v
		}
		return n.RawMessage
	}
	return nil
}
