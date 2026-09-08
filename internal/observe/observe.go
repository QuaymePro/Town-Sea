// Package observe provides the Stage-08 observability foundation: structured
// logging (log/slog), per-request correlation IDs, a centralized
// error-response helper every handler must use, and Sentry reporting.
//
// Design rule for this package: it must never change what the client sees.
// RespondError returns byte-identical JSON to the ad hoc c.JSON calls it
// replaces; the X-Request-ID response header is purely additive.
package observe

import (
	"context"
	"log/slog"
	"os"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// RequestIDKey is the Echo context key holding the request ID. The same ID
// is also stored in the request's context.Context (see ctxKey) so code that
// only has a ctx (e.g. background workers) can correlate too.
const RequestIDKey = "request_id"

// ResponseHeader is the additive response header exposing the request ID.
// New header only — no existing field, status, or message is touched.
const ResponseHeader = "X-Request-ID"

// UnknownID is reported when no request ID is present (background work).
const UnknownID = "unknown"

type ctxKey struct{}

// Init configures the process-wide slog default: JSON output (matching the
// existing JSON access-log style), Debug level in development, Info above.
func Init(env string) {
	level := slog.LevelInfo
	if env == "development" {
		level = slog.LevelDebug
	}
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(h))
}

// RequestIDMiddleware assigns a unique ID per request, exposes it via the
// X-Request-ID response header, and stores it on both the Echo context and
// the request context. Register FIRST so the access logger (which logs after
// next() returns) and all downstream handlers see it.
func RequestIDMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			id, err := uuid.NewV7()
			idStr := UnknownID
			if err == nil {
				idStr = id.String()
			}
			c.Response().Header().Set(ResponseHeader, idStr)
			c.Set(RequestIDKey, idStr)
			c.SetRequest(c.Request().WithContext(
				context.WithValue(c.Request().Context(), ctxKey{}, idStr),
			))
			return next(c)
		}
	}
}

// RequestID returns the request ID for an Echo context, or UnknownID.
func RequestID(c echo.Context) string {
	if c == nil {
		return UnknownID
	}
	if v, ok := c.Get(RequestIDKey).(string); ok && v != "" {
		return v
	}
	return RequestIDFromContext(c.Request().Context())
}

// RequestIDFromContext returns the request ID for a stdlib context, or
// UnknownID (e.g. background processor work outside any request).
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return UnknownID
	}
	if v, ok := ctx.Value(ctxKey{}).(string); ok && v != "" {
		return v
	}
	return UnknownID
}
