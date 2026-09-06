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
)

func testSetup(t *testing.T) (*db.Queries, *config.Config, func()) {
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
	_, _ = sqlDB.Exec("DELETE FROM sessions")
	_, _ = sqlDB.Exec("DELETE FROM properties")
	_, _ = sqlDB.Exec("DELETE FROM users")
	q := db.New(sqlDB)
	cfg := &config.Config{ListenAddr: ":0", DatabaseURL: dbURL, Environment: "development"}
	cleanup := func() {
		_, _ = sqlDB.Exec("DELETE FROM sessions")
		_, _ = sqlDB.Exec("DELETE FROM properties")
		_, _ = sqlDB.Exec("DELETE FROM users")
		sqlDB.Close()
	}
	return q, cfg, cleanup
}

func newEcho(t *testing.T, q *db.Queries, cfg *config.Config) *echo.Echo {
	t.Helper()
	e := echo.New()
	ah := auth.NewHandler(q, cfg)
	ph := NewHandler(q, cfg)
	api := e.Group("/api/v1")
	api.Use(auth.SessionMiddleware(q, cfg))
	api.POST("/auth/register", ah.Register)
	api.POST("/auth/login", ah.Login)
	api.GET("/properties", ph.List)
	api.GET("/properties/search", ph.Search)
	api.GET("/properties/mine", ph.Mine, auth.RequireAuth())
	api.GET("/properties/:id", ph.Get)
	w := api.Group("/properties")
	w.Use(auth.RequireRole("agent", "admin"))
	w.POST("", ph.Create)
	w.PUT("/:id", ph.Update)
	w.DELETE("/:id", ph.Delete)
	return e
}

// createUserDirect inserts a user with the given role via the API surface:
// register as client then update role, or use admin flow. Simplest: register
// then UPDATE users SET role (test-only setup).
func registerToken(t *testing.T, e *echo.Echo, sqlDB *sql.DB, email, password, name, role string) string {
	t.Helper()
	body := fmt.Sprintf(`{"email":%q,"password":%q,"name":%q}`, email, password, name)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("register %s: %d %s", email, rec.Code, rec.Body.String())
	}
	if role != "client" {
		if _, err := sqlDB.Exec("UPDATE users SET role=$1 WHERE lower(email)=lower($2)", role, email); err != nil {
			t.Fatalf("set role: %v", err)
		}
		// Re-login to get a fresh session bound to the updated role
		lbody := fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)
		reqL := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(lbody))
		reqL.Header.Set("Content-Type", "application/json")
		recL := httptest.NewRecorder()
		e.ServeHTTP(recL, reqL)
		if recL.Code != 200 {
			t.Fatalf("login %s: %d %s", email, recL.Code, recL.Body.String())
		}
		cookie := recL.Header().Get("Set-Cookie")
		return strings.Split(strings.Split(cookie, "session_token=")[1], ";")[0]
	}
	cookie := rec.Header().Get("Set-Cookie")
	return strings.Split(strings.Split(cookie, "session_token=")[1], ";")[0]
}

func doReq(e *echo.Echo, method, path, body, token string) *httptest.ResponseRecorder {
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, path, bytes.NewBufferString(body))
		r.Header.Set("Content-Type", "application/json")
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	if token != "" {
		r.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, r)
	return rec
}

const validProperty = `{"title":"Seaside Villa","description":"Luxury villa","listing_type":"sale","status":"published","property_type":"villa","price_amount":2500000,"price_currency":"USD","bedrooms":4,"bathrooms":5,"area_value":450,"area_unit":"sqm","address_line":"1 Avenue d'Ostende","city":"Monaco","country":"Monaco","features":{"has_pool":true,"year_built":2019}}`

