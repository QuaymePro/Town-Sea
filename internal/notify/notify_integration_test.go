//go:build integration

package notify

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"

	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/lead"
)

func openTestDB(t *testing.T) (*sql.DB, *db.Queries, func()) {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres@localhost:5432/townandsea?sslmode=disable"
	}
	sqlDB, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
	for _, tbl := range []string{"notification_outbox", "sessions", "inquiries", "leads", "properties", "users"} {
		if _, err := sqlDB.Exec("DELETE FROM " + tbl); err != nil {
			t.Fatalf("clean %s: %v", tbl, err)
		}
	}
	return sqlDB, db.New(sqlDB), func() {
		for _, tbl := range []string{"notification_outbox", "sessions", "inquiries", "leads", "properties", "users"} {
			_, _ = sqlDB.Exec("DELETE FROM " + tbl)
		}
		sqlDB.Close()
	}
}

// seedOutboxRow creates agent + lead + property + inquiry + a pending outbox
// row via real tables, returning IDs.
func seedOutboxRow(t *testing.T, sqlDB *sql.DB, q *db.Queries) (agentID, leadID, propID, inqID, rowID uuid.UUID) {
	t.Helper()
	var err error
	agentID, _ = uuid.NewV7()
	_, err = sqlDB.Exec(`INSERT INTO users (id, email, password_hash, role, name) VALUES ($1,'agent@example.com','x','agent','Ag')`, agentID)
	if err != nil {
		t.Fatalf("agent: %v", err)
	}
	leadID, _ = uuid.NewV7()
	_, err = sqlDB.Exec(`INSERT INTO leads (id, name, email, status, agent_id, source) VALUES ($1,'Bea','bea@example.com','new',$2,'property_inquiry')`, leadID, agentID)
	if err != nil {
		t.Fatalf("lead: %v", err)
	}
	propID, _ = uuid.NewV7()
	_, err = sqlDB.Exec(`INSERT INTO properties (id, agent_id, title, listing_type, status, property_type, price_amount, price_currency, address_line, city, country) VALUES ($1,$2,'Sea Villa','sale','published','villa',1000000,'USD','1 Ave','Monaco','Monaco')`, propID, agentID)
	if err != nil {
		t.Fatalf("property: %v", err)
	}
	inqID, _ = uuid.NewV7()
	_, err = sqlDB.Exec(`INSERT INTO inquiries (id, lead_id, property_id, message) VALUES ($1,$2,$3,'Love it, call me')`, inqID, leadID, propID)
	if err != nil {
		t.Fatalf("inquiry: %v", err)
	}
	payload, _ := json.Marshal(map[string]string{
		"lead_id": leadID.String(), "inquiry_id": inqID.String(), "property_id": propID.String(),
		"lead_name": "Bea", "lead_email": "bea@example.com",
	})
	rowID, _ = uuid.NewV7()
	_, err = sqlDB.Exec(`INSERT INTO notification_outbox (id, recipient_user_id, event_type, payload, status) VALUES ($1,$2,'new_inquiry',$3,'pending')`, rowID, agentID, string(payload))
	if err != nil {
		t.Fatalf("outbox: %v", err)
	}
	_ = q
	return agentID, leadID, propID, inqID, rowID
}

func rowStatus(t *testing.T, sqlDB *sql.DB, id uuid.UUID) (string, int) {
	t.Helper()
	var status string
	var attempts int
	if err := sqlDB.QueryRow(`SELECT status, attempts FROM notification_outbox WHERE id=$1`, id).Scan(&status, &attempts); err != nil {
		t.Fatalf("status: %v", err)
	}
	return status, attempts
}

