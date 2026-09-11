package notify

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"github.com/townandsea/townandsea/internal/db"
)

func TestFakeSendAndRecord(t *testing.T) {
	f := NewFake()
	ctx := context.Background()
	if err := f.Send(ctx, []string{"a@example.com"}, "Hi", "body"); err != nil {
		t.Fatalf("send: %v", err)
	}
	if len(f.Sent) != 1 || f.Sent[0].To[0] != "a@example.com" {
		t.Fatalf("not recorded: %+v", f.Sent)
	}
}

func TestFakeScriptedFailure(t *testing.T) {
	f := NewFake()
	ctx := context.Background()
	f.FailNext["b@example.com"] = 2
	for i := 0; i < 2; i++ {
		if err := f.Send(ctx, []string{"b@example.com"}, "s", "b"); err == nil {
			t.Fatalf("attempt %d should fail", i)
		}
	}
	if err := f.Send(ctx, []string{"b@example.com"}, "s", "b"); err != nil {
		t.Fatalf("third attempt should succeed: %v", err)
	}
}

func TestFakePanic(t *testing.T) {
	f := NewFake()
	f.PanicOn["p@example.com"] = true
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected panic")
			}
		}()
		_ = f.Send(context.Background(), []string{"p@example.com"}, "s", "b")
	}()
}

func TestRenderNewInquiry(t *testing.T) {
	lead := db.Lead{ID: uuid.MustParse("00000000-0000-7000-8000-000000000001"), Name: "Bea", Email: "bea@example.com", Phone: sql.NullString{String: "+377", Valid: true}}
	propID := uuid.MustParse("00000000-0000-7000-8000-000000000002")
	prop := &db.Property{ID: propID, Title: "Sea Villa", AddressLine: "1 Ave", City: "Monaco", Country: "Monaco"}
	inq := &db.Inquiry{ID: uuid.MustParse("00000000-0000-7000-8000-000000000003"), Message: "I love it"}
	subj, body, err := Render("http://localhost:4321", "new_inquiry", lead, prop, inq)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{"Sea Villa", "Bea", "bea@example.com", "+377", "I love it", "/dashboard/leads/detail?id=", "/properties/detail?id="} {
		if !strings.Contains(body, want) && !strings.Contains(subj, want) {
			t.Fatalf("missing %q in subject/body:\n%s\n%s", want, subj, body)
		}
	}
	if strings.Contains(body, "/leads/detail?id=") && !strings.Contains(body, "/dashboard/leads/detail?id=") {
		t.Fatalf("lead link must use the dashboard route:\n%s", body)
	}
}

func TestRenderNewLead(t *testing.T) {
	lead := db.Lead{ID: uuid.MustParse("00000000-0000-7000-8000-000000000001"), Name: "C", Email: "c@example.com"}
	subj, body, err := Render("http://x", "new_lead", lead, nil, nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(subj, "C") || !strings.Contains(body, "c@example.com") {
		t.Fatalf("bad render: %q %q", subj, body)
	}
	if !strings.Contains(body, "/dashboard/leads/detail?id=") {
		t.Fatalf("lead link must use the dashboard route:\n%s", body)
	}
}

func TestRenderUnknownEvent(t *testing.T) {
	lead := db.Lead{Name: "x"}
	if _, _, err := Render("http://x", "nope", lead, nil, nil); err == nil {
		t.Fatalf("unknown event must error")
	}
}

func TestRenderNewInquiryNeedsContext(t *testing.T) {
	lead := db.Lead{Name: "x"}
	if _, _, err := Render("http://x", "new_inquiry", lead, nil, nil); err == nil {
		t.Fatalf("new_inquiry without property/inquiry must error")
	}
}

func TestPayloadIDs(t *testing.T) {
	m := PayloadIDs([]byte(`{"lead_id":"a","inquiry_id":"b"}`))
	if m["lead_id"] != "a" || m["inquiry_id"] != "b" {
		t.Fatalf("bad parse: %v", m)
	}
	if len(PayloadIDs([]byte("not json"))) != 0 {
		t.Fatalf("bad json should yield empty map")
	}
}

func TestDisabledSender(t *testing.T) {
	var d Disabled
	if err := d.Send(context.Background(), []string{"a"}, "s", "b"); err != ErrDisabled {
		t.Fatalf("want ErrDisabled, got %v", err)
	}
}
