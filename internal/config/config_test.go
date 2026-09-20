package config_test

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/townandsea/townandsea/internal/config"
)

func TestLoad_RequiredFields(t *testing.T) {
	// Missing DATABASE_URL should fail.
	os.Clearenv()
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for missing DATABASE_URL")
	}
}

func TestLoad_Defaults(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	defer os.Clearenv()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.ListenAddr != ":8080" {
		t.Errorf("expected default ListenAddr ':8080', got %q", cfg.ListenAddr)
	}
	if cfg.Environment != "development" {
		t.Errorf("expected default Environment 'development', got %q", cfg.Environment)
	}
}

func TestLoad_CustomValues(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	os.Setenv("LISTEN_ADDR", ":9090")
	os.Setenv("ENVIRONMENT", "staging")
	defer os.Clearenv()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.ListenAddr != ":9090" {
		t.Errorf("expected ListenAddr ':9090', got %q", cfg.ListenAddr)
	}
	if cfg.Environment != "staging" {
		t.Errorf("expected Environment 'staging', got %q", cfg.Environment)
	}
}

func TestLoad_InvalidEnvironment(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	os.Setenv("ENVIRONMENT", "invalid")
	defer os.Clearenv()

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid ENVIRONMENT")
	}
}

// Stage-13: host platforms (Render) inject PORT instead of LISTEN_ADDR.
func TestLoad_PortFallback(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	os.Setenv("PORT", "9999")
	defer os.Clearenv()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ListenAddr != ":9999" {
		t.Errorf("expected ListenAddr ':9999' from PORT, got %q", cfg.ListenAddr)
	}
}

// LISTEN_ADDR beats PORT (explicit local override wins over host default).
func TestLoad_ListenAddrBeatsPort(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	os.Setenv("LISTEN_ADDR", ":7070")
	os.Setenv("PORT", "9999")
	defer os.Clearenv()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ListenAddr != ":7070" {
		t.Errorf("expected LISTEN_ADDR to beat PORT, got %q", cfg.ListenAddr)
	}
}

// Stage-13: CORS_ORIGINS configures production browser origins.
func TestLoad_CorsOrigins(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	os.Setenv("CORS_ORIGINS", "https://townandsea.onrender.com, https://extra.example.com")
	defer os.Clearenv()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"https://townandsea.onrender.com", "https://extra.example.com"}
	if !slices.Equal(cfg.CORSOrigins, want) {
		t.Errorf("expected parsed CORS origins %v, got %v", want, cfg.CORSOrigins)
	}
}

// Empty CORS_ORIGINS keeps the local development defaults.
func TestLoad_CorsOriginsDefault(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	defer os.Clearenv()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(cfg.CORSOrigins, config.DefaultCORSOrigins) {
		t.Errorf("expected default CORS origins %v, got %v", config.DefaultCORSOrigins, cfg.CORSOrigins)
	}
}

// Stage-15: signed-URL lifetimes default to 1h / 168h.
func TestLoad_SignedURLTTLDefaults(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	defer os.Clearenv()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SignedURLTTL != time.Hour {
		t.Errorf("expected default SignedURLTTL 1h, got %s", cfg.SignedURLTTL)
	}
	if cfg.SignedURLTTLOG != 168*time.Hour {
		t.Errorf("expected default SignedURLTTLOG 168h, got %s", cfg.SignedURLTTLOG)
	}
}

// Stage-15: SIGNED_URL_TTL / SIGNED_URL_TTL_OG override the defaults.
func TestLoad_SignedURLTTLOverrides(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	os.Setenv("SIGNED_URL_TTL", "15m")
	os.Setenv("SIGNED_URL_TTL_OG", "72h")
	defer os.Clearenv()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SignedURLTTL != 15*time.Minute {
		t.Errorf("expected SignedURLTTL 15m, got %s", cfg.SignedURLTTL)
	}
	if cfg.SignedURLTTLOG != 72*time.Hour {
		t.Errorf("expected SignedURLTTLOG 72h, got %s", cfg.SignedURLTTLOG)
	}
}

// Stage-15: invalid (or non-positive) values WARN and fall back to defaults —
// a typo must never produce instant-expiry URLs.
func TestLoad_SignedURLTTLInvalidFallsBack(t *testing.T) {
	os.Clearenv()
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/test?sslmode=disable")
	os.Setenv("SIGNED_URL_TTL", "not-a-duration")
	os.Setenv("SIGNED_URL_TTL_OG", "-5h")
	defer os.Clearenv()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SignedURLTTL != time.Hour {
		t.Errorf("expected fallback SignedURLTTL 1h, got %s", cfg.SignedURLTTL)
	}
	if cfg.SignedURLTTLOG != 168*time.Hour {
		t.Errorf("expected fallback SignedURLTTLOG 168h, got %s", cfg.SignedURLTTLOG)
	}
}
