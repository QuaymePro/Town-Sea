package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestAllowUnderLimit(t *testing.T) {
	l := New(5)
	for i := 0; i < 5; i++ {
		if !l.Allow("1.2.3.4") {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
}

func TestDenyOverLimit(t *testing.T) {
	l := New(3)
	for i := 0; i < 3; i++ {
		l.Allow("1.2.3.4")
	}
	if l.Allow("1.2.3.4") {
		t.Fatalf("request over limit should be denied")
	}
}

func TestWindowReset(t *testing.T) {
	l := NewWithWindow(2, 300*time.Millisecond)
	l.Allow("k")
	l.Allow("k")
	if l.Allow("k") {
		t.Fatalf("should be denied before window passes")
	}
	time.Sleep(350 * time.Millisecond)
	if !l.Allow("k") {
		t.Fatalf("should be allowed after window passes (not permanently blocked)")
	}
}

func TestPerIPIsolation(t *testing.T) {
	l := New(1)
	if !l.Allow("10.0.0.1") {
		t.Fatalf("first IP allowed")
	}
	if l.Allow("10.0.0.1") {
		t.Fatalf("same IP denied")
	}
	if !l.Allow("10.0.0.2") {
		t.Fatalf("different IP must have its own bucket")
	}
}

func TestClientIP(t *testing.T) {
	e := echo.New()

	// X-Forwarded-For first entry wins
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.7, 70.41.3.18")
	c := e.NewContext(req, httptest.NewRecorder())
	if got := ClientIP(c); got != "203.0.113.7" {
		t.Fatalf("XFF IP = %q", got)
	}

	// Fallback to RemoteAddr host (port stripped)
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.RemoteAddr = "192.0.2.44:51234"
	c2 := e.NewContext(req2, httptest.NewRecorder())
	if got := ClientIP(c2); got != "192.0.2.44" {
		t.Fatalf("RemoteAddr IP = %q", got)
	}
}

func TestMiddleware429Shape(t *testing.T) {
	e := echo.New()
	l := New(1)
	h := func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	}
	wrapped := Middleware(l)(h)

	// First request passes
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
	req.RemoteAddr = "198.51.100.9:1234"
	rec := httptest.NewRecorder()
	if err := wrapped(e.NewContext(req, rec)); err != nil {
		t.Fatalf("first: %v", err)
	}
	if rec.Code != 200 {
		t.Fatalf("first status = %d", rec.Code)
	}

	// Second request from same IP → 429 with standard error shape
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
	req2.RemoteAddr = "198.51.100.9:5678"
	rec2 := httptest.NewRecorder()
	if err := wrapped(e.NewContext(req2, rec2)); err != nil {
		t.Fatalf("second: %v", err)
	}
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429", rec2.Code)
	}
	if !strings.Contains(rec2.Body.String(), `"error"`) {
		t.Fatalf("429 body must use standard error shape, got %q", rec2.Body.String())
	}
}