func TestProcessorSendsPendingRow(t *testing.T) {
	sqlDB, q, cleanup := openTestDB(t)
	defer cleanup()
	_, _, _, _, rowID := seedOutboxRow(t, sqlDB, q)

	fake := NewFake()
	p := NewProcessor(q, fake, "http://localhost:4321", slog.Default())
	p.processOnce(context.Background())

	if status, attempts := rowStatus(t, sqlDB, rowID); status != "sent" || attempts != 1 {
		t.Fatalf("want sent/1, got %s/%d", status, attempts)
	}
	if len(fake.Sent) != 1 {
		t.Fatalf("expected 1 email, got %d", len(fake.Sent))
	}
	mail := fake.Sent[0]
	if mail.To[0] != "agent@example.com" {
		t.Fatalf("recipient: %v", mail.To)
	}
	for _, want := range []string{"Sea Villa", "Bea", "Love it", "/dashboard/leads/detail?id="} {
		if !strings.Contains(mail.Subject, want) && !strings.Contains(mail.Body, want) {
			t.Fatalf("email missing %q:\n%s\n%s", want, mail.Subject, mail.Body)
		}
	}
}

func TestProcessorRetryExhaustionStaysFailed(t *testing.T) {
	sqlDB, q, cleanup := openTestDB(t)
	defer cleanup()
	_, _, _, _, rowID := seedOutboxRow(t, sqlDB, q)

	fake := NewFake()
	fake.FailNext["agent@example.com"] = 100 // always fail
	p := NewProcessor(q, fake, "http://x", slog.Default())

	// Three passes: pending -> pending -> failed.
	for i := 0; i < 3; i++ {
		p.processOnce(context.Background())
	}
	if status, attempts := rowStatus(t, sqlDB, rowID); status != "failed" || attempts != 3 {
		t.Fatalf("want failed/3, got %s/%d", status, attempts)
	}
	// Fourth pass must NOT pick it up again.
	p.processOnce(context.Background())
	if status, attempts := rowStatus(t, sqlDB, rowID); status != "failed" || attempts != 3 {
		t.Fatalf("failed row re-picked: %s/%d", status, attempts)
	}
	if len(fake.Sent) != 0 {
		t.Fatalf("nothing should have sent")
	}
}

func TestProcessorPanicIsolation(t *testing.T) {
	sqlDB, q, cleanup := openTestDB(t)
	defer cleanup()
	_, _, _, _, rowID := seedOutboxRow(t, sqlDB, q)

	fake := NewFake()
	fake.PanicOn["agent@example.com"] = true
	p := NewProcessor(q, fake, "http://x", slog.Default())

	func() {
		defer func() {
			if recover() != nil {
				t.Fatalf("processOnce must not propagate panic")
			}
		}()
		p.processOnce(context.Background())
	}()
	// Panic counts as a failed attempt: back to pending (attempts=1), still retryable.
	if status, attempts := rowStatus(t, sqlDB, rowID); status != "pending" || attempts != 1 {
		t.Fatalf("want pending/1 after panic, got %s/%d", status, attempts)
	}
}

func TestProcessorUnknownEventFailsFast(t *testing.T) {
	sqlDB, q, cleanup := openTestDB(t)
	defer cleanup()
	ctx := context.Background()
	agentID, _ := uuid.NewV7()
	_, _ = sqlDB.Exec(`INSERT INTO users (id, email, password_hash, role, name) VALUES ($1,'a@example.com','x','agent','A')`, agentID)
	leadID, _ := uuid.NewV7()
	_, _ = sqlDB.Exec(`INSERT INTO leads (id, name, email, status, source) VALUES ($1,'L','l@example.com','new','contact_us')`, leadID)
	rowID, _ := uuid.NewV7()
	_, _ = sqlDB.Exec(`INSERT INTO notification_outbox (id, recipient_user_id, event_type, payload, status) VALUES ($1,$2,'bogus',$3,'pending')`, rowID, agentID, `{"lead_id":"`+leadID.String()+`"}`)

	fake := NewFake()
	p := NewProcessor(q, fake, "http://x", slog.Default())
	// Attempts=0 + unknown template: first pass requeues or fails?
	// Render error is a failure like any other: attempts(1) < 3 → pending.
	p.processOnce(ctx)
	if status, _ := rowStatus(t, sqlDB, rowID); status != "pending" {
		t.Fatalf("first unknown-event pass should requeue, got %s", status)
	}
	p.processOnce(ctx)
	p.processOnce(ctx)
	if status, _ := rowStatus(t, sqlDB, rowID); status != "failed" {
		t.Fatalf("unknown event should end failed, got %s", status)
	}
}

