// Package ratelimit provides in-memory per-IP token-bucket rate limiting.
//
// Deliberately no Redis or other infrastructure (locked decision): buckets
// live in a mutex-guarded map and reset on restart, an accepted tradeoff at
// current scale on a single instance. Limits are per route+IP, not per user:
// this is anti-spam/anti-brute-force, not account lockout (out of scope).
package ratelimit

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/observe"
)

// ErrBody matches the existing {"error": ...} response shape used by the
// Stage-01/03 handlers.
const errBody = "rate limit exceeded, please try again later"

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter is a per-key token bucket. Capacity doubles as the burst size;
// tokens refill linearly over window.
type Limiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	capacity float64
	refill   float64 // tokens per second
	window   time.Duration
}

// New returns a limiter allowing limit requests per minute per key (burst = limit).
func New(limitPerMinute int) *Limiter {
	return NewWithWindow(limitPerMinute, time.Minute)
}

// NewWithWindow returns a limiter allowing limit requests per window per key.
func NewWithWindow(limit int, window time.Duration) *Limiter {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &Limiter{
		buckets:  make(map[string]*bucket),
		capacity: float64(limit),
		refill:   float64(limit) / window.Seconds(),
		window:   window,
	}
}

// Allow reports whether a request for key may proceed, consuming a token.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= 10000 {
			l.sweepLocked(now)
		}
		b = &bucket{tokens: l.capacity, last: now}
		l.buckets[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * l.refill
		if b.tokens > l.capacity {
			b.tokens = l.capacity
		}
		b.last = now
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// sweepLocked drops buckets idle for two full windows (opportunistic bound on
// map growth; called only when the map is already large).
func (l *Limiter) sweepLocked(now time.Time) {
	cutoff := now.Add(-2 * l.window)
	for k, b := range l.buckets {
		if b.last.Before(cutoff) {
			delete(l.buckets, k)
		}
	}
}

// ClientIP extracts the caller IP: first entry of X-Forwarded-For when
// present (eventual reverse-proxy topology), else the RemoteAddr host.
// XFF is proxy-trusting, not spoof-proof — documented limitation.
func ClientIP(c echo.Context) string {
	if xff := c.Request().Header.Get("X-Forwarded-For"); xff != "" {
		if first := strings.TrimSpace(strings.Split(xff, ",")[0]); first != "" {
			return first
		}
	}
	host, _, err := net.SplitHostPort(c.Request().RemoteAddr)
	if err != nil {
		return c.Request().RemoteAddr
	}
	return host
}

// Middleware rejects requests over the limit with 429 + the standard error shape.
func Middleware(l *Limiter) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if !l.Allow(ClientIP(c)) {
				return observe.RespondError(c, http.StatusTooManyRequests, errBody, nil)
			}
			return next(c)
		}
	}
}
