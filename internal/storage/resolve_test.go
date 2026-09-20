package storage

import (
	"context"
	"errors"
	"testing"
	"time"
)

// countingStorage records SignedURL calls so tests can prove the public-base
// branch never signs, and can force signing failures.
type countingStorage struct {
	*Fake
	signCalls int
	signErr   error
}

func (c *countingStorage) SignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	c.signCalls++
	if c.signErr != nil {
		return "", c.signErr
	}
	return c.Fake.SignedURL(ctx, key, ttl)
}

func TestURLResolverPublicBaseWinsAndNeverSigns(t *testing.T) {
	st := &countingStorage{Fake: NewFake("")}
	r := NewURLResolver(st, "https://media.example.com/", time.Hour, 168*time.Hour)

	if got := r.Resolve(context.Background(), "properties/p1/m1/thumb.jpg"); got != "https://media.example.com/properties/p1/m1/thumb.jpg" {
		t.Fatalf("public resolve = %q", got)
	}
	if got := r.ResolveOG(context.Background(), "properties/p1/m1/thumb.jpg"); got != "https://media.example.com/properties/p1/m1/thumb.jpg" {
		t.Fatalf("public resolve (og) = %q", got)
	}
	if st.signCalls != 0 {
		t.Fatalf("public base must not sign, got %d sign calls", st.signCalls)
	}
}

func TestURLResolverSignsWhenNoPublicBase(t *testing.T) {
	st := &countingStorage{Fake: NewFake("")}
	r := NewURLResolver(st, "", 0, 0) // defaults: 1h / 168h

	if got := r.Resolve(context.Background(), "properties/p1/m1/thumb.jpg"); got != "mock-signed://properties/p1/m1/thumb.jpg?ttl=1h0m0s" {
		t.Fatalf("signed resolve = %q", got)
	}
	if got := r.ResolveOG(context.Background(), "properties/p1/m1/thumb.jpg"); got != "mock-signed://properties/p1/m1/thumb.jpg?ttl=168h0m0s" {
		t.Fatalf("signed resolve (og) = %q", got)
	}
	if st.signCalls != 2 {
		t.Fatalf("expected 2 sign calls, got %d", st.signCalls)
	}
}

func TestURLResolverExplicitTTLs(t *testing.T) {
	st := &countingStorage{Fake: NewFake("")}
	r := NewURLResolver(st, "", 15*time.Minute, 30*time.Minute)

	if got := r.Resolve(context.Background(), "k.jpg"); got != "mock-signed://k.jpg?ttl=15m0s" {
		t.Fatalf("resolve = %q", got)
	}
	if got := r.ResolveOG(context.Background(), "k.jpg"); got != "mock-signed://k.jpg?ttl=30m0s" {
		t.Fatalf("resolve og = %q", got)
	}
}

func TestURLResolverEmptyKey(t *testing.T) {
	st := &countingStorage{Fake: NewFake("")}
	r := NewURLResolver(st, "", 0, 0)
	if got := r.Resolve(context.Background(), ""); got != "" {
		t.Fatalf("empty key should resolve to empty, got %q", got)
	}
	if got := r.ResolveStored(context.Background(), ""); got != "" {
		t.Fatalf("empty stored value should resolve to empty, got %q", got)
	}
	if st.signCalls != 0 {
		t.Fatalf("empty key must not sign, got %d calls", st.signCalls)
	}
}

// A signing failure must degrade, not fail: warn + unsigned URL.
func TestURLResolverSignFailureFallsBack(t *testing.T) {
	st := &countingStorage{Fake: NewFake("https://media.test"), signErr: errors.New("boom")}
	r := NewURLResolver(st, "", 0, 0)
	if got := r.Resolve(context.Background(), "avatars/u1/avatar.jpg"); got != "https://media.test/avatars/u1/avatar.jpg" {
		t.Fatalf("fallback = %q", got)
	}
}

func TestURLResolverNilStorageIsSafe(t *testing.T) {
	r := NewURLResolver(nil, "", 0, 0)
	if got := r.Resolve(context.Background(), "k.jpg"); got != "" {
		t.Fatalf("nil storage should resolve to empty, got %q", got)
	}
}

func TestResolveStored(t *testing.T) {
	st := &countingStorage{Fake: NewFake("")}
	r := NewURLResolver(st, "", 0, 0)
	got := r.ResolveStored(context.Background(), "https://media.example.com/avatars/u1/avatar.png")
	if got != "mock-signed://avatars/u1/avatar.png?ttl=1h0m0s" {
		t.Fatalf("ResolveStored = %q", got)
	}
}

func TestKeyFromStoredValue(t *testing.T) {
	cases := []struct {
		name   string
		stored string
		want   string
	}{
		{"bare key", "avatars/u1/avatar.jpg", "avatars/u1/avatar.jpg"},
		{"leading slash key", "/properties/p1/m1/thumb.jpg", "properties/p1/m1/thumb.jpg"},
		{"public url", "https://media.example.com/avatars/u1/avatar.png", "avatars/u1/avatar.png"},
		{"public url no path", "https://media.example.com", ""},
		{"presigned url", "https://s3.example.com/bucket/avatars/u1/avatar.jpg?X-Amz-Signature=abc&X-Amz-Expires=3600", "avatars/u1/avatar.jpg"},
		{"cache busted", "https://media.example.com/avatars/u1/avatar.jpg?v=2", "avatars/u1/avatar.jpg"},
		{"malformed absolute", "https:/media.example.com/avatars/u1/avatar.jpg", "avatars/u1/avatar.jpg"},
		{"scheme only", "https://", ""},
		{"empty", "", ""},
		{"blank", "   ", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := KeyFromStoredValue(tc.stored); got != tc.want {
				t.Fatalf("KeyFromStoredValue(%q) = %q, want %q", tc.stored, got, tc.want)
			}
		})
	}
}
