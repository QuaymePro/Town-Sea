package storage

import (
	"context"
	"strings"
	"testing"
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
