package observe

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/labstack/echo/v4"
)

// DefaultFlushTimeout bounds Sentry delivery during graceful shutdown —
// well inside main's 10s shutdown budget, so shutdown can never hang on it.
const DefaultFlushTimeout = 2 * time.Second

// sentryEnabled is set once at startup by InitSentry. All report paths check
// it first: with no DSN, Sentry calls are a no-op and the app behaves
// identically (no dials, no delays, no crashes).
var sentryEnabled = false

// InitSentry initializes the Sentry SDK if dsn is non-empty. Fire-and-forget
// by construction: sentry-go's default transport enqueues events on a
// buffered channel drained by a background worker (see transport.go
// HTTPTransport: buffer + `go t.worker()`), so CaptureException never blocks
// request handling. FlushOnShutdown bounds final delivery instead.
func InitSentry(dsn, env string) {
	if dsn == "" {
		return
	}
	if err := sentry.Init(sentry.ClientOptions{
		Dsn:              dsn,
		Environment:      env,
		TracesSampleRate: 0, // error tracking only; no performance/APM scope creep
	}); err != nil {
		slog.Warn("sentry init failed, continuing without reporting", "error", err.Error())
		return
	}
	sentryEnabled = true
}

// FlushOnShutdown gives buffered Sentry events a bounded window to deliver
// during graceful shutdown. Call from server.Shutdown only.
func FlushOnShutdown() {
	if sentryEnabled {
		sentry.Flush(DefaultFlushTimeout)
	}
}

// ReportError captures err to Sentry with safe context only: request ID,
// route, method, and user ID. NEVER passwords, session tokens, keys, or
// request bodies — callers pass err values that may wrap DB errors (which
// contain no secrets in this codebase), and no other context is attached.
// No-op unless InitSentry succeeded. Never blocks (async transport), never
// returns an error, never panics.
func ReportError(c echo.Context, err error) {
	if !sentryEnabled || err == nil {
		return
	}
	func() {
		defer func() { _ = recover() }()
		hub := sentry.CurrentHub().Clone()
		hub.ConfigureScope(func(scope *sentry.Scope) {
			scope.SetTag("request_id", RequestID(c))
			if c != nil {
				scope.SetTag("route", c.Path())
				scope.SetTag("method", c.Request().Method)
				if uid := userID(c); uid != "" {
					scope.SetUser(sentry.User{ID: uid})
				}
			}
		})
		hub.CaptureException(err)
	}()
}

// ReportPanic captures a recovered panic with its stack trace. Same
// no-op/no-block/no-secret guarantees as ReportError.
func ReportPanic(c echo.Context, r interface{}, stack []byte) {
	if !sentryEnabled {
		return
	}
	func() {
		defer func() { _ = recover() }()
		hub := sentry.CurrentHub().Clone()
		hub.ConfigureScope(func(scope *sentry.Scope) {
			scope.SetTag("request_id", RequestID(c))
			if c != nil {
				scope.SetTag("route", c.Path())
			}
			scope.SetContext("panic", sentry.Context{"stacktrace": string(stack)})
		})
		hub.CaptureException(fmt.Errorf("panic: %v", r))
	}()
}

// Recover is a panic-recovery middleware mirroring Echo's
// middleware.Recover() behavior exactly (same err conversion, same
// c.Error(err) delegation → byte-identical safe response via Echo's default
// HTTPErrorHandler), with two additions: a structured slog error line and a
// Sentry report with stack trace. It replaces middleware.Recover() in
// server setup; do not run both.
func Recover() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (returnErr error) {
			defer func() {
				if r := recover(); r != nil {
					if r == http.ErrAbortHandler {
						panic(r)
					}
					err, ok := r.(error)
					if !ok {
						err = fmt.Errorf("%v", r)
					}
					stack := debug.Stack()
					slog.Error("panic recovered",
						"request_id", RequestID(c),
						"route", c.Path(),
						"error", err.Error(),
						"stacktrace", string(stack),
					)
					ReportPanic(c, r, stack)
					c.Error(err)
				}
			}()
			return next(c)
		}
	}
}
