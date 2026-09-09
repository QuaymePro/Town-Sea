//go:build integration

package property

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/notify"
	"github.com/townandsea/townandsea/internal/storage"
)

func savedTestSetup(t *testing.T) (*db.Queries, *config.Config, *sql.DB, func()) {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres@localhost:5432/townandsea?sslmode=disable"
	}
	sqlDB, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping db: %v", err)
	}
	for _, tbl := range []string{"property_media", "notification_outbox", "inquiries", "leads", "saved_searches", "properties", "sessions", "users"} {
		_, _ = sqlDB.Exec("DELETE FROM " + tbl)
	}
	q := db.New(sqlDB)
	cfg := &config.Config{ListenAddr: ":0", DatabaseURL: dbURL, Environment: "development"}
	cleanup := func() {
		for _, tbl := range []string{"property_media", "notification_outbox", "inquiries", "leads", "saved_searches", "properties", "sessions", "users"} {
			_, _ = sqlDB.Exec("DELETE FROM " + tbl)
		}
		sqlDB.Close()
	}
	return q, cfg, sqlDB, cleanup
}

func savedEcho(q *db.Queries, cfg *config.Config) *echo.Echo {
	e := echo.New()
	ah := auth.NewHandler(q, cfg)
	ph := NewHandler(q, cfg)
	api := e.Group("/api/v1")
	api.Use(auth.SessionMiddleware(q, cfg))
	api.POST("/auth/register", ah.Register)
	api.POST("/auth/login", ah.Login)
	api.GET("/properties/search", ph.Search)
	propWrite := api.Group("/properties")
	propWrite.Use(auth.RequireRole("agent", "admin"))
	propWrite.POST("", ph.Create)
	saved := api.Group("/saved-searches")
	saved.Use(auth.RequireAuth())
	saved.POST("", ph.CreateSavedSearch)
	saved.GET("", ph.ListSavedSearches)
	saved.GET("/:id", ph.GetSavedSearch)
	saved.PUT("/:id", ph.UpdateSavedSearch)
	saved.DELETE("/:id", ph.DeleteSavedSearch)
	saved.POST("/:id/run", ph.RunSavedSearch)
	saved.GET("/:id/matches", ph.SavedSearchMatches)
	return e
}

func createSaved(t *testing.T, e *echo.Echo, token, name, filters string) map[string]interface{} {
	t.Helper()
	body := fmt.Sprintf(`{"name":%q,"filters":%s}`, name, filters)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/saved-searches", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("create saved search: %d %s", rec.Code, rec.Body.String())
	}
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

