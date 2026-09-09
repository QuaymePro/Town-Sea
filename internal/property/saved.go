package property

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
)

// savedFilterKeys are the only filter keys a saved search may carry. They
// are exactly the Stage-05 query-param names (NOT the prompt shorthand).
// Unknown keys are ignored on run — never an error — so old saves survive
// future param additions/removals.
var savedFilterKeys = []string{
	"q", "city", "listing_type", "property_type",
	"price_min", "price_max", "bedrooms_min", "bathrooms_min",
	"lat", "lng", "radius_km", "sort", "currency", "limit",
}

// MaxSavedMatches caps the matches list (dashboard badge + digest input).
// Counts beyond the fetch window are reported as-is up to this cap.
const MaxSavedMatches = 50

type savedSearchResponse struct {
	ID              string            `json:"id"`
	UserID          string            `json:"user_id"`
	Name            string            `json:"name"`
	Filters         map[string]string `json:"filters"`
	FilterSummary   string            `json:"filter_summary"`
	IsActive        bool              `json:"is_active"`
	LastAlertSentAt *string           `json:"last_alert_sent_at"`
	CreatedAt       string            `json:"created_at"`
	UpdatedAt       string            `json:"updated_at"`
	NewMatches      int               `json:"new_matches"`
}

func toSavedSearchResponse(s db.SavedSearch, newMatches int) savedSearchResponse {
	filters := map[string]string{}
	_ = json.Unmarshal(s.Filters, &filters)
	var last *string
	if s.LastAlertSentAt.Valid {
		v := s.LastAlertSentAt.Time.Format("2006-01-02T15:04:05Z07:00")
		last = &v
	}
	return savedSearchResponse{
		ID: s.ID.String(), UserID: s.UserID.String(), Name: s.Name,
		Filters: filters, FilterSummary: summarizeFilters(filters),
		IsActive: s.IsActive, LastAlertSentAt: last,
		CreatedAt:  s.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  s.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		NewMatches: newMatches,
	}
}

// filtersToValues converts stored filters to query values, keeping only
// known keys. Unknown keys are dropped (forward-compatibility).
func filtersToValues(filters map[string]string) url.Values {
	v := url.Values{}
	for _, k := range savedFilterKeys {
		if s := strings.TrimSpace(filters[k]); s != "" {
			v.Set(k, s)
		}
	}
	return v
}

// summarizeFilters renders a human filter summary ("2+ beds, Apartment,
// Monaco"). Used in dashboard cards and digest emails.
func summarizeFilters(filters map[string]string) string {
	parts := []string{}
	if b := strings.TrimSpace(filters["bedrooms_min"]); b != "" {
		parts = append(parts, b+"+ beds")
	}
	if t := strings.TrimSpace(filters["property_type"]); t != "" {
		parts = append(parts, t)
	}
	if l := strings.TrimSpace(filters["listing_type"]); l != "" {
		parts = append(parts, "for "+l)
	}
	if c := strings.TrimSpace(filters["city"]); c != "" {
		parts = append(parts, c)
	}
	lo, hi := strings.TrimSpace(filters["price_min"]), strings.TrimSpace(filters["price_max"])
	switch {
	case lo != "" && hi != "":
		parts = append(parts, lo+"-"+hi)
	case lo != "":
		parts = append(parts, "from "+lo)
	case hi != "":
		parts = append(parts, "under "+hi)
	}
	if q := strings.TrimSpace(filters["q"]); q != "" {
		parts = append(parts, `"`+q+`"`)
	}
	if strings.TrimSpace(filters["lat"]) != "" {
		parts = append(parts, "nearby")
	}
	if len(parts) == 0 {
		return "all properties"
	}
	return strings.Join(parts, ", ")
}

// validateSavedFilters runs stored filters through the SAME validation as
// the public search endpoint. Returns the values (for execution) or a 400
// message. Parse errors here mean the save is stale/invalid — reject loudly.
func validateSavedFilters(filters map[string]string) (url.Values, string) {
	values := filtersToValues(filters)
	if _, msg := parseSearchParams(values); msg != "" {
		return nil, msg
	}
	return values, ""
}

// ownedSavedSearch fetches a saved search visible to u. Missing rows and
// rows owned by someone else both yield 404: saved searches are opaque
// UUIDs with no public surface, so 404-for-both leaks nothing.
func (h *Handler) ownedSavedSearch(c echo.Context, u *auth.AuthUser) (db.SavedSearch, bool) {
	var zero db.SavedSearch
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = observe.RespondError(c, http.StatusBadRequest, "invalid saved search id", err)
		return zero, false
	}
	s, err := h.q.GetSavedSearchByID(c.Request().Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			_ = observe.RespondError(c, http.StatusNotFound, "saved search not found", nil)
		} else {
			_ = observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
		}
		return zero, false
	}
	uid, err := uuid.Parse(u.ID)
	if err != nil || s.UserID != uid {
		_ = observe.RespondError(c, http.StatusNotFound, "saved search not found", nil)
		return zero, false
	}
	return s, true
}

