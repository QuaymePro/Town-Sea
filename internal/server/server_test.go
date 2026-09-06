package server

import (
	"strings"
	"testing"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/config"
)

// No database needed: the cookie-safety gate runs before any DB wiring,
// and with no DatabaseURL no routes are registered either.
func TestStartupCookieSafetyGate(t *testing.T) {
	// Production with the real predicate: Secure is true → starts.
	prod := &config.Config{ListenAddr: ":0", Environment: "production"}
	if _, err := NewWithDB(prod, nil); err != nil {
		t.Fatalf("production startup must succeed with secure cookies: %v", err)
	}

	// Development: unaffected.
	dev := &config.Config{ListenAddr: ":0", Environment: "development"}
	if _, err := NewWithDB(dev, nil); err != nil {
		t.Fatalf("development startup must succeed: %v", err)
	}

	// The refusal path itself is proven in auth's unit test with a
	// stub-false predicate; assert the gate message contract here too.
	err := auth.CheckCookieSafety("production", func(string) bool { return false })
	if err == nil || !strings.Contains(err.Error(), "refusing to start") {
		t.Fatalf("gate must refuse with actionable message, got %v", err)
	}
}
