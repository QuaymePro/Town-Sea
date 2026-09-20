// Package config handles application configuration loading and validation.
//
// Configuration sources (in priority order):
//  1. Environment variables (primary for local and deployed)
//  2. .env file (local development convenience, never committed)
//
// Secrets must never be hardcoded or committed to source control.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/townandsea/townandsea/internal/storage"
)

// Config holds all application configuration.
type Config struct {
	// Server
	ListenAddr string

	// Browser origins allowed to call the API cross-origin with
	// credentials (CORS). Comma-separated CORS_ORIGINS env var;
	// defaults to local development origins.
	CORSOrigins []string

	// Database
	DatabaseURL string

	// Environment
	Environment string // development, staging, production

	// Object storage (S3-compatible: AWS S3, Cloudflare R2, MinIO, ...).
	// Empty Bucket means media upload endpoints are disabled (501).
	StorageEndpoint string // custom endpoint URL, e.g. https://<account>.r2.cloudflarestorage.com
	StorageRegion   string
	StorageBucket   string
	StorageKey      string
	StorageSecret   string
	// Public base URL objects are served from, e.g. https://media.example.com
	// or https://<bucket>.r2.dev. No trailing slash. Empty means the bucket is
	// PRIVATE and media URLs are presigned instead (Stage-15).
	StoragePublicURL string
	// Media URL lifetimes, used only when StoragePublicURL is empty (private
	// bucket). SIGNED_URL_TTL (default 1h) applies to ordinary page URLs;
	// SIGNED_URL_TTL_OG (default 168h — the SigV4 maximum) applies to the
	// crawler/OG fetches (?og=1). Invalid or non-positive values warn and
	// fall back to the defaults.
	SignedURLTTL   time.Duration
	SignedURLTTLOG time.Duration

	// Outbound email (generic SMTP relay: SendGrid, Postmark, Resend,
	// Mailgun, SES, ...). Empty Host means the notification processor
	// never starts (no dials, no sends).
	SMTPHost        string
	SMTPPort        int
	SMTPUsername    string
	SMTPPassword    string
	SMTPFromAddress string
	// Public base URL of the web frontend, used for links in emails.
	AppBaseURL string

	// Saved-search alert processor interval (Stage-10). Parsed as a
	// duration string ("15m"); invalid or missing values fall back to
	// the default. Never zero: non-positive values also fall back.
	AlertInterval time.Duration

	// Stage-12B: number of days old agent slugs redirect to current slug.
	SlugRedirectDays int

	// Rate limiting: login attempts per minute per IP. Set to 0 to
	// disable (E2E / test mode). Register and submit limits are
	// always enforced.
	LoginRateLimit int
}

// DefaultCORSOrigins matches the pre-deploy local development origins.
// Production deployments must set CORS_ORIGINS to include the public
// frontend URL (Stage-13).
var DefaultCORSOrigins = []string{"http://localhost:4321", "http://localhost:3000"}

// Load reads configuration from environment variables.
// It validates required fields and returns an error for missing values.
func Load() (*Config, error) {
	cfg := &Config{
		// Precedence: LISTEN_ADDR (local .env override) → PORT (host
		// platforms like Render inject a bare port number; Stage-13)
		// → :8080 (local bare `go run ./cmd/server`).
		ListenAddr:  listenAddrFromEnv(),
		CORSOrigins: getEnvList("CORS_ORIGINS", DefaultCORSOrigins),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Environment: getEnv("ENVIRONMENT", "development"),

		StorageEndpoint:  os.Getenv("STORAGE_ENDPOINT"),
		StorageRegion:    getEnv("STORAGE_REGION", "auto"),
		StorageBucket:    os.Getenv("STORAGE_BUCKET"),
		StorageKey:       os.Getenv("STORAGE_ACCESS_KEY"),
		StorageSecret:    os.Getenv("STORAGE_SECRET_KEY"),
		StoragePublicURL: strings.TrimSuffix(os.Getenv("STORAGE_PUBLIC_BASE_URL"), "/"),

		SignedURLTTL:   getEnvDuration("SIGNED_URL_TTL", storage.DefaultSignedURLTTL),
		SignedURLTTLOG: getEnvDuration("SIGNED_URL_TTL_OG", storage.DefaultSignedURLTTLOG),

		SMTPHost:        os.Getenv("SMTP_HOST"),
		SMTPPort:        getEnvInt("SMTP_PORT", 587),
		SMTPUsername:    os.Getenv("SMTP_USERNAME"),
		SMTPPassword:    os.Getenv("SMTP_PASSWORD"),
		SMTPFromAddress: os.Getenv("SMTP_FROM_ADDRESS"),
		AppBaseURL:      strings.TrimSuffix(getEnv("APP_BASE_URL", "http://localhost:4321"), "/"),

		AlertInterval: getEnvDuration("ALERT_INTERVAL", 15*time.Minute),

		SlugRedirectDays: getEnvInt("SLUG_REDIRECT_DAYS", 30),

		LoginRateLimit: getEnvInt("RATE_LIMIT_LOGIN_PER_MIN", 10),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validate checks configuration values are sensible.
func (c *Config) validate() error {
	if c.ListenAddr == "" {
		return fmt.Errorf("LISTEN_ADDR must not be empty")
	}

	validEnvs := map[string]bool{
		"development": true,
		"staging":     true,
		"production":  true,
	}
	if !validEnvs[c.Environment] {
		return fmt.Errorf("ENVIRONMENT must be one of: development, staging, production; got %q", c.Environment)
	}

	if c.SlugRedirectDays < 1 {
		return fmt.Errorf("SLUG_REDIRECT_DAYS must be at least 1; got %d", c.SlugRedirectDays)
	}

	return nil
}

// URLResolver builds the storage key→URL resolver for this configuration.
// A public base URL means plain public URLs (Stage-06 behaviour); an empty one
// means presigned URLs with the configured TTLs (Stage-15). Nil-safe so handler
// constructors tolerate a nil Config (unit-test wiring).
func (c *Config) URLResolver(st storage.Storage) *storage.URLResolver {
	if c == nil {
		return storage.NewURLResolver(st, "", 0, 0)
	}
	return storage.NewURLResolver(st, c.StoragePublicURL, c.SignedURLTTL, c.SignedURLTTLOG)
}

// listenAddrFromEnv resolves the bind address:
// LISTEN_ADDR verbatim (local .env) → PORT with a ":" prefix when bare
// (host platforms like Render inject a bare port number) → ":8080".
func listenAddrFromEnv() string {
	if v := os.Getenv("LISTEN_ADDR"); v != "" {
		return v
	}
	if p := os.Getenv("PORT"); p != "" {
		if !strings.Contains(p, ":") {
			return ":" + p
		}
		return p
	}
	return ":8080"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

// getEnvList parses a comma-separated env var into a trimmed, non-empty
// string list. Empty or blank-only values fall back.
func getEnvList(key string, fallback []string) []string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var out []string
	for _, part := range strings.Split(v, ",") {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

// getEnvDuration parses a duration string ("15m", "1h"). Invalid, missing,
// or non-positive values warn + fall back — a broken interval must never
// disable or spin the processor.
func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
		slog.Warn("config: invalid duration, using default", "key", key, "value", v, "default", fallback.String())
	}
	return fallback
}