func TestSavedSearchCRUD(t *testing.T) {
	q, cfg, sqlDB, cleanup := savedTestSetup(t)
	defer cleanup()
	e := savedEcho(q, cfg)

	tokA := registerToken(t, e, sqlDB, "sa@example.com", "password123", "A", "client")
	tokB := registerToken(t, e, sqlDB, "sb@example.com", "password123", "B", "client")

	// Validation: empty name, bad filters.
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"empty name", `{"name":"","filters":{"city":"Monaco"}}`, 400},
		{"long name", fmt.Sprintf(`{"name":%q,"filters":{"city":"Monaco"}}`, strings.Repeat("x", 201)), 400},
		{"no filters", `{"name":"N"}`, 400},
		{"bad filter value", `{"name":"N","filters":{"listing_type":"lease"}}`, 400},
		{"bad price range", `{"name":"N","filters":{"price_min":"9","price_max":"1"}}`, 400},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/saved-searches", bytes.NewBufferString(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tokA})
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("%s: got %d %s, want %d", tc.name, rec.Code, rec.Body.String(), tc.want)
		}
	}

	// Numeric scalar filter values are coerced to strings, not rejected.
	numSaved := createSaved(t, e, tokA, "Numeric filters", `{"city":"Monaco","price_min":100,"bedrooms_min":2}`)
	numID, _ := numSaved["id"].(string)
	if numID == "" {
		t.Fatalf("numeric filters should be coerced: %v", numSaved)
	}
	numReq := httptest.NewRequest(http.MethodDelete, "/api/v1/saved-searches/"+numID, nil)
	numReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tokA})
	numRec := httptest.NewRecorder()
	e.ServeHTTP(numRec, numReq)
	if numRec.Code != 200 {
		t.Fatalf("cleanup numeric save: %d %s", numRec.Code, numRec.Body.String())
	}

	created := createSaved(t, e, tokA, "Monaco villas", `{"city":"Monaco","listing_type":"sale"}`)
	savedID, _ := created["id"].(string)
	if savedID == "" {
		t.Fatalf("no id in %v", created)
	}
	if created["filter_summary"] == "" {
		t.Fatalf("missing filter summary: %v", created)
	}
	// last_alert baseline set at creation (no instant old-stock spam).
	if created["last_alert_sent_at"] == nil {
		t.Fatalf("baseline must be set at creation: %v", created)
	}

	// B cannot see A's search (404, no leak).
	req := httptest.NewRequest(http.MethodGet, "/api/v1/saved-searches/"+savedID, nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tokB})
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 404 {
		t.Fatalf("cross-user GET should be 404, got %d", rec.Code)
	}

	// A lists own only.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/saved-searches", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tokA})
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}
	var list map[string][]map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list["saved_searches"]) != 1 {
		t.Fatalf("expected 1 saved search: %s", rec.Body.String())
	}

	// Unauthenticated → 401.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/saved-searches", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("unauth list should be 401, got %d", rec.Code)
	}

	// Rename + pause.
	req = httptest.NewRequest(http.MethodPut, "/api/v1/saved-searches/"+savedID, bytes.NewBufferString(`{"name":"Renamed","is_active":false}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tokA})
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body.String())
	}
	var patched map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &patched)
	if patched["name"] != "Renamed" || patched["is_active"] != false {
		t.Fatalf("patch not applied: %s", rec.Body.String())
	}

	// B cannot delete A's search.
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/saved-searches/"+savedID, nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tokB})
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 404 {
		t.Fatalf("cross-user DELETE should be 404, got %d", rec.Code)
	}

	// Owner delete.
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/saved-searches/"+savedID, nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tokA})
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
}

func TestSavedSearchRunAndMatches(t *testing.T) {
	q, cfg, sqlDB, cleanup := savedTestSetup(t)
	defer cleanup()
	e := savedEcho(q, cfg)

	agentTok := registerToken(t, e, sqlDB, "ag@example.com", "password123", "Ag", "agent")
	userTok := registerToken(t, e, sqlDB, "u@example.com", "password123", "U", "client")

	// Property created AFTER the save must appear as new; older must not.
	created := createSaved(t, e, userTok, "Monaco sales", `{"city":"Monaco","listing_type":"sale"}`)
	savedID := created["id"].(string)

	newProp := seedAgentProperty(t, e, sqlDB, agentTok, "Fresh Monaco Villa")

	// Run returns standard search shape with the new property.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/saved-searches/"+savedID+"/run", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: userTok})
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("run: %d %s", rec.Code, rec.Body.String())
	}
	var run map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &run)
	props, _ := run["properties"].([]interface{})
	found := false
	for _, p := range props {
		if p.(map[string]interface{})["id"] == newProp {
			found = true
		}
	}
	if !found {
		t.Fatalf("run missing new property: %s", rec.Body.String())
	}

	// Matches endpoint: exactly the new one.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/saved-searches/"+savedID+"/matches", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: userTok})
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("matches: %d %s", rec.Code, rec.Body.String())
	}
	var m map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	if int(m["count"].(float64)) != 1 {
		t.Fatalf("expected 1 new match: %s", rec.Body.String())
	}
}

// seedAgentProperty creates a published property via the API as an agent.
func seedAgentProperty(t *testing.T, e *echo.Echo, sqlDB *sql.DB, agentTok, title string) string {
	t.Helper()
	_ = sqlDB
	body := fmt.Sprintf(`{"title":%q,"description":"d","listing_type":"sale","status":"published","property_type":"villa","price_amount":1000000,"price_currency":"USD","bedrooms":3,"bathrooms":2,"address_line":"1 Ave","city":"Monaco","country":"Monaco","latitude":43.74,"longitude":7.428}`, title)
	rec := doReq(e, "POST", "/api/v1/properties", body, agentTok)
	if rec.Code != 201 {
		t.Fatalf("seed property: %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	return created["id"].(string)
}

func TestAlertProcessorDigest(t *testing.T) {
	q, cfg, sqlDB, cleanup := savedTestSetup(t)
	defer cleanup()
	e := savedEcho(q, cfg)

	agentTok := registerToken(t, e, sqlDB, "ag2@example.com", "password123", "Ag", "agent")
	_ = agentTok
	userTok := registerToken(t, e, sqlDB, "u2@example.com", "password123", "U", "client")

	created := createSaved(t, e, userTok, "Monaco sales", `{"city":"Monaco","listing_type":"sale"}`)
	savedID := created["id"].(string)

	newProp := seedAgentProperty(t, e, sqlDB, agentTok, "Alert Villa")
	_ = newProp

	fake := notify.NewFake()
	ph := NewHandlerWithStorage(q, cfg, storage.NewFake(""))
	proc := NewAlertProcessor(q, ph, fake, "http://localhost:4321", nil, 0)
	proc.processOnce(context.Background())
	_ = savedID

	if len(fake.Sent) != 1 {
		t.Fatalf("expected 1 digest, got %d", len(fake.Sent))
	}
	mail := fake.Sent[0]
	if mail.To[0] != "u2@example.com" {
		t.Fatalf("recipient: %v", mail.To)
	}
	for _, want := range []string{"Alert Villa", "Monaco sales", "/dashboard/saved-searches"} {
		if !strings.Contains(mail.Body, want) && !strings.Contains(mail.HTML, want) && !strings.Contains(mail.Subject, want) {
			t.Fatalf("digest missing %q", want)
		}
	}
	// Baseline advanced only after successful send.
	var baseline sql.NullTime
	_ = sqlDB.QueryRow(`SELECT last_alert_sent_at FROM saved_searches WHERE id=$1`, savedID).Scan(&baseline)
	if !baseline.Valid {
		t.Fatalf("baseline must advance after send")
	}
	// Second pass: nothing new → no second email.
	proc.processOnce(context.Background())
	if len(fake.Sent) != 1 {
		t.Fatalf("second pass must not resend: %d", len(fake.Sent))
	}
}
