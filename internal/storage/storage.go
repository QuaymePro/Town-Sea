// Package storage abstracts object storage behind a small interface so unit
// and integration tests run against a fake with zero network calls. The only
// production implementation is S3-compatible (AWS S3, Cloudflare R2, MinIO,
// ...) via a configurable endpoint — no provider-specific features.
package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrDisabled is returned when no bucket is configured. Handlers map it to
// 501 Not Implemented (explicit, never a mystery 500).
var ErrDisabled = errors.New("object storage is not configured")

// Storage is the minimal surface media handling needs.
type Storage interface {
	// Put stores body under key with the given content type and returns the
	// public URL the object is fetchable from.
	Put(ctx context.Context, key string, body io.Reader, contentType string) (string, error)
	// Delete removes the object at key. Deleting a missing key is a no-op
	// success (idempotent cleanup).
	Delete(ctx context.Context, key string) error
	// URL returns the public URL for key without any network call.
	URL(key string) string
	// SignedURL returns a presigned GET URL for key, valid for ttl. Private
	// buckets (no public base URL) use this instead of URL. Signing is a
	// local cryptographic operation — no network call.
	SignedURL(ctx context.Context, key string, ttl time.Duration) (string, error)
}
