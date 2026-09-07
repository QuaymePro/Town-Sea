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
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration.
type Config struct {
	// Server
	ListenAddr string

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
	// or https://<bucket>.r2.dev. No trailing slash.
	StoragePublicURL string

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
}

// Load reads configuration from environment variables.
// It validates required fields and returns an error for missing values.
func Load() (*Config, error) {
	cfg := &Config{
		ListenAddr:  getEnv("LISTEN_ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Environment: getEnv("ENVIRONMENT", "development"),

		StorageEndpoint:  os.Getenv("STORAGE_ENDPOINT"),
		StorageRegion:    getEnv("STORAGE_REGION", "auto"),
		StorageBucket:    os.Getenv("STORAGE_BUCKET"),
		StorageKey:       os.Getenv("STORAGE_ACCESS_KEY"),
		StorageSecret:    os.Getenv("STORAGE_SECRET_KEY"),
		StoragePublicURL: strings.TrimSuffix(os.Getenv("STORAGE_PUBLIC_BASE_URL"), "/"),

		SMTPHost:        os.Getenv("SMTP_HOST"),
		SMTPPort:        getEnvInt("SMTP_PORT", 587),
		SMTPUsername:    os.Getenv("SMTP_USERNAME"),
		SMTPPassword:    os.Getenv("SMTP_PASSWORD"),
		SMTPFromAddress: os.Getenv("SMTP_FROM_ADDRESS"),
		AppBaseURL:      strings.TrimSuffix(getEnv("APP_BASE_URL", "http://localhost:4321"), "/"),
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

	return nil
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
