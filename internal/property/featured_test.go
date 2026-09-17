//go:build integration

package property

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"

	"github.com/townandsea/townandsea/internal/admin"
	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
)

// featuredEcho registers the Stage-12C routes (admin feature toggle + public
// featured list) on top of the shared auth routes. Separate from newEcho so
// the existing Stage-02 test file stays untouched. Helpers doReq /
// registerToken / testSetup come from property_test.go (same package).
func featuredEcho(t *testing.T, q *db.Queries, cfg *config.Config) *echo.Echo {
	t.Helper()
	e := echo.New()
	ah := auth.NewHandler(q, cfg)
	ph := NewHandler(q, cfg)
	adminH := admin.NewHandler(q)
	api := e.Group("/api/v1")
	api.Use(auth.SessionMiddleware(q, cfg))
	api.POST("/auth/register", ah.Register)
	api.POST("/auth/login", ah.Login)
	api.GET("/properties/featured", ph.Featured)
	adminG := api.Group("/admin")
	adminG.Use(auth.RequireRole("admin"))
	adminG.POST("/properties/:id/feature", adminH.FeatureProperty)
	adminG.DELETE("/properties/:id/feature", adminH.UnfeatureProperty)
	return e
}

// insertProperty writes a published property directly (test setup only).
func insertProperty(t *testing.T, sqlDB *sql.DB, agentID, title string, featured bool) string {
	t.Helper()
	if agentID == "" {
		if err := sqlDB.QueryRow("SELECT id FROM users WHERE role='agent' LIMIT 1").Scan(&agentID); err != nil {
			t.Fatalf("no agent user: %v", err)
		}
	}
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatalf("uuid: %v", err)
	}
	_, err = sqlDB.Exec(`INSERT INTO properties
		(id, agent_id, title, description, listing_type, status, property_type,
		 price_amount, price_currency, address_line, city, region, country, postal_code, featured)
		VALUES ($1,$2,$3,'d','sale','published','villa','1000000','USD','addr','Monaco','','Monaco','98000',$4)`,
		id.String(), agentID, title, featured)
	if err != nil {
		t.Fatalf("insert property: %v", err)
	}
	return id.String()
}

