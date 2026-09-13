package lead

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
)

// Handler serves lead/inquiry submission and management. Visibility uses the
// Stage-02 pattern: fetch the row, compare against the session, then act.
type Handler struct {
	q   *db.Queries
	cfg *config.Config
}

func NewHandler(q *db.Queries, cfg *config.Config) *Handler {
	return &Handler{q: q, cfg: cfg}
}

// findOrCreateLead implements the dedup-by-email + assignment logic.
//   - Existing lead: fill name/phone only when the stored value is empty and a
//     new one is provided (never overwrite real contact info with a possibly
//     thinner resubmission). Assign agent only when the lead is currently
//     unassigned and assignAgent is non-nil — an existing different assignment
//     is never overwritten.
//   - New lead: create with status 'new'; assignAgent sets agent_id (property
//     inquiry) or stays null (general contact).
//   - Race safety: the DB unique index on lower(email) guarantees at most one
//     row; on unique-violation we re-lookup once and attach to the winner.
func (h *Handler) findOrCreateLead(ctx context.Context, name, email, phone, source string, assignAgent *uuid.UUID) (db.Lead, error) {
	existing, err := h.q.FindLeadByEmail(ctx, email)
	if err == nil {
		updated := applyFillIn(existing, name, phone, assignAgent)
		if updated {
			name, phoneV, agent := mergeValues(existing, name, phone, assignAgent)
			return h.q.UpdateLead(ctx, db.UpdateLeadParams{
				ID: existing.ID, Name: name, Phone: phoneV,
				Status: existing.Status, AgentID: agent,
			})
		}
		return existing, nil
	}
	if err != sql.ErrNoRows {
		return db.Lead{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return db.Lead{}, err
	}
	var agent uuid.NullUUID
	if assignAgent != nil {
		agent = uuid.NullUUID{UUID: *assignAgent, Valid: true}
	}
	var phoneV sql.NullString
	if strings.TrimSpace(phone) != "" {
		phoneV = sql.NullString{String: strings.TrimSpace(phone), Valid: true}
	}
	created, err := h.q.CreateLead(ctx, db.CreateLeadParams{
		ID: id, Name: strings.TrimSpace(name), Email: strings.TrimSpace(email),
		Phone: phoneV, Status: "new", AgentID: agent, Source: source,
	})
	if err == nil {
		return created, nil
	}
	if !isUniqueViolation(err) {
		return db.Lead{}, err
	}
	// Lost the race: another request created the lead concurrently.
	winner, err := h.q.FindLeadByEmail(ctx, email)
	if err != nil {
		return db.Lead{}, err
	}
	if applyFillIn(winner, name, phone, assignAgent) {
		name, phoneV, agent := mergeValues(winner, name, phone, assignAgent)
		return h.q.UpdateLead(ctx, db.UpdateLeadParams{
			ID: winner.ID, Name: name, Phone: phoneV,
			Status: winner.Status, AgentID: agent,
		})
	}
	return winner, nil
}

// applyFillIn reports whether a fill-in/assignment update is needed.
func applyFillIn(l db.Lead, name, phone string, assignAgent *uuid.UUID) bool {
	if strings.TrimSpace(l.Name) == "" && strings.TrimSpace(name) != "" {
		return true
	}
	if !l.Phone.Valid && strings.TrimSpace(phone) != "" {
		return true
	}
	if !l.AgentID.Valid && assignAgent != nil {
		return true
	}
	return false
}

func mergeValues(l db.Lead, name, phone string, assignAgent *uuid.UUID) (string, sql.NullString, uuid.NullUUID) {
	n := l.Name
	if strings.TrimSpace(n) == "" {
		n = strings.TrimSpace(name)
	}
	p := l.Phone
	if !p.Valid && strings.TrimSpace(phone) != "" {
		p = sql.NullString{String: strings.TrimSpace(phone), Valid: true}
	}
	a := l.AgentID
	if !a.Valid && assignAgent != nil {
		a = uuid.NullUUID{UUID: *assignAgent, Valid: true}
	}
	return n, p, a
}

// CreateInquiry POST /api/v1/inquiries — public write-only.
// Property must exist and be published (otherwise 404 — non-public listings
// are not acknowledged beyond "not found").
func (h *Handler) CreateInquiry(c echo.Context) error {
	var req inquiryRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.Message = strings.TrimSpace(req.Message)
	if req.Name == "" {
		return observe.RespondError(c, http.StatusBadRequest, "name is required", nil)
	}
	if !isValidEmail(req.Email) {
		return observe.RespondError(c, http.StatusBadRequest, "valid email is required", nil)
	}
	if req.Message == "" {
		return observe.RespondError(c, http.StatusBadRequest, "message is required", nil)
	}
	propID, err := uuid.Parse(strings.TrimSpace(req.PropertyID))
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "valid property_id is required", err)
	}
	prop, err := h.q.GetPropertyByID(c.Request().Context(), propID)
	if err != nil {
		if err == sql.ErrNoRows {
			return observe.RespondError(c, http.StatusNotFound, "property not found", nil)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	if prop.Status != "published" {
		return observe.RespondError(c, http.StatusNotFound, "property not found", nil)
	}

	ctx := c.Request().Context()
	lead, err := h.findOrCreateLead(ctx, req.Name, req.Email, req.Phone, "property_inquiry", &prop.AgentID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to record inquiry", err)
	}
	inqID, err := uuid.NewV7()
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	inq, err := h.q.CreateInquiry(ctx, db.CreateInquiryParams{
		ID: inqID, LeadID: lead.ID,
		PropertyID: uuid.NullUUID{UUID: prop.ID, Valid: true},
		Message:    req.Message,
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to record inquiry", err)
	}
	// Stage-04 outbox hook: notify the listing agent. Recipient is always the
	// property's agent (who must act on the inquiry), regardless of the lead's
	// current assignment. A write failure is logged, never request-failing: the
	// inquiry already exists and a 500 here would invite duplicate resubmits.
	h.notifyNewInquiry(ctx, prop.AgentID, lead, inq, prop.ID)
	return c.JSON(http.StatusCreated, map[string]string{
		"lead_id": lead.ID.String(), "inquiry_id": inq.ID.String(),
	})
}

// notifyNewInquiry writes a pending outbox row for the listing agent.
// General contact-us writes NO row (no agent to notify; admin polling would
// be out-of-scope processing). Nothing ever reads this table yet.
func (h *Handler) notifyNewInquiry(ctx context.Context, recipient uuid.UUID, lead db.Lead, inq db.Inquiry, propertyID uuid.UUID) {
	payload, err := json.Marshal(map[string]string{
		"lead_id":     lead.ID.String(),
		"inquiry_id":  inq.ID.String(),
		"property_id": propertyID.String(),
		"lead_name":   lead.Name,
		"lead_email":  lead.Email,
	})
	if err != nil {
		slog.Error("outbox: marshal payload failed", "error", err.Error())
		return
	}
	id, err := uuid.NewV7()
	if err != nil {
		slog.Error("outbox: id generation failed", "error", err.Error())
		return
	}
	if _, err := h.q.CreateOutboxEntry(ctx, db.CreateOutboxEntryParams{
		ID:              id,
		RecipientUserID: recipient,
		EventType:       "new_inquiry",
		Payload:         payload,
	}); err != nil {
		slog.Error("outbox: insert failed", "error", err.Error())
	}
}

// CreateContact POST /api/v1/contact — public write-only general contact.
// Creates/attaches a Lead (agent_id never touched) plus an Inquiry with NULL
// property_id so the submitted message is preserved and surfaced to agents.
// (A Lead-only path would silently discard the message; activity/notes tables
// that could otherwise hold it are explicitly deferred.)
func (h *Handler) CreateContact(c echo.Context) error {
	var req contactRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.Message = strings.TrimSpace(req.Message)
	if req.Name == "" {
		return observe.RespondError(c, http.StatusBadRequest, "name is required", nil)
	}
	if !isValidEmail(req.Email) {
		return observe.RespondError(c, http.StatusBadRequest, "valid email is required", nil)
	}
	if req.Message == "" {
		return observe.RespondError(c, http.StatusBadRequest, "message is required", nil)
	}
	// Stage-12A: optional agent assignment for agent-profile contact form.
	var assignAgent *uuid.UUID
	if aid := strings.TrimSpace(req.AgentID); aid != "" {
		if parsed, err := uuid.Parse(aid); err == nil {
			assignAgent = &parsed
		}
	}
	lead, err := h.findOrCreateLead(c.Request().Context(), req.Name, req.Email, req.Phone, "contact_us", assignAgent)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to record contact", err)
	}
	inqID, err := uuid.NewV7()
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	inq, err := h.q.CreateInquiry(c.Request().Context(), db.CreateInquiryParams{
		ID: inqID, LeadID: lead.ID,
		PropertyID: uuid.NullUUID{},
		Message:    req.Message,
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to record contact", err)
	}
	return c.JSON(http.StatusCreated, map[string]string{
		"lead_id": lead.ID.String(), "inquiry_id": inq.ID.String(),
	})
}

// propertyTitle resolves a title best-effort for inquiry responses.
// NULL property_id (general contact) yields "".
func (h *Handler) propertyTitle(ctx context.Context, id uuid.NullUUID) string {
	if !id.Valid {
		return ""
	}
	p, err := h.q.GetPropertyByID(ctx, id.UUID)
	if err != nil {
		return ""
	}
	return p.Title
}

// List GET /api/v1/leads — agent sees own-assigned, admin sees all.
// Route-level RequireRole(agent,admin); client → 403, unauth → 401.
func (h *Handler) List(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	limit, offset := paging(c)
	var rows []db.Lead
	var err error
	if isAdmin(u) {
		rows, err = h.q.ListAllLeads(c.Request().Context(), db.ListAllLeadsParams{Limit: limit, Offset: offset})
	} else {
		uid, perr := uuid.Parse(u.ID)
		if perr != nil {
			return observe.RespondError(c, http.StatusInternalServerError, "internal error", perr)
		}
		rows, err = h.q.ListLeadsForAgent(c.Request().Context(), db.ListLeadsForAgentParams{
			AgentID: uuid.NullUUID{UUID: uid, Valid: true}, Limit: limit, Offset: offset,
		})
	}
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	out := make([]leadResponse, 0, len(rows))
	for _, l := range rows {
		out = append(out, toLeadResponse(l))
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"leads": out, "limit": limit, "offset": offset})
}

func paging(c echo.Context) (int32, int32) {
	limit := int32(50)
	if v := strings.TrimSpace(c.QueryParam("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = int32(n)
		}
	}
	offset := int32(0)
	if v := strings.TrimSpace(c.QueryParam("offset")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = int32(n)
		}
	}
	return limit, offset
}

