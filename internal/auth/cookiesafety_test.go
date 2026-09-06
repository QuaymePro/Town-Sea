package auth

import (
	"strings"
	"testing"
)

func TestCookieSecureForEnv(t *testing.T) {
	if CookieSecureForEnv("development") {
		t.Fatalf("development must not set Secure (local HTTP)")
	}
	for _, env := range []string{"production", "staging", "test"} {
		if !CookieSecureForEnv(env) {
			t.Fatalf("%s must set Secure", env)
		}
	}
}

func TestCheckCookieSafety(t *testing.T) {
	// Development never fails, regardless of predicate.
	if err := CheckCookieSafety("development", func(string) bool { return false }); err != nil {
		t.Fatalf("development must never fail: %v", err)
	}

	// Production with secure cookies: fine.
	if err := CheckCookieSafety("production", CookieSecureForEnv); err != nil {
		t.Fatalf("production+secure must pass: %v", err)
	}

	// Production with insecure cookies: must refuse with actionable message.
	err := CheckCookieSafety("production", func(string) bool { return false })
	if err == nil {
		t.Fatalf("production+insecure must fail")
	}
	msg := err.Error()
	if !strings.Contains(msg, "production") || !strings.Contains(msg, "Secure") {
		t.Fatalf("message must name the problem, got %q", msg)
	}
}
