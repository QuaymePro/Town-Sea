//go:build integration

package lead

import (
	"bytes"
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
	"github.com/townandsea/townandsea/internal/property"
)

func testSetup(t *testing.T) (*db.Queries, *config.Config, *sql.DB, func()) {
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
	_, _ = sqlDB.Exec("DELETE FROM inquiries")
	_, _ = sqlDB.Exec("DELETE FROM leads")
	_, _ = sqlDB.Exec("DELETE FROM properties")
	_, _ = sqlDB.Exec("DELETE FROM users")
	q := db.New(sqlDB)
	cfg := &config.Config{ListenAddr: ":0", DatabaseURL: dbURL, Environment: "development"}
	cleanup := func() {
		_, _ = sqlDB.Exec("DELETE FROM sessions")
		_, _ = sqlDB.Exec("DELETE FROM inquiries")
		_, _ = sqlDB.Exec("DELETE FROM leads")
		_, _ = sqlDB.Exec("DELETE FROM properties")
		_, _ = sqlDB.Exec("DELETE FROM users")
		sqlDB.Close()
	}
	return q, cfg, sqlDB, cleanup
}

func newEcho(q *db.Queries, cfg *config.Config) *echo.Echo {
	e := echo.New()
	ah := auth.NewHandler(q, cfg)
	ph := property.NewHandler(q, cfg)
	lh := NewHandler(q, cfg)
	api := e.Group("/api/v1")
	api.Use(auth.SessionMiddleware(q, cfg))
	api.POST("/auth/register", ah.Register)
	api.POST("/auth/login", ah.Login)
	api.POST("/inquiries", lh.CreateInquiry)
	api.POST("/contact", lh.CreateContact)
	propW := api.Group("/properties")
	propW.Use(auth.RequireRole("agent", "admin"))
	propW.POST("", ph.Create)
	leads := api.Group("/leads")
	leads.Use(auth.RequireRole("agent", "admin"))
	leads.GET("", lh.List)
	leads.GET("/:id", lh.Get)
	leads.PATCH("/:id", lh.Patch)
	inq := api.Group("/inquiries")
	inq.Use(auth.RequireRole("agent", "admin"))
	inq.GET("/:id", lh.GetInquiry)
	return e
}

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
		lbody := fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)
		reqL := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(lbody))
		reqL.Header.Set("Content-Type", "application/json")
		recL := httptest.NewRecorder()
		e.ServeHTTP(recL, reqL)
		if recL.Code != 200 {
			t.Fatalf("login %s: %d %s", email, rec.Code, recL.Body.String())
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

const propTmpl = `{"title":%q,"listing_type":"sale","status":%q,"property_type":"villa","price_amount":1000000,"price_currency":"USD","address_line":"1 Ave","city":"Monaco","country":"Monaco"}`

func createProperty(t *testing.T, e *echo.Echo, token, title, status string) string {
	t.Helper()
	rec := doReq(e, "POST", "/api/v1/properties", fmt.Sprintf(propTmpl, title, status), token)
	if rec.Code != 201 {
		t.Fatalf("create property %s: %d %s", title, rec.Code, rec.Body.String())
	}
	var created map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("no property id: %s", rec.Body.String())
	}
	return id
}

func userID(t *testing.T, sqlDB *sql.DB, email string) string {
	t.Helper()
	var id string
	if err := sqlDB.QueryRow("SELECT id FROM users WHERE lower(email)=lower($1)", email).Scan(&id); err != nil {
		t.Fatalf("user id %s: %v", email, err)
	}
	return id
}

