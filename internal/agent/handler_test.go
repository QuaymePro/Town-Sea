//go:build integration

package agent

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"

	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/storage"
	"github.com/townandsea/townandsea/internal/testdb"
)

func setup(t *testing.T) (*db.Queries, *sql.DB, func()) {
	t.Helper()
	dbURL := testdb.URL(t)
	sqlDB, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	_, _ = sqlDB.Exec("DELETE FROM sessions")
	_, _ = sqlDB.Exec("DELETE FROM property_media")
	_, _ = sqlDB.Exec("DELETE FROM properties")
	_, _ = sqlDB.Exec("DELETE FROM leads")
	_, _ = sqlDB.Exec("DELETE FROM inquiries")
	_, _ = sqlDB.Exec("DELETE FROM saved_searches")
	_, _ = sqlDB.Exec("DELETE FROM users")
	q := db.New(sqlDB)
	cleanup := func() {
		_, _ = sqlDB.Exec("DELETE FROM sessions")
		_, _ = sqlDB.Exec("DELETE FROM property_media")
		_, _ = sqlDB.Exec("DELETE FROM properties")
		_, _ = sqlDB.Exec("DELETE FROM leads")
		_, _ = sqlDB.Exec("DELETE FROM inquiries")
		_, _ = sqlDB.Exec("DELETE FROM saved_searches")
		_, _ = sqlDB.Exec("DELETE FROM users")
		sqlDB.Close()
	}
	return q, sqlDB, cleanup
}

func createAgent(t *testing.T, sqlDB *sql.DB, name, slug string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	hash := "$argon2id$v=19$m=65536,t=1,p=1$dGVzdHRlc3Q$dGVzdHRlc3Q"
	_, err := sqlDB.Exec(`INSERT INTO users (id, email, password_hash, role, name, slug)
		VALUES ($1, $2, $3, 'agent', $4, $5)`, id, slug+"-test@example.com", hash, name, slug)
	if err != nil {
		t.Fatalf("create agent: %v", err)
	}
	return id
}

func TestGetAgentProfile(t *testing.T) {
	q, sqlDB, cleanup := setup(t)
	defer cleanup()

	agentID := createAgent(t, sqlDB, "Test Agent", "test-agent")

	e := echo.New()
	h := NewHandler(q)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/agents/by-slug/:slug")
	c.SetParamNames("slug")
	c.SetParamValues("test-agent")

	if err := h.GetAgentProfile(c); err != nil {
		t.Fatalf("GetAgentProfile: %v", err)
	}
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp agentProfileResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Name != "Test Agent" {
		t.Errorf("name = %q, want Test Agent", resp.Name)
	}
	if resp.Slug != "test-agent" {
		t.Errorf("slug = %q, want test-agent", resp.Slug)
	}
	if resp.ID != agentID.String() {
		t.Errorf("id mismatch")
	}
}

func TestGetAgentProfile_NotFound(t *testing.T) {
	q, _, cleanup := setup(t)
	defer cleanup()

	e := echo.New()
	h := NewHandler(q)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/agents/by-slug/:slug")
	c.SetParamNames("slug")
	c.SetParamValues("nonexistent")

	if err := h.GetAgentProfile(c); err != nil {
		t.Fatalf("GetAgentProfile: %v", err)
	}
	if rec.Code != 404 {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestGetAgentProfile_AvatarSignedAndOG(t *testing.T) {
	q, sqlDB, cleanup := setup(t)
	defer cleanup()

	agentID := createAgent(t, sqlDB, "Avatar Agent", "avatar-agent")
	// Stored avatar reference is a bare key (private-bucket upload wrote a key).
	if _, err := sqlDB.Exec(`UPDATE users SET avatar_url=$1 WHERE id=$2`, "avatars/"+agentID.String()+"/avatar.jpg", agentID); err != nil {
		t.Fatalf("set avatar: %v", err)
	}

	h := NewHandlerWithStorage(q, nil, storage.NewFake(""))
	getProfile := func(target string) map[string]interface{} {
		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetPath("/api/v1/agents/by-slug/:slug")
		c.SetParamNames("slug")
		c.SetParamValues("avatar-agent")
		if err := h.GetAgentProfile(c); err != nil {
			t.Fatalf("GetAgentProfile: %v", err)
		}
		if rec.Code != 200 {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var resp map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		return resp
	}

	// Standard TTL on a plain fetch...
	resp := getProfile("/")
	avatar, _ := resp["avatar_url"].(string)
	if !strings.HasPrefix(avatar, "mock-signed://avatars/") || !strings.HasSuffix(avatar, "?ttl=1h0m0s") {
		t.Fatalf("avatar not signed with standard TTL: %v", resp["avatar_url"])
	}
	// ...and the OG TTL with ?og=1.
	resp = getProfile("/?og=1")
	avatar, _ = resp["avatar_url"].(string)
	if !strings.HasPrefix(avatar, "mock-signed://avatars/") || !strings.HasSuffix(avatar, "?ttl=168h0m0s") {
		t.Fatalf("avatar not signed with OG TTL: %v", resp["avatar_url"])
	}
}

func TestGetAgentListings(t *testing.T) {
	q, sqlDB, cleanup := setup(t)
	defer cleanup()

	agentID := createAgent(t, sqlDB, "Listings Agent", "listings-agent")

	// Create a published property
	propID := uuid.New()
	_, err := q.CreateProperty(t.Context(), db.CreatePropertyParams{
		ID:            propID,
		AgentID:       agentID,
		Title:         "Test Villa",
		Description:   "A beautiful villa",
		ListingType:   "sale",
		Status:        "published",
		PropertyType:  "villa",
		PriceAmount:   "1000000",
		PriceCurrency: "EUR",
		AddressLine:   "123 Beach Rd",
		City:          "Monaco",
		Region:        "Monaco",
		Country:       "Monaco",
		PostalCode:    "98000",
		Features:      json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatalf("create property: %v", err)
	}

	e := echo.New()
	h := NewHandlerWithStorage(q, nil, storage.Disabled{})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/agents/:id/listings")
	c.SetParamNames("id")
	c.SetParamValues(agentID.String())

	if err := h.GetAgentListings(c); err != nil {
		t.Fatalf("GetAgentListings: %v", err)
	}
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	properties := resp["properties"].([]interface{})
	if len(properties) != 1 {
		t.Errorf("expected 1 listing, got %d", len(properties))
	}
	total := resp["total"].(float64)
	if total != 1 {
		t.Errorf("expected total=1, got %v", total)
	}
}

func TestGetAgentListings_NotFound(t *testing.T) {
	q, _, cleanup := setup(t)
	defer cleanup()

	fakeID := uuid.New()
	e := echo.New()
	h := NewHandler(q)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/agents/:id/listings")
	c.SetParamNames("id")
	c.SetParamValues(fakeID.String())

	if err := h.GetAgentListings(c); err != nil {
		t.Fatalf("GetAgentListings: %v", err)
	}
	if rec.Code != 404 {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}