func TestPropertyCRUDAndAuthz(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(t, q, cfg)
	sqlDB, _ := sql.Open("postgres", cfg.DatabaseURL)
	defer sqlDB.Close()

	agentA := registerToken(t, e, sqlDB, "agenta@example.com", "password123", "Agent A", "agent")
	agentB := registerToken(t, e, sqlDB, "agentb@example.com", "password123", "Agent B", "agent")
	client := registerToken(t, e, sqlDB, "client@example.com", "password123", "Client", "client")
	admin := registerToken(t, e, sqlDB, "admin@example.com", "password123", "Admin", "admin")

	// 1. Client cannot create (403)
	rec := doReq(e, "POST", "/api/v1/properties", validProperty, client)
	if rec.Code != 403 {
		t.Fatalf("client create should be 403, got %d %s", rec.Code, rec.Body.String())
	}
	// 2. Unauthenticated cannot create (401)
	rec = doReq(e, "POST", "/api/v1/properties", validProperty, "")
	if rec.Code != 401 {
		t.Fatalf("unauth create should be 401, got %d", rec.Code)
	}
	// 3. Agent A creates (201), agent_id derived from session
	rec = doReq(e, "POST", "/api/v1/properties", validProperty, agentA)
	if rec.Code != 201 {
		t.Fatalf("agent create: %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	propID, _ := created["id"].(string)
	if propID == "" {
		t.Fatalf("created property has no id: %v", created)
	}
	var agentAID string
	_ = sqlDB.QueryRow("SELECT id FROM users WHERE email='agenta@example.com'").Scan(&agentAID)
	if created["agent_id"] != agentAID {
		t.Fatalf("agent_id must come from session: got %v want %v", created["agent_id"], agentAID)
	}
	// 4. Spoof attempt: body with foreign agent_id field is ignored
	spoof := strings.Replace(validProperty, `"title":"Seaside Villa"`, `"title":"Spoof","agent_id":"00000000-0000-7000-8000-000000000099"`, 1)
	rec = doReq(e, "POST", "/api/v1/properties", spoof, agentA)
	if rec.Code != 201 {
		t.Fatalf("spoof create: %d %s", rec.Code, rec.Body.String())
	}
	var spoofed map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &spoofed)
	if spoofed["agent_id"] != agentAID {
		t.Fatalf("spoofed agent_id must be ignored: got %v want %v", spoofed["agent_id"], agentAID)
	}
	spoofID, _ := spoofed["id"].(string)

	// 5. Published readable without auth
	rec = doReq(e, "GET", "/api/v1/properties/"+propID, "", "")
	if rec.Code != 200 {
		t.Fatalf("public get published: %d %s", rec.Code, rec.Body.String())
	}
	// 6. Public list contains it, and only published
	rec = doReq(e, "GET", "/api/v1/properties", "", "")
	if rec.Code != 200 {
		t.Fatalf("public list: %d", rec.Code)
	}
	var list map[string][]map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list["properties"]) != 2 {
		t.Fatalf("expected 2 published, got %d", len(list["properties"]))
	}

	// 7. Draft: create as agent A with status draft
	draft := strings.Replace(validProperty, `"status":"published"`, `"status":"draft"`, 1)
	draft = strings.Replace(draft, `"title":"Seaside Villa"`, `"title":"Draft Flat"`, 1)
	rec = doReq(e, "POST", "/api/v1/properties", draft, agentA)
	if rec.Code != 201 {
		t.Fatalf("draft create: %d %s", rec.Code, rec.Body.String())
	}
	var draftObj map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &draftObj)
	draftID, _ := draftObj["id"].(string)

	// 7a. Unauthenticated cannot read draft (401)
	rec = doReq(e, "GET", "/api/v1/properties/"+draftID, "", "")
	if rec.Code != 401 {
		t.Fatalf("unauth draft read should be 401, got %d", rec.Code)
	}
	// 7b. Unrelated agent B cannot read draft (403)
	rec = doReq(e, "GET", "/api/v1/properties/"+draftID, "", agentB)
	if rec.Code != 403 {
		t.Fatalf("agentB draft read should be 403, got %d %s", rec.Code, rec.Body.String())
	}
	// 7c. Client cannot read draft (403)
	rec = doReq(e, "GET", "/api/v1/properties/"+draftID, "", client)
	if rec.Code != 403 {
		t.Fatalf("client draft read should be 403, got %d", rec.Code)
	}
	// 7d. Owner CAN read own draft (200)
	rec = doReq(e, "GET", "/api/v1/properties/"+draftID, "", agentA)
	if rec.Code != 200 {
		t.Fatalf("owner draft read should be 200, got %d", rec.Code)
	}
	// 7e. Admin CAN read any draft (200)
	rec = doReq(e, "GET", "/api/v1/properties/"+draftID, "", admin)
	if rec.Code != 200 {
		t.Fatalf("admin draft read should be 200, got %d", rec.Code)
	}
	// 7f. Draft NOT in public list
	rec = doReq(e, "GET", "/api/v1/properties", "", "")
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	for _, p := range list["properties"] {
		if p["id"] == draftID {
			t.Fatalf("draft must not appear in public list")
		}
	}

	// 8. Cross-agent update rejected (403)
	upd := strings.Replace(validProperty, `"title":"Seaside Villa"`, `"title":"Hijacked"`, 1)
	rec = doReq(e, "PUT", "/api/v1/properties/"+propID, upd, agentB)
	if rec.Code != 403 {
		t.Fatalf("agentB update of agentA property should be 403, got %d %s", rec.Code, rec.Body.String())
	}
	// 9. Owner update succeeds
	rec = doReq(e, "PUT", "/api/v1/properties/"+propID, upd, agentA)
	if rec.Code != 200 {
		t.Fatalf("owner update: %d %s", rec.Code, rec.Body.String())
	}
	var updated map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated["title"] != "Hijacked" {
		t.Fatalf("update did not apply: %v", updated["title"])
	}
	// 10. Cross-agent delete rejected (403)
	rec = doReq(e, "DELETE", "/api/v1/properties/"+propID, "", agentB)
	if rec.Code != 403 {
		t.Fatalf("agentB delete should be 403, got %d", rec.Code)
	}
	// 11. Admin can update any property
	upd2 := strings.Replace(validProperty, `"title":"Seaside Villa"`, `"title":"Admin Edited"`, 1)
	rec = doReq(e, "PUT", "/api/v1/properties/"+propID, upd2, admin)
	if rec.Code != 200 {
		t.Fatalf("admin update: %d %s", rec.Code, rec.Body.String())
	}
	// 12. Admin can create (201)
	rec = doReq(e, "POST", "/api/v1/properties", validProperty, admin)
	if rec.Code != 201 {
		t.Fatalf("admin create: %d %s", rec.Code, rec.Body.String())
	}
	// 13. Owner delete succeeds; verify gone
	rec = doReq(e, "DELETE", "/api/v1/properties/"+spoofID, "", agentA)
	if rec.Code != 200 {
		t.Fatalf("owner delete: %d %s", rec.Code, rec.Body.String())
	}
	rec = doReq(e, "GET", "/api/v1/properties/"+spoofID, "", admin)
	if rec.Code != 404 {
		t.Fatalf("deleted property should be 404, got %d", rec.Code)
	}
	// 14. Admin delete any
	rec = doReq(e, "DELETE", "/api/v1/properties/"+propID, "", admin)
	if rec.Code != 200 {
		t.Fatalf("admin delete: %d %s", rec.Code, rec.Body.String())
	}
}

