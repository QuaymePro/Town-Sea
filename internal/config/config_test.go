package config_test

import (
	"os"
	"testing"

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
