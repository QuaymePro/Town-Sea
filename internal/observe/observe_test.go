package observe_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/observe"
)

// TestAuthUserKeyPinned guards the observe/auth decoupling: observe reads the
// session user via auth.ContextUserKey duplicated as an unexported const
// (importing auth from observe would cycle, since auth uses RespondError).
// If this fails, user_id enrichment silently stops — update observe too.
func TestAuthUserKeyPinned(t *testing.T) {
	if auth.ContextUserKey != "auth_user" {
		t.Fatalf("auth.ContextUserKey changed to %q; sync internal/observe key + GetAuthID assertion", auth.ContextUserKey)
	}
	var u *auth.AuthUser
	if u.GetAuthID() != "" {
		t.Fatalf("nil user must yield empty ID")
	}
}

func testCtx() (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

// TestRespondErrorShape proves the helper returns the exact legacy shape:
// status passthrough + {"error": message}, nothing else.
func TestRespondErrorShape(t *testing.T) {
	for _, tc := range []struct {
		status int
		msg    string
	}{
		{400, "invalid request body"},
		{401, "authentication required"},
		{403, "forbidden"},
		{404, "property not found"},
		{409, "email already registered"},
		{500, "internal error"},
	} {
		c, rec := testCtx()
		if err := observe.RespondError(c, tc.status, tc.msg, nil); err != nil {
			t.Fatalf("RespondError returned err: %v", err)
		}
		if rec.Code != tc.status {
			t.Fatalf("status: got %d want %d", rec.Code, tc.status)
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("body not JSON: %v", err)
		}
		if len(body) != 1 || body["error"] != tc.msg {
			t.Fatalf("body mismatch: %q", rec.Body.String())
		}
	}
}

// TestRespondErrorTakesRealErrors ensures 500s accept (and tolerate) a real
// error value without leaking it to the client.
func TestRespondErrorTakesRealErrors(t *testing.T) {
	c, rec := testCtx()
	err := observe.RespondError(c, 500, "internal error", errTestBoom())
	if err != nil {
		t.Fatalf("RespondError returned err: %v", err)
	}
	if rec.Code != 500 {
		t.Fatalf("status: got %d", rec.Code)
	}
	if got := rec.Body.String(); got != "{\"error\":\"internal error\"}\n" {
		t.Fatalf("body mismatch: %q", got)
	}
}

func errTestBoom() error { return errBoom{} }

type errBoom struct{}

func (errBoom) Error() string {
	return "boom: pq: connection refused + password=secret (must never leak)"
}

// TestRequestIDMiddleware proves ID generation, header exposure, and both
// context lookups — including the unknown fallback.
func TestRequestIDMiddleware(t *testing.T) {
	e := echo.New()
	var seenEcho, seenCtx string
	h := observe.RequestIDMiddleware()(func(c echo.Context) error {
		seenEcho = observe.RequestID(c)
		seenCtx = observe.RequestIDFromContext(c.Request().Context())
		return c.String(200, "ok")
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if err := h(c); err != nil {
		t.Fatalf("handler err: %v", err)
	}
	if seenEcho == "" || seenEcho == observe.UnknownID {
		t.Fatalf("no echo request id: %q", seenEcho)
	}
	if seenCtx != seenEcho {
		t.Fatalf("ctx id %q != echo id %q", seenCtx, seenEcho)
	}
	if rec.Header().Get("X-Request-ID") != seenEcho {
		t.Fatalf("header missing id: %q", rec.Header().Get("X-Request-ID"))
	}
	// Uniqueness across requests.
	c2, _ := testCtx()
	_ = observe.RequestIDMiddleware()(func(c echo.Context) error { return nil })(c2)
	if observe.RequestID(c2) == seenEcho {
		t.Fatalf("request IDs not unique")
	}
	// Fallbacks.
	if observe.RequestID(nil) != observe.UnknownID {
		t.Fatalf("nil echo ctx must yield unknown")
	}
	if observe.RequestIDFromContext(nil) != observe.UnknownID {
		t.Fatalf("nil ctx must yield unknown")
	}
}

// TestSentryNoOpWithoutDSN proves the DSN-absent path: reporting is a silent
// no-op (no panic, no delay, no network), so the app behaves identically.
func TestSentryNoOpWithoutDSN(t *testing.T) {
	observe.InitSentry("", "test") // must not enable anything
	c, rec := testCtx()
	observe.ReportError(c, errTestBoom())         // must not panic/block
	observe.ReportPanic(c, "bang", []byte("stk")) // must not panic/block
	if err := observe.RespondError(c, 500, "internal error", errTestBoom()); err != nil {
		t.Fatalf("RespondError returned err: %v", err)
	}
	if rec.Code != 500 {
		t.Fatalf("status: got %d", rec.Code)
	}
}

// TestRecoverParity proves the custom recover middleware returns exactly what
// Echo's Recover would: c.Error(err) → default handler → 500
// {"message":"Internal Server Error"}, for both error and non-error panics.
func TestRecoverParity(t *testing.T) {
	for _, tc := range []struct {
		name  string
		panic interface{}
	}{
		{"error panic", errTestBoom()},
		{"string panic", "something broke"},
	} {
		e := echo.New()
		e.Use(observe.Recover())
		e.GET("/boom", func(c echo.Context) error { panic(tc.panic) })
		req := httptest.NewRequest(http.MethodGet, "/boom", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != 500 {
			t.Fatalf("%s: status %d", tc.name, rec.Code)
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: body not JSON: %q", tc.name, rec.Body.String())
		}
		if body["message"] != "Internal Server Error" {
			t.Fatalf("%s: body mismatch: %q", tc.name, rec.Body.String())
		}
	}
}