// Get GET /api/v1/leads/:id — lead detail with linked inquiries (chronological).
func (h *Handler) Get(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid lead id", err)
	}
	ctx := c.Request().Context()
	l, err := h.q.GetLeadByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return observe.RespondError(c, http.StatusNotFound, "lead not found", nil)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	if !canSeeLead(u, l) {
		return observe.RespondError(c, http.StatusForbidden, "forbidden", nil)
	}
	inquiries, err := h.q.ListInquiriesForLead(ctx, l.ID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	resp := leadDetailResponse{leadResponse: toLeadResponse(l)}
	resp.Inquiries = make([]inquiryResponse, 0, len(inquiries))
	for _, inq := range inquiries {
		resp.Inquiries = append(resp.Inquiries, toInquiryResponse(inq, h.propertyTitle(ctx, inq.PropertyID)))
	}
	return c.JSON(http.StatusOK, resp)
}

// Patch PATCH /api/v1/leads/:id — {status?, agent_id?}.
// Status: assigned agent or admin. agent_id: admin ONLY (a non-admin sending
// agent_id is rejected even on their own leads). Unassigned leads are only
// visible (hence mutable) by admin, so no separate unassigned branch needed.
func (h *Handler) Patch(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid lead id", err)
	}
	var req patchRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	l, err := h.q.GetLeadByID(c.Request().Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			return observe.RespondError(c, http.StatusNotFound, "lead not found", nil)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	if !canSeeLead(u, l) {
		return observe.RespondError(c, http.StatusForbidden, "forbidden", nil)
	}
	newStatus := l.Status
	if req.Status != nil {
		s := strings.ToLower(strings.TrimSpace(*req.Status))
		if !validStatuses[s] {
			return observe.RespondError(c, http.StatusBadRequest, "status must be one of: new, contacted, qualified, closed", nil)
		}
		newStatus = s
	}
	newAgent := l.AgentID
	if req.AgentID != nil {
		if !isAdmin(u) {
			return observe.RespondError(c, http.StatusForbidden, "only admin can reassign leads", nil)
		}
		raw := strings.TrimSpace(*req.AgentID)
		if raw == "" {
			newAgent = uuid.NullUUID{}
		} else {
			aid, err := uuid.Parse(raw)
			if err != nil {
				return observe.RespondError(c, http.StatusBadRequest, "invalid agent_id", err)
			}
			var target db.User
			target, err = h.q.GetUserByID(c.Request().Context(), aid)
			if err != nil {
				if err == sql.ErrNoRows {
					return observe.RespondError(c, http.StatusBadRequest, "agent user not found", nil)
				}
				return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
			}
			if strings.ToLower(target.Role) != "agent" && strings.ToLower(target.Role) != "admin" {
				return observe.RespondError(c, http.StatusBadRequest, "lead can only be assigned to an agent or admin user", nil)
			}
			newAgent = uuid.NullUUID{UUID: aid, Valid: true}
		}
	}
	updated, err := h.q.UpdateLead(c.Request().Context(), db.UpdateLeadParams{
		ID: l.ID, Name: l.Name, Phone: l.Phone, Status: newStatus, AgentID: newAgent,
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to update lead", err)
	}
	return c.JSON(http.StatusOK, toLeadResponse(updated))
}

// GetInquiry GET /api/v1/inquiries/:id — single inquiry with parent-lead
// visibility (for future notification-link flows; inquiries otherwise surface
// through their parent lead).
func (h *Handler) GetInquiry(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid inquiry id", err)
	}
	ctx := c.Request().Context()
	inq, err := h.q.GetInquiryByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return observe.RespondError(c, http.StatusNotFound, "inquiry not found", nil)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	l, err := h.q.GetLeadByID(ctx, inq.LeadID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	if !canSeeLead(u, l) {
		return observe.RespondError(c, http.StatusForbidden, "forbidden", nil)
	}
	return c.JSON(http.StatusOK, toInquiryResponse(inq, h.propertyTitle(ctx, inq.PropertyID)))
}
