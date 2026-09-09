package observe

import (
	"log/slog"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
	sentryecho "github.com/getsentry/sentry-go/echo"
	"github.com/labstack/echo/v4"
)

// sentryEnabled is set once at startup by InitSentry. All report paths check
// it first: with no DSN, Sentry calls are a no-op and the app behaves
// identically (no dials, no delays, no crashes).
var sentryEnabled = false

// DefaultFlushTimeout bounds Sentry delivery during graceful shutdown —
// well inside main's 10s shutdown budget, so shutdown can never hang on it.
const DefaultFlushTimeout = 2 * time.Second

// sentryMiddlewareTimeout bounds per-event delivery waits. Only relevant
// when WaitForDelivery is true; we run false (fire-and-forget), so this is
// a harmless default.
const sentryMiddlewareTimeout = 2 * time.Second

// InitSentry initializes the Sentry SDK if dsn is non-empty. Fire-and-forget
// by construction: the Echo middleware is configured with WaitForDelivery
// false, and sentry-go's default transport enqueues events on a buffered
// channel drained by a background worker, so CaptureException never blocks
// request handling. BeforeSend scrubs secrets (below) synchronously in the
// caller — string ops on small maps only.
func InitSentry(dsn, env string) {
	if dsn == "" {
		return
	}
	if err := sentry.Init(sentry.ClientOptions{
		Dsn:              dsn,
		Environment:      env,
		TracesSampleRate: 0, // error tracking only; no performance/APM scope creep
		BeforeSend:       scrubEvent,
	}); err != nil {
		slog.Warn("sentry init failed, continuing without reporting", "error", err.Error())
		return
	}
	sentryEnabled = true
}

// scrubEvent strips anything secret-ish from an event before it leaves the
// process. Defense in depth on top of the SDK's own PII filtering (which
// collects cookies by default): session tokens ride in Cookie headers,
// credentials ride in Authorization headers and request bodies. Runs
// synchronously in the reporter — keep it to cheap map/string ops.
func scrubEvent(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
	if event == nil {
		return nil
	}
	if event.Request != nil {
		event.Request.Cookies = ""
		event.Request.Data = ""
		event.Request.QueryString = ""
		for k := range event.Request.Headers {
			switch strings.ToLower(k) {
			case "cookie", "set-cookie", "authorization", "proxy-authorization":
				delete(event.Request.Headers, k)
			}
		}
	}
	return event
}

// FlushOnShutdown gives buffered Sentry events a bounded window to deliver
// during graceful shutdown. Call from server.Shutdown only.
func FlushOnShutdown() {
	if sentryEnabled {
		sentry.Flush(DefaultFlushTimeout)
	}
}

// SentryMiddleware returns the official Echo integration: per-request hub,
// panic capture with stack traces, async delivery (WaitForDelivery false).
// Repanic is TRUE — the panic re-propagates to Echo's middleware.Recover
// (registered outer), which produces the exact same safe 500 response as
// today. Repanic:false would swallow the panic into an empty 200 —
// verified against the SDK source (recoverWithSentry returns nil error
// without re-panicking). Register AFTER middleware.Recover in code so the
// recover wrapper sits outside this middleware.
func SentryMiddleware() echo.MiddlewareFunc {
	return sentryecho.New(sentryecho.Options{
		Repanic:         true,
		WaitForDelivery: false,
		Timeout:         sentryMiddlewareTimeout,
	})
}

// ScrubEventForTest exposes scrubEvent to external test packages.
func ScrubEventForTest(event *sentry.Event) *sentry.Event {
	return scrubEvent(event, nil)
}

// hubFor returns the request-scoped hub installed by SentryMiddleware, or a
// throwaway clone of the global hub when absent (tests, background work).
// Cloning (never mutating the global hub's scope) keeps tags request-local.
func hubFor(c echo.Context) *sentry.Hub {
	if c != nil {
		if hub := sentryecho.GetHubFromContext(c); hub != nil {
			return hub
		}
	}
	return sentry.CurrentHub().Clone()
}

// ReportError captures err to Sentry with safe context only: request ID,
// route, method, and user ID. NEVER passwords, session tokens, keys, or
// request bodies — request-attached secrets are additionally stripped by
// scrubEvent. No-op unless InitSentry succeeded. Never blocks (async
// transport), never returns an error, never panics.
func ReportError(c echo.Context, err error) {
	if !sentryEnabled || err == nil {
		return
	}
	func() {
		defer func() { _ = recover() }()
		hub := hubFor(c)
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
