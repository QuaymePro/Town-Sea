package storage

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestFakeRoundTrip(t *testing.T) {
	f := NewFake("https://media.test")
	ctx := context.Background()

	url, err := f.Put(ctx, "a/b.jpg", strings.NewReader("bytes"), "image/jpeg")
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	if url != "https://media.test/a/b.jpg" {
		t.Fatalf("url = %q", url)
	}
	if got := f.URL("a/b.jpg"); got != url {
		t.Fatalf("URL() inconsistent: %q", got)
	}
	if f.Types["a/b.jpg"] != "image/jpeg" {
		t.Fatalf("content type not recorded")
	}
	if err := f.Delete(ctx, "a/b.jpg"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, ok := f.Objects["a/b.jpg"]; ok {
		t.Fatalf("object not removed")
	}
	// Idempotent: deleting a missing key succeeds.
	if err := f.Delete(ctx, "a/b.jpg"); err != nil {
		t.Fatalf("second delete: %v", err)
	}
	if len(f.Deletes) != 2 {
		t.Fatalf("deletes not recorded: %v", f.Deletes)
	}
}

func TestDisabled(t *testing.T) {
	var d Disabled
	ctx := context.Background()
	if _, err := d.Put(ctx, "k", strings.NewReader("x"), "image/jpeg"); err != ErrDisabled {
		t.Fatalf("put should be ErrDisabled, got %v", err)
	}
	if err := d.Delete(ctx, "k"); err != ErrDisabled {
		t.Fatalf("delete should be ErrDisabled, got %v", err)
	}
}

func TestNewS3RequiresBucket(t *testing.T) {
	if _, err := NewS3(S3Config{}); err == nil {
		t.Fatalf("empty bucket must fail")
	}
}

// Stage-15: presigning is a local operation, so the SigV4 query parameters can
// be asserted without any network access. This proves the real S3 path (not
// just the fake) produces a signed, expiring, path-style GET URL.
func TestS3SignedURLFormat(t *testing.T) {
	s3c, err := NewS3(S3Config{
		Endpoint:  "https://s3.example.com",
		Region:    "auto",
		Bucket:    "media-bucket",
		AccessKey: "test-access-key",
		SecretKey: "test-secret-key",
		PublicURL: "",
	})
	if err != nil {
		t.Fatalf("NewS3: %v", err)
	}

	got, err := s3c.SignedURL(context.Background(), "properties/p1/m1/thumb.jpg", time.Hour)
	if err != nil {
		t.Fatalf("SignedURL: %v", err)
	}
	if !strings.HasPrefix(got, "https://s3.example.com/media-bucket/properties/p1/m1/thumb.jpg?") {
		t.Fatalf("expected path-style endpoint URL, got %q", got)
	}
	for _, want := range []string{
		"X-Amz-Algorithm=AWS4-HMAC-SHA256",
		"X-Amz-Credential=test-access-key",
		"X-Amz-Expires=3600",
		"X-Amz-Signature=",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("signed URL missing %q: %q", want, got)
		}
	}

	if _, err := s3c.SignedURL(context.Background(), "", time.Hour); err == nil {
		t.Fatalf("empty key must fail")
	}
}

func TestFakeSignedURL(t *testing.T) {
	f := NewFake("https://media.test")
	got, err := f.SignedURL(context.Background(), "avatars/u1/avatar.jpg", time.Hour)
	if err != nil {
		t.Fatalf("SignedURL: %v", err)
	}
	if got != "mock-signed://avatars/u1/avatar.jpg?ttl=1h0m0s" {
		t.Fatalf("fake signed URL = %q", got)
	}
	if _, err := f.SignedURL(context.Background(), "", time.Hour); err == nil {
		t.Fatalf("empty key must fail")
	}
}

func TestDisabledSignedURL(t *testing.T) {
	var d Disabled
	if _, err := d.SignedURL(context.Background(), "k", time.Hour); err != ErrDisabled {
		t.Fatalf("signed url should be ErrDisabled, got %v", err)
	}
}
