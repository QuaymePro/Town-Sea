package auth

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
)

const ContextUserKey = "auth_user"

// AuthUser is the authenticated user attached to context.
type AuthUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

// SessionMiddleware resolves session cookie → user, refreshes sliding expiry.
// It does NOT block unauthenticated requests; use RequireAuth / RequireRole to enforce.
// For convenience, it attaches user to context when session is valid.
func SessionMiddleware(q *db.Queries, cfg *config.Config) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cookie, err := c.Cookie(SessionCookieName)
			if err != nil || cookie.Value == "" {
				return next(c)
			}
			tokenHash := HashToken(cookie.Value)
			row, err := q.GetSessionByTokenHash(c.Request().Context(), tokenHash)
			if err != nil {
				if err == sql.ErrNoRows {
					ClearSessionCookie(c, CookieSecureForEnv(cfg.Environment))
					return next(c)
				}
				return next(c)
			}
			// Check expiry
			if time.Now().After(row.ExpiresAt) {
				_ = q.DeleteSession(c.Request().Context(), tokenHash)
				ClearSessionCookie(c, CookieSecureForEnv(cfg.Environment))
				return next(c)
			}
			// Stage-11C: reject deactivated users — kill session, clear cookie.
			if row.DeactivatedAt.Valid {
				_ = q.DeleteSession(c.Request().Context(), tokenHash)
				ClearSessionCookie(c, CookieSecureForEnv(cfg.Environment))
				return next(c)
			}
			// Sliding window: extend expiry on successful resolution
			newExpiry := time.Now().Add(SessionDuration)
			_ = q.UpdateSessionExpiry(c.Request().Context(), db.UpdateSessionExpiryParams{
				TokenHash: tokenHash,
				ExpiresAt: newExpiry,
			})
			// Refresh cookie
			SetSessionCookie(c, cookie.Value, CookieSecureForEnv(cfg.Environment))

			u := AuthUser{
				ID:    row.UserIDFk.String(),
				Email: row.Email,
				Name:  row.Name,
				Role:  row.Role,
			}
			c.Set(ContextUserKey, &u)
			// Also set user_id for convenience
			c.Set("user_id", row.UserIDFk.String())
			return next(c)
		}
	}
}

// CurrentUser returns authenticated user from context, or nil if not authenticated.
func CurrentUser(c echo.Context) *AuthUser {
	v := c.Get(ContextUserKey)
	if v == nil {
		return nil
	}
	if u, ok := v.(*AuthUser); ok {
		return u
	}
	return nil
}

// GetAuthID exposes just the user ID for logging context. It exists so the
// observe package (which auth does not import, to avoid a dependency cycle)
// can attach user_id to error logs via interface assertion. Additively defined;
// no existing behavior changes.
func (u *AuthUser) GetAuthID() string {
	if u == nil {
		return ""
	}
	return u.ID
}

// RequireAuth middleware rejects requests with no valid session (401).
func RequireAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if CurrentUser(c) == nil {
				return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
			}
			return next(c)
		}
	}
}

// RequireRole middleware rejects if user role not in allowed list.
// Returns 401 if unauthenticated, 403 if role not allowed.
func RequireRole(allowed ...string) echo.MiddlewareFunc {
	allowedSet := make(map[string]bool, len(allowed))
	for _, r := range allowed {
		allowedSet[strings.ToLower(r)] = true
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			u := CurrentUser(c)
			if u == nil {
				return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
			}
			if !allowedSet[strings.ToLower(u.Role)] {
				return observe.RespondError(c, http.StatusForbidden, "forbidden", nil)
			}
			return next(c)
		}
	}
}
