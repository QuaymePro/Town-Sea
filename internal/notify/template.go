package notify

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/townandsea/townandsea/internal/db"
)

// Render builds subject + plain-text body for an outbox event using live
// rows (lead, property, inquiry) plus the stored payload. Unknown event
// types are an error — the caller marks the row failed (retrying a
// template-less event is pointless).
func Render(appBaseURL string, eventType string, lead db.Lead, property *db.Property, inquiry *db.Inquiry) (subject, body string, err error) {
	base := strings.TrimSuffix(appBaseURL, "/")
	switch eventType {
	case "new_inquiry":
		if property == nil || inquiry == nil {
			return "", "", fmt.Errorf("new_inquiry requires property and inquiry")
		}
		subject = fmt.Sprintf("New inquiry for %s", property.Title)
		var b strings.Builder
		fmt.Fprintf(&b, "You have a new inquiry for your listing %q.\n\n", property.Title)
		fmt.Fprintf(&b, "From: %s <%s>", lead.Name, lead.Email)
		if lead.Phone.Valid && strings.TrimSpace(lead.Phone.String) != "" {
			fmt.Fprintf(&b, " (%s)", strings.TrimSpace(lead.Phone.String))
		}
		b.WriteString("\n")
		fmt.Fprintf(&b, "Property: %s, %s, %s\n", property.AddressLine, property.City, property.Country)
		fmt.Fprintf(&b, "Message:\n%s\n\n", truncate(inquiry.Message, 500))
		fmt.Fprintf(&b, "View this lead in your dashboard: %s/dashboard/leads/detail?id=%s\n", base, lead.ID.String())
		fmt.Fprintf(&b, "View the property: %s/properties/detail?id=%s\n", base, property.ID.String())
		return subject, b.String(), nil
	case "new_lead":
		subject = fmt.Sprintf("New lead: %s", lead.Name)
		var b strings.Builder
		fmt.Fprintf(&b, "A new lead was assigned to you.\n\n")
		fmt.Fprintf(&b, "Name: %s\nEmail: %s\n", lead.Name, lead.Email)
		if lead.Phone.Valid && strings.TrimSpace(lead.Phone.String) != "" {
			fmt.Fprintf(&b, "Phone: %s\n", strings.TrimSpace(lead.Phone.String))
		}
		fmt.Fprintf(&b, "\nView this lead in your dashboard: %s/dashboard/leads/detail?id=%s\n", base, lead.ID.String())
		return subject, b.String(), nil
	default:
		return "", "", fmt.Errorf("unknown event type %q", eventType)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// PayloadIDs extracts the ID fields Stage-04's writer stored. Missing keys
// yield empty strings (callers treat empty property/inquiry as absent).
func PayloadIDs(payload []byte) map[string]string {
	out := map[string]string{}
	_ = json.Unmarshal(payload, &out)
	return out
}