func TestProcessorStartStop(t *testing.T) {
	_, q, cleanup := openTestDB(t)
	defer cleanup()
	fake := NewFake()
	p := NewProcessor(q, fake, "http://x", slog.Default())
	p.SetTestTimings(50*time.Millisecond, 10, 3)
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.Start(context.Background())
		// Let a few ticks run against the empty outbox, then stop.
		time.Sleep(220 * time.Millisecond)
		p.Stop()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("Start/Stop hung — goroutine leak or shutdown hang")
	}
}

// TestEndToEndInquiryToEmail proves the full Stage-04 → Stage-07 loop with
// real components: a public inquiry submission through the lead handler
// creates the outbox row, then the processor delivers it as email.
func TestEndToEndInquiryToEmail(t *testing.T) {
	sqlDB, q, cleanup := openTestDB(t)
	defer cleanup()
	ctx := context.Background()

	// Agent + published property via SQL (identity plumbing, not under test).
	agentID, _ := uuid.NewV7()
	if _, err := sqlDB.Exec(`INSERT INTO users (id, email, password_hash, role, name) VALUES ($1,'e2eagent@example.com','x','agent','E2E')`, agentID); err != nil {
		t.Fatalf("agent: %v", err)
	}
	propID, _ := uuid.NewV7()
	if _, err := sqlDB.Exec(`INSERT INTO properties (id, agent_id, title, listing_type, status, property_type, price_amount, price_currency, address_line, city, country) VALUES ($1,$2,'E2E Villa','sale','published','villa',2000000,'USD','9 Ave','Monaco','Monaco')`, propID, agentID); err != nil {
		t.Fatalf("property: %v", err)
	}

	// Public inquiry through the REAL lead handler (Stage-03 logic untouched).
	e := echo.New()
	lh := lead.NewHandler(q, &config.Config{Environment: "development"})
	api := e.Group("/api/v1")
	api.POST("/inquiries", lh.CreateInquiry)
	body := `{"property_id":"` + propID.String() + `","name":"E2E Bea","email":"e2ebea@example.com","message":"Viewing please"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/inquiries", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("inquiry submit: %d %s", rec.Code, rec.Body.String())
	}

	// Exactly one pending outbox row must now exist.
	var pending int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM notification_outbox WHERE status='pending'`).Scan(&pending); err != nil || pending != 1 {
		t.Fatalf("want 1 pending row, got %d (%v)", pending, err)
	}

	// Processor delivers it.
	fake := NewFake()
	p := NewProcessor(q, fake, "http://localhost:4321", slog.Default())
	p.processOnce(ctx)

	var status string
	if err := sqlDB.QueryRow(`SELECT status FROM notification_outbox`).Scan(&status); err != nil || status != "sent" {
		t.Fatalf("want sent, got %q (%v)", status, err)
	}
	if len(fake.Sent) != 1 {
		t.Fatalf("want 1 email, got %d", len(fake.Sent))
	}
	mail := fake.Sent[0]
	if mail.To[0] != "e2eagent@example.com" {
		t.Fatalf("recipient: %v", mail.To)
	}
	for _, want := range []string{"E2E Villa", "E2E Bea", "Viewing please", "e2ebea@example.com"} {
		if !strings.Contains(mail.Subject, want) && !strings.Contains(mail.Body, want) {
			t.Fatalf("email missing %q:\n%s\n%s", want, mail.Subject, mail.Body)
		}
	}
}