type createSavedRequest struct {
	Name string `json:"name"`
	// any-valued: query params are strings, but a client sending
	// {"price_min": 100} shouldn't 400 on body shape — scalars are
	// coerced (see stringifySavedFilters).
	Filters map[string]any `json:"filters"`
}

// stringifySavedFilters coerces scalar JSON filter values to strings.
// Objects, arrays, and nulls are rejected loudly (never stored silently).
func stringifySavedFilters(in map[string]any) (map[string]string, string) {
	out := make(map[string]string, len(in))
	for k, v := range in {
		switch t := v.(type) {
		case string:
			out[k] = strings.TrimSpace(t)
		case float64:
			out[k] = strconv.FormatFloat(t, 'f', -1, 64)
		case bool:
			out[k] = strconv.FormatBool(t)
		default:
			return nil, fmt.Sprintf("filter %q must be a string or number", k)
		}
	}
	return out, ""
}

// CreateSavedSearch POST /api/v1/saved-searches — any authenticated user.
// last_alert_sent_at starts at NOW so alerts fire only for genuinely future
// listings (no instant spam of old stock on save).
func (h *Handler) CreateSavedSearch(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	var req createSavedRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return observe.RespondError(c, http.StatusBadRequest, "name is required", nil)
	}
	if len(name) > 200 {
		return observe.RespondError(c, http.StatusBadRequest, "name must be at most 200 characters", nil)
	}
	if len(req.Filters) == 0 {
		return observe.RespondError(c, http.StatusBadRequest, "filters are required", nil)
	}
	coerced, msg := stringifySavedFilters(req.Filters)
	if msg != "" {
		return observe.RespondError(c, http.StatusBadRequest, msg, nil)
	}
	values, msg := validateSavedFilters(coerced)
	if msg != "" {
		return observe.RespondError(c, http.StatusBadRequest, msg, nil)
	}
	uid, err := uuid.Parse(u.ID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	// Store the normalized known-keys subset (drops junk, canonical form).
	clean := map[string]string{}
	for _, k := range savedFilterKeys {
		if s := strings.TrimSpace(values.Get(k)); s != "" {
			clean[k] = s
		}
	}
	raw, err := json.Marshal(clean)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	s, err := h.q.CreateSavedSearch(c.Request().Context(), db.CreateSavedSearchParams{
		ID: id, UserID: uid, Name: name, Filters: raw,
		IsActive: true, LastAlertSentAt: sql.NullTime{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to save search", err)
	}
	return c.JSON(http.StatusCreated, toSavedSearchResponse(s, 0))
}

// ListSavedSearches GET /api/v1/saved-searches — own rows with live counts.
func (h *Handler) ListSavedSearches(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	uid, err := uuid.Parse(u.ID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	rows, err := h.q.ListSavedSearchesByUser(c.Request().Context(), uid)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	ctx := c.Request().Context()
	out := make([]savedSearchResponse, 0, len(rows))
	for _, s := range rows {
		n, err := h.countNewMatches(ctx, s)
		if err != nil {
			return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
		}
		out = append(out, toSavedSearchResponse(s, n))
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"saved_searches": out})
}

// GetSavedSearch GET /api/v1/saved-searches/:id — own row with live count.
func (h *Handler) GetSavedSearch(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	s, ok := h.ownedSavedSearch(c, u)
	if !ok {
		return nil
	}
	n, err := h.countNewMatches(c.Request().Context(), s)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	return c.JSON(http.StatusOK, toSavedSearchResponse(s, n))
}

type updateSavedRequest struct {
	Name     *string `json:"name"`
	IsActive *bool   `json:"is_active"`
}

// UpdateSavedSearch PUT /api/v1/saved-searches/:id — rename and/or
// pause/resume. Resume keeps last_alert_sent_at: alerts pick up where they
// left off, and nothing sends immediately (next processor pass handles it).
func (h *Handler) UpdateSavedSearch(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	s, ok := h.ownedSavedSearch(c, u)
	if !ok {
		return nil
	}
	var req updateSavedRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	name := s.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if name == "" {
			return observe.RespondError(c, http.StatusBadRequest, "name is required", nil)
		}
		if len(name) > 200 {
			return observe.RespondError(c, http.StatusBadRequest, "name must be at most 200 characters", nil)
		}
	}
	active := s.IsActive
	if req.IsActive != nil {
		active = *req.IsActive
	}
	updated, err := h.q.UpdateSavedSearch(c.Request().Context(), db.UpdateSavedSearchParams{
		ID: s.ID, Name: name, IsActive: active,
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to update saved search", err)
	}
	n, err := h.countNewMatches(c.Request().Context(), updated)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	return c.JSON(http.StatusOK, toSavedSearchResponse(updated, n))
}

// DeleteSavedSearch DELETE /api/v1/saved-searches/:id — own row.
func (h *Handler) DeleteSavedSearch(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	s, ok := h.ownedSavedSearch(c, u)
	if !ok {
		return nil
	}
	if err := h.q.DeleteSavedSearch(c.Request().Context(), s.ID); err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to delete saved search", err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "saved search deleted"})
}

// RunSavedSearch POST /api/v1/saved-searches/:id/run — execute stored
// filters through the SAME path as public Search. Returns the standard
// search shape so the frontend can navigate to /properties with these
// filters (it re-runs there identically).
func (h *Handler) RunSavedSearch(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	s, ok := h.ownedSavedSearch(c, u)
	if !ok {
		return nil
	}
	out, sortUsed, f, err := h.execSavedSearch(c.Request().Context(), s, 0)
	if err != nil {
		if msg, bad := err.(filterError); bad {
			return observe.RespondError(c, http.StatusBadRequest, string(msg), nil)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"properties": out, "limit": f.limit, "offset": f.offset, "sort": sortUsed,
	})
}

type filterError string

func (e filterError) Error() string { return string(e) }

// execSavedSearch validates stored filters and runs them. Shared by the
// manual /run endpoint, the /matches endpoint, and the alert processor.
// fetchLimit > 0 overrides the stored limit (matches/alerts fetch); 0 keeps
// the stored limit (manual run).
func (h *Handler) execSavedSearch(ctx context.Context, s db.SavedSearch, fetchLimit int32) ([]propertyResponse, string, *searchFilter, error) {
	filters := map[string]string{}
	if err := json.Unmarshal(s.Filters, &filters); err != nil {
		return nil, "", nil, filterError("saved filters are invalid")
	}
	values := filtersToValues(filters)
	f, msg := parseSearchParams(values)
	if msg != "" {
		return nil, "", nil, filterError(msg)
	}
	if fetchLimit > 0 {
		f.limit = fetchLimit
		f.offset = 0
	}
	currency := strings.TrimSpace(filters["currency"])
	out, sortUsed, err := h.execSearch(ctx, f, currency)
	if err != nil {
		return nil, "", nil, err
	}
	return out, sortUsed, f, nil
}

// baselineFor returns the instant new matches are counted from: the last
// successful alert, or the save's own creation when nothing sent yet.
func baselineFor(s db.SavedSearch) time.Time {
	if s.LastAlertSentAt.Valid {
		return s.LastAlertSentAt.Time
	}
	return s.CreatedAt
}

// matchesSince runs saved filters (capped fetch) and keeps properties
// created strictly after the baseline. Shared by the /matches endpoint and
// the alert processor — one definition of "new".
func (h *Handler) matchesSince(ctx context.Context, s db.SavedSearch, fetchLimit int32) ([]propertyResponse, error) {
	out, _, _, err := h.execSavedSearch(ctx, s, fetchLimit)
	if err != nil {
		return nil, err
	}
	baseline := baselineFor(s)
	kept := make([]propertyResponse, 0, len(out))
	for _, p := range out {
		if p.createdAtTime.After(baseline) {
			kept = append(kept, p)
		}
	}
	return kept, nil
}

// countNewMatches counts matches since baseline (capped fetch window;
// documented tradeoff, fine at alert scale).
func (h *Handler) countNewMatches(ctx context.Context, s db.SavedSearch) (int, error) {
	out, err := h.matchesSince(ctx, s, MaxSavedMatches)
	if err != nil {
		return 0, err
	}
	return len(out), nil
}

// SavedSearchMatches GET /api/v1/saved-searches/:id/matches?limit=N —
// matches since baseline for dashboard badges. Default cap 10, max 50.
func (h *Handler) SavedSearchMatches(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	s, ok := h.ownedSavedSearch(c, u)
	if !ok {
		return nil
	}
	limit := int32(10)
	if v := strings.TrimSpace(c.QueryParam("limit")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return observe.RespondError(c, http.StatusBadRequest, "limit must be an integer between 1 and 50", nil)
		}
		if n > MaxSavedMatches {
			n = MaxSavedMatches
		}
		limit = int32(n)
	}
	out, err := h.matchesSince(c.Request().Context(), s, MaxSavedMatches)
	if err != nil {
		if _, bad := err.(filterError); bad {
			return observe.RespondError(c, http.StatusBadRequest, err.Error(), nil)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	if len(out) > int(limit) {
		out = out[:limit]
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"matches": out, "count": len(out)})
}
