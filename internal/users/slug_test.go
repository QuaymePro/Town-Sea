package users

import (
	"database/sql"
	"os"
	"strconv"
	"testing"
)

func TestGenerateSlug(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"John Doe", "john-doe"},
		{"  Jane  Smith  ", "jane-smith"},
		{"O'Brien & Co.", "obrien-co"},
		{"ALL CAPS", "all-caps"},
		{"  ", "user"},         // empty → fallback
		{"Agent-1", "agent-1"}, // hyphens preserved
		{"Villa @ Beach", "villa-beach"},
		{"Monaco, France", "monaco-france"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := GenerateSlug(tc.name)
			if got != tc.want {
				t.Errorf("GenerateSlug(%q) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestIsReservedSlug(t *testing.T) {
	reserved := []string{"admin", "agents", "api", "dashboard", "login", "properties", "register", "leads"}
	for _, s := range reserved {
		if !IsReservedSlug(s) {
			t.Errorf("IsReservedSlug(%q) = false, want true", s)
		}
	}
	free := []string{"alice", "real-estate", "monaco-homes"}
	for _, s := range free {
		if IsReservedSlug(s) {
			t.Errorf("IsReservedSlug(%q) = true, want false", s)
		}
	}
}

func TestResolveSlug_Available(t *testing.T) {
	exists := func(slug string) (bool, error) { return false, nil }
	slug, err := ResolveSlug("Alice Johnson", exists)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if slug != "alice-johnson" {
		t.Errorf("expected alice-johnson, got %q", slug)
	}
}

func TestResolveSlug_Collision(t *testing.T) {
	taken := map[string]bool{
		"agent-one":   true,
		"agent-one-2": true,
	}
	exists := func(slug string) (bool, error) { return taken[slug], nil }

	slug, err := ResolveSlug("Agent One", exists)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if slug != "agent-one-3" {
		t.Errorf("expected agent-one-3, got %q", slug)
	}
}

func TestResolveSlug_ReservedWord(t *testing.T) {
	exists := func(slug string) (bool, error) { return false, nil }
	slug, err := ResolveSlug("Admin", exists)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// "admin" is reserved, so should get admin-2
	if slug != "admin-2" {
		t.Errorf("expected admin-2, got %q", slug)
	}
}

func TestResolveSlug_AllNumberedTaken(t *testing.T) {
	taken := map[string]bool{
		"test-user": true,
	}
	for i := 2; i <= 10; i++ {
		taken["test-user-"+strconv.Itoa(i)] = true
	}
	exists := func(slug string) (bool, error) { return taken[slug], nil }

	slug, err := ResolveSlug("Test User", exists)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should get UUID-suffixed slug
	if slug == "test-user" || slug == "" {
		t.Errorf("expected UUID-suffixed slug, got %q", slug)
	}
}

func TestNullSlugFromName(t *testing.T) {
	ns := NullSlugFromName("My Agent")
	if !ns.Valid {
		t.Fatal("expected Valid=true")
	}
	if ns.String != "my-agent" {
		t.Errorf("expected my-agent, got %q", ns.String)
	}
}

func TestValidateSlug(t *testing.T) {
	tests := []struct {
		slug    string
		wantErr bool
	}{
		{"alice", false},
		{"agent-one", false},
		{"monaco-homes-123", false},
		{"ab", true},                           // too short
		{"a" + string(make([]byte, 65)), true}, // too long
		{"Admin", true},                        // uppercase
		{"agent one", true},                    // space
		{"admin", true},                        // reserved
		{"settings", true},                     // reserved
		{"profile", true},                      // reserved
	}
	for _, tc := range tests {
		t.Run(tc.slug, func(t *testing.T) {
			err := ValidateSlug(tc.slug)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateSlug(%q) error = %v, wantErr = %v", tc.slug, err, tc.wantErr)
			}
		})
	}
}

// --- Integration tests (require TEST_DATABASE_URL) ---

func TestSlugIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	var hasSlug bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_name='users' AND column_name='slug')").Scan(&hasSlug)
	if err != nil {
		t.Fatalf("check slug column: %v", err)
	}
	if !hasSlug {
		t.Fatal("users.slug column does not exist — migration not applied")
	}
}
