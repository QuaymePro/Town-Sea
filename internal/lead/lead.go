package lead

import (
	"database/sql"
	"strings"

	"github.com/google/uuid"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/db"
)

// Valid lead statuses (mirror the CHECK constraint in 000005).
var validStatuses = map[string]bool{
	"new": true, "contacted": true, "qualified": true, "closed": true,
}

func isValidEmail(email string) bool {
	email = strings.TrimSpace(email)
	if email == "" || len(email) > 254 {
		return false
	}
	at := strings.Index(email, "@")
	if at < 1 || at == len(email)-1 {
		return false
	}
	dot := strings.LastIndex(email, ".")
	return dot >= at+2
}

// --- Request types ---

type inquiryRequest struct {
	PropertyID string `json:"property_id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Message    string `json:"message"`
}

type contactRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Message string `json:"message"`
	// Stage-12A: optional agent assignment for agent-profile contact form.
	AgentID string `json:"agent_id"`
}

type patchRequest struct {
	Status  *string `json:"status"`
	AgentID *string `json:"agent_id"`
}

// --- Response types ---

type inquiryResponse struct {
	ID         string  `json:"id"`
	LeadID     string  `json:"lead_id"`
	PropertyID *string `json:"property_id,omitempty"`
	Property   string  `json:"property_title,omitempty"`
	Message    string  `json:"message"`
	CreatedAt  string  `json:"created_at"`
}

type leadResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Phone     *string `json:"phone,omitempty"`
	Status    string  `json:"status"`
	AgentID   *string `json:"agent_id,omitempty"`
	Source    string  `json:"source"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

type leadDetailResponse struct {
	leadResponse
	Inquiries []inquiryResponse `json:"inquiries"`
}

func toLeadResponse(l db.Lead) leadResponse {
	r := leadResponse{
		ID: l.ID.String(), Name: l.Name, Email: l.Email,
		Status: l.Status, Source: l.Source,
		CreatedAt: l.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: l.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if l.Phone.Valid {
		v := l.Phone.String
		r.Phone = &v
	}
	if l.AgentID.Valid {
		v := l.AgentID.UUID.String()
		r.AgentID = &v
	}
	return r
}

func toInquiryResponse(i db.Inquiry, propertyTitle string) inquiryResponse {
	r := inquiryResponse{
		ID: i.ID.String(), LeadID: i.LeadID.String(),
		Property:  propertyTitle,
		Message:   i.Message,
		CreatedAt: i.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if i.PropertyID.Valid {
		v := i.PropertyID.UUID.String()
		r.PropertyID = &v
	}
	return r
}

// canSeeLead reports whether u may read/mutate the lead.
// Admin: anything. Agent: only leads assigned to them (unassigned leads are
// admin-only). Client/others: nothing. Identity always comes from the session.
func canSeeLead(u *auth.AuthUser, l db.Lead) bool {
	if u == nil {
		return false
	}
	if strings.ToLower(u.Role) == "admin" {
		return true
	}
	if strings.ToLower(u.Role) != "agent" {
		return false
	}
	if !l.AgentID.Valid {
		return false
	}
	uid, err := uuid.Parse(u.ID)
	if err != nil {
		return false
	}
	return uid == l.AgentID.UUID
}

func isAdmin(u *auth.AuthUser) bool {
	return u != nil && strings.ToLower(u.Role) == "admin"
}

// isUniqueViolation reports a Postgres unique-violation error (SQLSTATE 23505)
// without importing the driver: lib/pq renders it as `pq: duplicate key ...`.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	if err == sql.ErrNoRows {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") || strings.Contains(msg, "unique") || strings.Contains(msg, "23505")
}