func TestInquirySubmissionAndDedup(t *testing.T) {
	q, cfg, sqlDB, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(q, cfg)

	agentA := registerToken(t, e, sqlDB, "agenta@example.com", "password123", "Agent A", "agent")
	agentB := registerToken(t, e, sqlDB, "agentb@example.com", "password123", "Agent B", "agent")
	propA := createProperty(t, e, agentA, "Villa A", "published")
	propB := createProperty(t, e, agentB, "Villa B", "published")
	draft := createProperty(t, e, agentA, "Draft", "draft")
	agentAID := userID(t, sqlDB, "agenta@example.com")

	// 1. Inquiry on published property succeeds (no auth needed)
	body := fmt.Sprintf(`{"property_id":%q,"name":"Buyer Bea","email":"bea@example.com","message":"Interested!"}`, propA)
	rec := doReq(e, "POST", "/api/v1/inquiries", body, "")
	if rec.Code != 201 {
		t.Fatalf("inquiry: %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	leadID, inquiryID := created["lead_id"], created["inquiry_id"]
	if leadID == "" || inquiryID == "" {
		t.Fatalf("missing ids: %s", rec.Body.String())
	}
	// DB row: status new, assigned to A, source property_inquiry
	var status, agentID, source string
	var agentNull bool
	_ = sqlDB.QueryRow("SELECT status, agent_id, source FROM leads WHERE id=$1", leadID).Scan(&status, &agentID, &source)
	if status != "new" || agentID != agentAID || source != "property_inquiry" {
		t.Fatalf("lead row wrong: status=%s agent=%s want %s source=%s", status, agentID, agentAID, source)
	}
	_ = agentNull

	// 2. Inquiry on draft rejected (404, no leak)
	rec = doReq(e, "POST", "/api/v1/inquiries", fmt.Sprintf(`{"property_id":%q,"name":"X","email":"x@example.com","message":"hi"}`, draft), "")
	if rec.Code != 404 {
		t.Fatalf("draft inquiry should be 404, got %d %s", rec.Code, rec.Body.String())
	}
	// 3. Unknown property rejected
	rec = doReq(e, "POST", "/api/v1/inquiries", `{"property_id":"00000000-0000-7000-8000-000000000001","name":"X","email":"x@example.com","message":"hi"}`, "")
	if rec.Code != 404 {
		t.Fatalf("unknown property should be 404, got %d", rec.Code)
	}
	// 4. Validation: missing fields
	for _, b := range []string{
		fmt.Sprintf(`{"property_id":%q,"email":"v@example.com","message":"hi"}`, propA),
		fmt.Sprintf(`{"property_id":%q,"name":"V","email":"not-an-email","message":"hi"}`, propA),
		fmt.Sprintf(`{"property_id":%q,"name":"V","email":"v@example.com","message":""}`, propA),
	} {
		if rec := doReq(e, "POST", "/api/v1/inquiries", b, ""); rec.Code != 400 {
			t.Fatalf("invalid inquiry should be 400, got %d %s", rec.Code, rec.Body.String())
		}
	}

	// 5. Dedup: same email via Agent B's property → SAME lead, agent stays A
	body2 := fmt.Sprintf(`{"property_id":%q,"name":"Buyer Bea","email":"BEA@example.com","phone":"+377000000","message":"Also this one"}`, propB)
	rec = doReq(e, "POST", "/api/v1/inquiries", body2, "")
	if rec.Code != 201 {
		t.Fatalf("second inquiry: %d %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created["lead_id"] != leadID {
		t.Fatalf("dedup failed: new lead %s, want %s", created["lead_id"], leadID)
	}
	var count int
	_ = sqlDB.QueryRow("SELECT COUNT(*) FROM leads WHERE lower(email)='bea@example.com'").Scan(&count)
	if count != 1 {
		t.Fatalf("expected exactly 1 lead row, got %d", count)
	}
	var afterAgent, phone string
	_ = sqlDB.QueryRow("SELECT agent_id, phone FROM leads WHERE id=$1", leadID).Scan(&afterAgent, &phone)
	if afterAgent != agentAID {
		t.Fatalf("agent assignment overwritten: got %s want %s", afterAgent, agentAID)
	}
	if phone != "+377000000" {
		t.Fatalf("phone fill-in failed: got %q", phone)
	}
	// 6. Name NOT overwritten by thinner resubmission
	body3 := fmt.Sprintf(`{"property_id":%q,"name":"B","email":"bea@example.com","message":"again"}`, propA)
	_ = doReq(e, "POST", "/api/v1/inquiries", body3, "")
	var name string
	_ = sqlDB.QueryRow("SELECT name FROM leads WHERE id=$1", leadID).Scan(&name)
	if name != "Buyer Bea" {
		t.Fatalf("name overwritten: got %q", name)
	}
	// 7. Lead now has 3 inquiries
	var inqCount int
	_ = sqlDB.QueryRow("SELECT COUNT(*) FROM inquiries WHERE lead_id=$1", leadID).Scan(&inqCount)
	if inqCount != 3 {
		t.Fatalf("expected 3 inquiries, got %d", inqCount)
	}
}

func TestContactAndVisibility(t *testing.T) {
	q, cfg, sqlDB, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(q, cfg)

	agentA := registerToken(t, e, sqlDB, "agenta@example.com", "password123", "Agent A", "agent")
	agentB := registerToken(t, e, sqlDB, "agentb@example.com", "password123", "Agent B", "agent")
	client := registerToken(t, e, sqlDB, "client@example.com", "password123", "Client", "client")
	admin := registerToken(t, e, sqlDB, "admin@example.com", "password123", "Admin", "admin")
	propA := createProperty(t, e, agentA, "Villa A", "published")
	agentAID, agentBID := userID(t, sqlDB, "agenta@example.com"), userID(t, sqlDB, "agentb@example.com")

	// 1. General contact creates UNASSIGNED lead + NULL-property inquiry (message preserved)
	rec := doReq(e, "POST", "/api/v1/contact", `{"name":"Curious","email":"curious@example.com","message":"Tell me more"}`, "")
	if rec.Code != 201 {
		t.Fatalf("contact: %d %s", rec.Code, rec.Body.String())
	}
	var cResp map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &cResp)
	contactLeadID := cResp["lead_id"]
	if cResp["inquiry_id"] == "" {
		t.Fatalf("contact should return inquiry_id: %s", rec.Body.String())
	}
	var agentID sql.NullString
	var source string
	_ = sqlDB.QueryRow("SELECT agent_id, source FROM leads WHERE id=$1", contactLeadID).Scan(&agentID, &source)
	if agentID.Valid {
		t.Fatalf("contact lead must be unassigned")
	}
	if source != "contact_us" {
		t.Fatalf("source: %s", source)
	}
	var n int
	var propNull bool
	_ = sqlDB.QueryRow("SELECT COUNT(*), bool_and(property_id IS NULL) FROM inquiries WHERE lead_id=$1", contactLeadID).Scan(&n, &propNull)
	if n != 1 || !propNull {
		t.Fatalf("contact must create exactly 1 NULL-property inquiry, got count=%d null=%v", n, propNull)
	}
	var msg string
	_ = sqlDB.QueryRow("SELECT message FROM inquiries WHERE lead_id=$1", contactLeadID).Scan(&msg)
	if msg != "Tell me more" {
		t.Fatalf("contact message not preserved: %q", msg)
	}

	// 2. Unassigned lead: invisible to agents, visible to admin
	if rec := doReq(e, "GET", "/api/v1/leads/"+contactLeadID, "", agentA); rec.Code != 403 {
		t.Fatalf("agent GET unassigned should be 403, got %d", rec.Code)
	}
	if rec := doReq(e, "GET", "/api/v1/leads/"+contactLeadID, "", admin); rec.Code != 200 {
		t.Fatalf("admin GET unassigned should be 200, got %d", rec.Code)
	}

	// 3. Property inquiry creates assigned lead for A
	rec = doReq(e, "POST", "/api/v1/inquiries", fmt.Sprintf(`{"property_id":%q,"name":"Buyer","email":"buyer@example.com","message":"hi"}`, propA), "")
	_ = json.Unmarshal(rec.Body.Bytes(), &cResp)
	assignedLeadID := cResp["lead_id"]

	// 4. Agent A lists → sees own only; agent B list excludes it
	rec = doReq(e, "GET", "/api/v1/leads", "", agentA)
	var list map[string][]map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list["leads"]) != 1 || list["leads"][0]["id"] != assignedLeadID {
		t.Fatalf("agentA list wrong: %s", rec.Body.String())
	}
	rec = doReq(e, "GET", "/api/v1/leads", "", agentB)
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list["leads"]) != 0 {
		t.Fatalf("agentB list should be empty: %s", rec.Body.String())
	}
	// 5. Cross-agent direct GET → 403
	if rec := doReq(e, "GET", "/api/v1/leads/"+assignedLeadID, "", agentB); rec.Code != 403 {
		t.Fatalf("agentB GET A's lead should be 403, got %d", rec.Code)
	}
	// 6. Client + unauthenticated: NO read access anywhere
	if rec := doReq(e, "GET", "/api/v1/leads", "", client); rec.Code != 403 {
		t.Fatalf("client list should be 403, got %d", rec.Code)
	}
	if rec := doReq(e, "GET", "/api/v1/leads/"+assignedLeadID, "", client); rec.Code != 403 {
		t.Fatalf("client GET should be 403, got %d", rec.Code)
	}
	if rec := doReq(e, "GET", "/api/v1/leads", "", ""); rec.Code != 401 {
		t.Fatalf("unauth list should be 401, got %d", rec.Code)
	}
	if rec := doReq(e, "GET", "/api/v1/leads/"+assignedLeadID, "", ""); rec.Code != 401 {
		t.Fatalf("unauth GET should be 401, got %d", rec.Code)
	}
	// 7. Lead detail embeds inquiries
	rec = doReq(e, "GET", "/api/v1/leads/"+assignedLeadID, "", agentA)
	if rec.Code != 200 {
		t.Fatalf("owner GET: %d", rec.Code)
	}
	var detail map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &detail)
	inqs, _ := detail["inquiries"].([]interface{})
	if len(inqs) != 1 {
		t.Fatalf("expected 1 embedded inquiry: %s", rec.Body.String())
	}

	// 8. Status: owner can update; non-assigned cannot
	rec = doReq(e, "PATCH", "/api/v1/leads/"+assignedLeadID, `{"status":"contacted"}`, agentA)
	if rec.Code != 200 {
		t.Fatalf("owner status update: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(e, "PATCH", "/api/v1/leads/"+assignedLeadID, `{"status":"qualified"}`, agentB); rec.Code != 403 {
		t.Fatalf("agentB status update should be 403, got %d", rec.Code)
	}
	if rec := doReq(e, "PATCH", "/api/v1/leads/"+assignedLeadID, `{"status":"bogus"}`, agentA); rec.Code != 400 {
		t.Fatalf("bad status should be 400, got %d", rec.Code)
	}

	// 9. Reassign: agent rejected even on own lead; admin succeeds
	reassign := fmt.Sprintf(`{"agent_id":%q}`, agentBID)
	if rec := doReq(e, "PATCH", "/api/v1/leads/"+assignedLeadID, reassign, agentA); rec.Code != 403 {
		t.Fatalf("agent reassign should be 403, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(e, "PATCH", "/api/v1/leads/"+assignedLeadID, reassign, admin); rec.Code != 200 {
		t.Fatalf("admin reassign: %d %s", rec.Code, rec.Body.String())
	}
	var nowAgent string
	_ = sqlDB.QueryRow("SELECT agent_id FROM leads WHERE id=$1", assignedLeadID).Scan(&nowAgent)
	if nowAgent != agentBID {
		t.Fatalf("reassign failed: %s want %s", nowAgent, agentBID)
	}
	// After reassign, B can see it and A cannot
	if rec := doReq(e, "GET", "/api/v1/leads/"+assignedLeadID, "", agentB); rec.Code != 200 {
		t.Fatalf("agentB GET after reassign should be 200, got %d", rec.Code)
	}
	if rec := doReq(e, "GET", "/api/v1/leads/"+assignedLeadID, "", agentA); rec.Code != 403 {
		t.Fatalf("agentA GET after reassign should be 403, got %d", rec.Code)
	}
	_ = agentAID
}

func TestSingleInquiryGet(t *testing.T) {
	q, cfg, sqlDB, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(q, cfg)

	agentA := registerToken(t, e, sqlDB, "agenta@example.com", "password123", "Agent A", "agent")
	agentB := registerToken(t, e, sqlDB, "agentb@example.com", "password123", "Agent B", "agent")
	client := registerToken(t, e, sqlDB, "client@example.com", "password123", "Client", "client")
	propA := createProperty(t, e, agentA, "Villa A", "published")

	rec := doReq(e, "POST", "/api/v1/inquiries", fmt.Sprintf(`{"property_id":%q,"name":"Buyer","email":"buyer@example.com","message":"hi"}`, propA), "")
	var cResp map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &cResp)
	inqID := cResp["inquiry_id"]

	if rec := doReq(e, "GET", "/api/v1/inquiries/"+inqID, "", agentA); rec.Code != 200 {
		t.Fatalf("owner agent inquiry GET: %d", rec.Code)
	}
	if rec := doReq(e, "GET", "/api/v1/inquiries/"+inqID, "", agentB); rec.Code != 403 {
		t.Fatalf("other agent inquiry GET should be 403, got %d", rec.Code)
	}
	if rec := doReq(e, "GET", "/api/v1/inquiries/"+inqID, "", client); rec.Code != 403 {
		t.Fatalf("client inquiry GET should be 403, got %d", rec.Code)
	}
	if rec := doReq(e, "GET", "/api/v1/inquiries/"+inqID, "", ""); rec.Code != 401 {
		t.Fatalf("unauth inquiry GET should be 401, got %d", rec.Code)
	}
}

