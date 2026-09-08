package observe

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

// authUserKey MUST equal auth.ContextUserKey. observe cannot import auth
// (auth imports observe for this helper — the reverse would cycle), so the
// key is duplicated here and pinned by TestAuthUserKeyPinned. If the keys
// ever diverge, user_id enrichment silently stops — safe failure mode, no
// behavior change.
const authUserKey = "auth_user"

// idProvider is satisfied by *auth.AuthUser via its GetAuthID method,
// letting observe read just the user ID without importing auth.
type idProvider interface {
	GetAuthID() string
}

func userID(c echo.Context) string {
	if v, ok := c.Get(authUserKey).(idProvider); ok {
		return v.GetAuthID()
	}
	return ""
}

// RespondError is the ONLY sanctioned way for handlers to return error
// responses. It:
//  1. logs via slog with request_id + route + method (+ user_id when an
//     authenticated user is present). Level is Error for 5xx, Debug for
//     anything below (client mistakes are not system failures).
//  2. reports to Sentry when status >= 500 AND err != nil (never for 4xx,
//     never secrets — see ReportError for the context audit).
//  3. returns c.JSON(status, {"error": clientMessage}) — byte-identical to
//     the ad hoc construction it replaces. err is never exposed.
//
// A nil err means "no underlying system failure" (e.g. validation): still
// logged at Debug with the client message for traceability, never Sentry.
func RespondError(c echo.Context, status int, clientMessage string, err error) error {
	attrs := []any{
		"request_id", RequestID(c),
		"route", c.Path(),
		"method", c.Request().Method,
	}
	if uid := userID(c); uid != "" {
		attrs = append(attrs, "user_id", uid)
	}
	if err != nil {
		attrs = append(attrs, "error", err.Error())
	} else {
		attrs = append(attrs, "client_message", clientMessage)
	}

	if status >= http.StatusInternalServerError {
		slog.Error("request failed", attrs...)
		if err != nil {
			ReportError(c, err)
		}
	} else {
		slog.Debug("request rejected", attrs...)
	}
	return c.JSON(status, map[string]string{"error": clientMessage})
}