func TestPropertyValidation(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(t, q, cfg)
	sqlDB, _ := sql.Open("postgres", cfg.DatabaseURL)
	defer sqlDB.Close()
	agent := registerToken(t, e, sqlDB, "val@example.com", "password123", "Val", "agent")

	cases := []struct {
		name string
		body string
	}{
		{"missing title", `{"listing_type":"sale","property_type":"villa","price_amount":100,"price_currency":"USD","address_line":"a","city":"c","country":"co"}`},
		{"bad listing_type", `{"title":"t","listing_type":"lease","property_type":"villa","price_amount":100,"price_currency":"USD","address_line":"a","city":"c","country":"co"}`},
		{"bad property_type", `{"title":"t","listing_type":"sale","property_type":"castle","price_amount":100,"price_currency":"USD","address_line":"a","city":"c","country":"co"}`},
		{"zero price", `{"title":"t","listing_type":"sale","property_type":"villa","price_amount":0,"price_currency":"USD","address_line":"a","city":"c","country":"co"}`},
		{"bad currency", `{"title":"t","listing_type":"sale","property_type":"villa","price_amount":100,"price_currency":"US","address_line":"a","city":"c","country":"co"}`},
		{"missing city", `{"title":"t","listing_type":"sale","property_type":"villa","price_amount":100,"price_currency":"USD","address_line":"a","country":"co"}`},
	}
	for _, tc := range cases {
		rec := doReq(e, "POST", "/api/v1/properties", tc.body, agent)
		if rec.Code != 400 {
			t.Errorf("%s: expected 400 got %d %s", tc.name, rec.Code, rec.Body.String())
		}
	}
	// Default status is draft when omitted
	rec := doReq(e, "POST", "/api/v1/properties", `{"title":"No Status","listing_type":"rent","property_type":"apartment","price_amount":1500,"price_currency":"EUR","address_line":"a","city":"c","country":"co"}`, agent)
	if rec.Code != 201 {
		t.Fatalf("default status create: %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created["status"] != "draft" {
		t.Fatalf("default status should be draft, got %v", created["status"])
	}
}

func TestCurrencyConversion(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(t, q, cfg)
	sqlDB, _ := sql.Open("postgres", cfg.DatabaseURL)
	defer sqlDB.Close()
	agent := registerToken(t, e, sqlDB, "fx@example.com", "password123", "Fx", "agent")

	// Canonical USD 1,000,000 published
	rec := doReq(e, "POST", "/api/v1/properties", `{"title":"FX House","listing_type":"sale","status":"published","property_type":"house","price_amount":1000000,"price_currency":"USD","address_line":"a","city":"c","country":"co"}`, agent)
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id, _ := created["id"].(string)

	// Seeded USD->EUR = 0.92 => 920,000
	rec = doReq(e, "GET", "/api/v1/properties/"+id+"?currency=EUR", "", "")
	if rec.Code != 200 {
		t.Fatalf("get EUR: %d", rec.Code)
	}
	var got map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	dp, _ := got["display_price"].(map[string]interface{})
	if dp["currency"] != "EUR" {
		t.Fatalf("display currency: %v", dp)
	}
	if amt, _ := dp["amount"].(float64); amt != 920000 {
		t.Fatalf("USD 1M * 0.92 should be 920000, got %v", amt)
	}
	if got["price_amount"] != "1000000.00" || got["price_currency"] != "USD" {
		t.Fatalf("canonical must be untouched: %v %v", got["price_amount"], got["price_currency"])
	}
	// USD->NGN = 1550 => 1,550,000,000
	rec = doReq(e, "GET", "/api/v1/properties/"+id+"?currency=NGN", "", "")
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	dp, _ = got["display_price"].(map[string]interface{})
	if amt, _ := dp["amount"].(float64); amt != 1550000000 {
		t.Fatalf("USD 1M * 1550 should be 1550000000, got %v", amt)
	}
	// Unknown currency falls back to canonical (no error)
	rec = doReq(e, "GET", "/api/v1/properties/"+id+"?currency=XXX", "", "")
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	dp, _ = got["display_price"].(map[string]interface{})
	if dp["currency"] != "USD" {
		t.Fatalf("unknown currency should fall back to USD, got %v", dp)
	}
	// List endpoint also converts
	rec = doReq(e, "GET", "/api/v1/properties?currency=GBP", "", "")
	if rec.Code != 200 {
		t.Fatalf("list GBP: %d", rec.Code)
	}
	var list map[string][]map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list["properties"]) != 1 {
		t.Fatalf("expected 1, got %d", len(list["properties"]))
	}
	// USD->GBP = 0.79 => 790,000
	ldp, _ := list["properties"][0]["display_price"].(map[string]interface{})
	if amt, _ := ldp["amount"].(float64); amt != 790000 {
		t.Fatalf("USD 1M * 0.79 should be 790000, got %v", amt)
	}
	// Rate actually used comes from DB (prove read-time computation)
	var rate string
	_ = sqlDB.QueryRow("SELECT rate FROM exchange_rates WHERE base_currency='USD' AND target_currency='EUR'").Scan(&rate)
	if rate != "0.92" {
		t.Fatalf("seeded rate changed? got %s", rate)
	}
	_ = context.Background
}