func TestOutboxHook(t *testing.T) {
	q, cfg, sqlDB, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(q, cfg)

	agentA := registerToken(t, e, sqlDB, "agenta@example.com", "password123", "Agent A", "agent")
	propA := createProperty(t, e, agentA, "Villa A", "published")
	agentAID := userID(t, sqlDB, "agenta@example.com")

	// Property inquiry → exactly one pending outbox row for the listing agent.
	rec := doReq(e, "POST", "/api/v1/inquiries", fmt.Sprintf(`{"property_id":%q,"name":"Buyer","email":"outbox@example.com","message":"hi"}`, propA), "")
	if rec.Code != 201 {
		t.Fatalf("inquiry: %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	var recipient, eventType, status, payload string
	err := sqlDB.QueryRow(
		`SELECT recipient_user_id, event_type, status, payload FROM notification_outbox`,
	).Scan(&recipient, &eventType, &status, &payload)
	if err != nil {
		t.Fatalf("outbox row missing: %v", err)
	}
	if recipient != agentAID {
		t.Fatalf("recipient = %s, want listing agent %s", recipient, agentAID)
	}
	if eventType != "new_inquiry" {
		t.Fatalf("event_type = %q", eventType)
	}
	if status != "pending" {
		t.Fatalf("status = %q, want pending (nothing processes the outbox)", status)
	}
	var p map[string]string
	_ = json.Unmarshal([]byte(payload), &p)
	if p["lead_id"] != created["lead_id"] || p["inquiry_id"] != created["inquiry_id"] || p["property_id"] != propA {
		t.Fatalf("payload IDs wrong: %v", p)
	}
	if p["lead_email"] != "outbox@example.com" || p["lead_name"] != "Buyer" {
		t.Fatalf("payload contact wrong: %v", p)
	}

	// General contact → NO outbox row (no agent to notify).
	rec = doReq(e, "POST", "/api/v1/contact", `{"name":"Curious","email":"nocontact@example.com","message":"hello"}`, "")
	if rec.Code != 201 {
		t.Fatalf("contact: %d", rec.Code)
	}
	var count int
	_ = sqlDB.QueryRow(`SELECT COUNT(*) FROM notification_outbox`).Scan(&count)
	if count != 1 {
		t.Fatalf("contact must not write outbox rows, count = %d", count)
	}
}
