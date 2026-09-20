package storage

import (
	"context"
	"log/slog"
	"net/url"
	"strings"
	"time"
)

// Signed-URL lifetimes. Config (SIGNED_URL_TTL / SIGNED_URL_TTL_OG) overrides
// these; the defaults apply when a configured value is missing, empty, invalid
// or non-positive.
const (
	// DefaultSignedURLTTL bounds how long an ordinary page's media URL stays
	// fetchable (1 hour).
	DefaultSignedURLTTL = time.Hour
	// DefaultSignedURLTTLOG bounds crawler/OG fetches (168h = 7 days, the
	// maximum SigV4 presign window).
	DefaultSignedURLTTLOG = 168 * time.Hour
)

// URLResolver turns stored object keys into browser-fetchable URLs and owns the
// public/private bucket policy in exactly one place (Stage-15):
//
//   - Public bucket (publicBase set): {publicBase}/{key} — Stage-06 behaviour,
//     byte-for-byte, and no signing call is made at all.
//   - Private bucket (publicBase empty): a presigned GET URL that expires
//     after ttl.
//
// Resolution never fails a response: a signing error is logged and the plain
// storage URL is returned instead, so one bad key cannot break a whole listing.
type URLResolver struct {
	st     Storage
	public string
	ttl    time.Duration
	ttlOG  time.Duration
}

// NewURLResolver builds a resolver. A nil storage becomes Disabled (URLs
// resolve to empty strings rather than panicking); non-positive TTLs become the
// package defaults.
func NewURLResolver(st Storage, publicBase string, ttl, ttlOG time.Duration) *URLResolver {
	if st == nil {
		st = Disabled{}
	}
	if ttl <= 0 {
		ttl = DefaultSignedURLTTL
	}
	if ttlOG <= 0 {
		ttlOG = DefaultSignedURLTTLOG
	}
	return &URLResolver{
		st:     st,
		public: strings.TrimSuffix(strings.TrimSpace(publicBase), "/"),
		ttl:    ttl,
		ttlOG:  ttlOG,
	}
}

// Resolve returns the fetchable URL for key using the standard TTL.
func (r *URLResolver) Resolve(ctx context.Context, key string) string {
	return r.resolve(ctx, key, r.ttl)
}

// ResolveOG is Resolve with the crawler/OG TTL (see ?og=1 on the two
// SSR-fetched endpoints).
func (r *URLResolver) ResolveOG(ctx context.Context, key string) string {
	return r.resolve(ctx, key, r.ttlOG)
}

// ResolveStored maps a *stored* reference — a bare key, or a public URL written
// by an older deployment — to a fetchable URL.
func (r *URLResolver) ResolveStored(ctx context.Context, stored string) string {
	return r.Resolve(ctx, KeyFromStoredValue(stored))
}

// ResolveStoredOG is ResolveStored with the OG TTL (avatars in OG tags).
func (r *URLResolver) ResolveStoredOG(ctx context.Context, stored string) string {
	return r.ResolveOG(ctx, KeyFromStoredValue(stored))
}

func (r *URLResolver) resolve(ctx context.Context, key string, ttl time.Duration) string {
	if key == "" {
		return ""
	}
	if r.public != "" {
		return r.public + "/" + key
	}
	signed, err := r.st.SignedURL(ctx, key, ttl)
	if err != nil {
		slog.Warn("storage: presigning failed, using unsigned URL",
			"key", key, "ttl", ttl.String(), "error", err.Error())
		return r.st.URL(key)
	}
	return signed
}

// knownKeyPrefixes are the object-key roots this application writes (see
// docs/storage.md). Stored references are anchored on these so that a base URL
// which itself carries path segments — e.g. an S3 API endpoint with the bucket
// in the path, or a path-style presigned URL — still yields the true key.
var knownKeyPrefixes = []string{"avatars/", "properties/"}

// KeyFromStoredValue extracts an object key from a stored media reference.
// Storage rows hold whatever Put returned at upload time: a bare key when no
// public base URL was configured, or a full public URL when one was. Both (and
// presigned URLs, which carry a query string) normalise to the same key, so
// switching a deployment between public and private buckets needs no data
// migration.
func KeyFromStoredValue(stored string) string {
	s := strings.TrimSpace(stored)
	if s == "" {
		return ""
	}
	// Drop query/fragment (presigned or cache-busted references).
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	// Prefer an anchored key root: exact when the value is already a key, and
	// correct when the base URL carries extra path segments.
	if idx := keyPrefixIndex(s); idx >= 0 {
		return s[idx:]
	}
	if u, err := url.Parse(s); err == nil && u.Host != "" {
		s = u.Path
	} else if i := strings.Index(s, "://"); i >= 0 {
		// Malformed absolute URL — best-effort path extraction.
		rest := s[i+3:]
		j := strings.Index(rest, "/")
		if j < 0 {
			return ""
		}
		s = rest[j:]
	}
	return strings.TrimPrefix(s, "/")
}

// keyPrefixIndex returns the offset of a known key root inside s: at the start,
// or right after a path separator.
func keyPrefixIndex(s string) int {
	for _, p := range knownKeyPrefixes {
		if strings.HasPrefix(s, p) {
			return 0
		}
		if i := strings.Index(s, "/"+p); i >= 0 {
			return i + 1
		}
	}
	return -1
}
