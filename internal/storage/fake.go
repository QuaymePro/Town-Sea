package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"time"
)

// Fake is a map-backed Storage for tests. No network, fully deterministic.
// Calls are recorded so tests can assert cleanup actually happened.
type Fake struct {
	mu      sync.Mutex
	Objects map[string][]byte
	Types   map[string]string
	BaseURL string

	Puts    []string
	Deletes []string
}

func NewFake(baseURL string) *Fake {
	if baseURL == "" {
		baseURL = "https://media.test"
	}
	return &Fake{Objects: map[string][]byte{}, Types: map[string]string{}, BaseURL: baseURL}
}

func (f *Fake) Put(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	b, err := io.ReadAll(body)
	if err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Objects[key] = bytes.Clone(b)
	f.Types[key] = contentType
	f.Puts = append(f.Puts, key)
	return f.URL(key), nil
}

func (f *Fake) Delete(ctx context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Objects, key)
	delete(f.Types, key)
	f.Deletes = append(f.Deletes, key)
	return nil // idempotent: missing keys succeed
}

func (f *Fake) URL(key string) string {
	return f.BaseURL + "/" + key
}

// SignedURL returns a deterministic, obviously-fake presigned URL. The TTL is
// embedded so tests can assert which lifetime a response used (standard vs
// ?og=1). No network, no signature — tests should never depend on a real
// signature, only on the fact that a signed URL was produced.
func (f *Fake) SignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if key == "" {
		return "", fmt.Errorf("fake storage: empty key")
	}
	return fmt.Sprintf("mock-signed://%s?ttl=%s", key, ttl), nil
}

// Disabled always fails with ErrDisabled. Wired when no bucket is configured
// so uploads fail loudly as 501 instead of attempting real network calls.
type Disabled struct{}

func (Disabled) Put(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	return "", ErrDisabled
}

func (Disabled) Delete(ctx context.Context, key string) error { return ErrDisabled }

func (Disabled) URL(key string) string { return "" }

func (Disabled) SignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return "", ErrDisabled
}