func TestFeaturedFallbackAndOrdering(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e := featuredEcho(t, q, cfg)
	sqlDB, _ := sql.Open("postgres", cfg.DatabaseURL)
	defer sqlDB.Close()

	adminToken := registerToken(t, e, sqlDB, "featadmin@example.com", "password123", "Admin", "admin")

	agentID := ""
	if err := sqlDB.QueryRow("SELECT id FROM users WHERE lower(email)=lower('featagent@example.com')").Scan(&agentID); err != nil {
		registerToken(t, e, sqlDB, "featagent@example.com", "password123", "Agent", "agent")
		if err := sqlDB.QueryRow("SELECT id FROM users WHERE lower(email)=lower('featagent@example.com')").Scan(&agentID); err != nil {
			t.Fatalf("agent lookup: %v", err)
		}
	}

	// 8 published listings owned by the agent.
	var ids []string
	for i := 1; i <= 8; i++ {
		ids = append(ids, insertProperty(t, sqlDB, agentID, fmt.Sprintf("Feature Pad %d", i), false))
	}

	// Feature the two OLDEST properties via the admin API.
	for _, id := range ids[:2] {
		rec := doReq(e, "POST", "/api/v1/admin/properties/"+id+"/feature", "", adminToken)
		if rec.Code != 200 {
			t.Fatalf("feature %s: %d %s", id, rec.Code, rec.Body.String())
		}
	}

	// Public featured list, default limit 6: 2 featured + 4 padding,
	// no duplicates, everything published.
	rec := doReq(e, "GET", "/api/v1/properties/featured", "", "")
	if rec.Code != 200 {
		t.Fatalf("featured list: %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Properties []struct {
			ID       string `json:"id"`
			Title    string `json:"title"`
			Featured bool   `json:"featured"`
			Status   string `json:"status"`
		} `json:"properties"`
		Limit int `json:"limit"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Limit != 6 {
		t.Fatalf("default limit should be 6, got %d", body.Limit)
	}
	if len(body.Properties) != 6 {
		t.Fatalf("expected 6 padded results, got %d", len(body.Properties))
	}
	featuredCount := 0
	seen := map[string]bool{}
	for i, p := range body.Properties {
		if p.Status != "published" {
			t.Fatalf("result %d not published", i)
		}
		if seen[p.ID] {
			t.Fatalf("duplicate id in results: %s", p.ID)
		}
		seen[p.ID] = true
		if p.Featured {
			featuredCount++
		}
	}
	if featuredCount != 2 {
		t.Fatalf("expected exactly 2 real-featured rows, got %d", featuredCount)
	}
	if !seen[ids[0]] || !seen[ids[1]] {
		t.Fatalf("featured properties missing from results")
	}

	// Fallback still fills the grid when nothing is featured.
	for _, id := range ids[:2] {
		rec := doReq(e, "DELETE", "/api/v1/admin/properties/"+id+"/feature", "", adminToken)
		if rec.Code != 200 {
			t.Fatalf("unfeature: %d %s", rec.Code, rec.Body.String())
		}
	}
	rec = doReq(e, "GET", "/api/v1/properties/featured?limit=6", "", "")
	if rec.Code != 200 {
		t.Fatalf("featured list after unfeature: %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Properties) != 6 {
		t.Fatalf("fallback should still fill to 6, got %d", len(body.Properties))
	}
	for _, p := range body.Properties {
		if p.Featured {
			t.Fatalf("no property should be featured after unfeaturing all")
		}
	}
}

func TestFeaturedAdminGating(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e := featuredEcho(t, q, cfg)
	sqlDB, _ := sql.Open("postgres", cfg.DatabaseURL)
	defer sqlDB.Close()

	adminToken := registerToken(t, e, sqlDB, "gateadmin@example.com", "password123", "Admin", "admin")
	agentToken := registerToken(t, e, sqlDB, "gateagent@example.com", "password123", "Agent", "agent")
	clientToken := registerToken(t, e, sqlDB, "gateclient@example.com", "password123", "Client", "client")

	agentID := ""
	if err := sqlDB.QueryRow("SELECT id FROM users WHERE lower(email)=lower('gateagent@example.com')").Scan(&agentID); err != nil {
		t.Fatalf("agent lookup: %v", err)
	}
	propID := insertProperty(t, sqlDB, agentID, "Gate Target", false)
	featurePath := "/api/v1/admin/properties/" + propID + "/feature"

	// Unauthenticated -> 401 (RequireRole middleware, no session).
	if rec := doReq(e, "POST", featurePath, "", ""); rec.Code != 401 {
		t.Fatalf("unauth feature should be 401, got %d", rec.Code)
	}
	// Client -> 403.
	if rec := doReq(e, "POST", featurePath, "", clientToken); rec.Code != 403 {
		t.Fatalf("client feature should be 403, got %d", rec.Code)
	}
	// Agent -> 403.
	if rec := doReq(e, "POST", featurePath, "", agentToken); rec.Code != 403 {
		t.Fatalf("agent feature should be 403, got %d", rec.Code)
	}
	// Admin -> 200 with featured=true.
	rec := doReq(e, "POST", featurePath, "", adminToken)
	if rec.Code != 200 {
		t.Fatalf("admin feature should be 200, got %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"featured":true`) {
		t.Fatalf("feature response should carry featured=true: %s", rec.Body.String())
	}
	// DELETE flips it back.
	rec = doReq(e, "DELETE", featurePath, "", adminToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"featured":false`) {
		t.Fatalf("unfeature should be 200 featured=false, got %d %s", rec.Code, rec.Body.String())
	}
	// Unknown property -> 404.
	missing, _ := uuid.NewV7()
	if rec := doReq(e, "POST", "/api/v1/admin/properties/"+missing.String()+"/feature", "", adminToken); rec.Code != 404 {
		t.Fatalf("unknown property should be 404, got %d", rec.Code)
	}
	// Invalid id -> 400.
	if rec := doReq(e, "POST", "/api/v1/admin/properties/not-a-uuid/feature", "", adminToken); rec.Code != 400 {
		t.Fatalf("invalid id should be 400, got %d", rec.Code)
	}
}
