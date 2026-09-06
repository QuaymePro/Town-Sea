package property

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/storage"
)

// Handler serves property CRUD. Read authorization uses one query + Go check
// (check-then-act): fetch the row, compare agent_id, then act. This keeps
// ownership logic in one visible place and gives distinct 401/403 semantics
// for unauthenticated vs wrong-owner callers (a WHERE-agent_id query variant
// would conflate "not found" with "forbidden" and complicate the admin path).
type Handler struct {
	q       *db.Queries
	cfg     *config.Config
	storage storage.Storage
}

func NewHandler(q *db.Queries, cfg *config.Config) *Handler {
	return &Handler{q: q, cfg: cfg, storage: storage.Disabled{}}
}

// NewHandlerWithStorage injects the storage backend (S3 in production, fake
// in tests). Plain NewHandler defaults to Disabled → uploads 501.
func NewHandlerWithStorage(q *db.Queries, cfg *config.Config, st storage.Storage) *Handler {
	if st == nil {
		st = storage.Disabled{}
	}
	return &Handler{q: q, cfg: cfg, storage: st}
}

// convertPrice computes display price at read time via exchange_rates.
// Returns (amount, true) on success; (0, false) when no rate exists so the
// caller falls back to the canonical price (never an error).
func (h *Handler) convertPrice(ctx context.Context, base, target, amountStr string) (float64, bool) {
	if target == "" || target == base {
		return 0, false
	}
	row, err := h.q.GetExchangeRate(ctx, db.GetExchangeRateParams{
		BaseCurrency:   base,
		TargetCurrency: target,
	})
	if err != nil {
		return 0, false
	}
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		return 0, false
	}
	rate, err := strconv.ParseFloat(row.Rate, 64)
	if err != nil || rate <= 0 {
		return 0, false
	}
	return round2(amount * rate), true
}

func (h *Handler) toResp(c echo.Context, p db.Property) propertyResponse {
	requested := strings.ToUpper(strings.TrimSpace(c.QueryParam("currency")))
	return toResponse(p, requested, func(base, target, amount string) (float64, bool) {
		return h.convertPrice(c.Request().Context(), base, target, amount)
	})
}

// isOwnerOrAdmin reports whether the current user may act on a property
// owned by agentID. Admins may act on any property.
func isOwnerOrAdmin(u *auth.AuthUser, agentID uuid.UUID) bool {
	if u == nil {
		return false
	}
	if strings.ToLower(u.Role) == "admin" {
		return true
	}
	uid, err := uuid.Parse(u.ID)
	if err != nil {
		return false
	}
	return uid == agentID
}

// Create POST /api/v1/properties — agent/admin only (route-level RequireRole).
// agent_id is always derived from the session; any body field is ignored
// (there is no agent_id field in createRequest at all).
func (h *Handler) Create(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authentication required"})
	}
	var req createRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	status, msg := validateCreate(&req)
	if msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": msg})
	}
	uid, err := uuid.Parse(u.ID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
	id, err := uuid.NewV7()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
	features := req.Features
	if len(features) == 0 {
		features = []byte("{}")
	}
	p, err := h.q.CreateProperty(c.Request().Context(), db.CreatePropertyParams{
		ID: id, AgentID: uid,
		Title: req.Title, Description: req.Description,
		ListingType: req.ListingType, Status: status, PropertyType: req.PropertyType,
		PriceAmount:   strconv.FormatFloat(req.PriceAmount, 'f', 2, 64),
		PriceCurrency: req.PriceCurrency,
		Bedrooms:      nullInt32(req.Bedrooms),
		Bathrooms:     nullInt32(req.Bathrooms),
		AreaValue:     nullStringFromFloat(req.AreaValue),
		AreaUnit:      nullStringFromStr(req.AreaUnit),
		AddressLine:   req.AddressLine, City: req.City, Region: req.Region,
		Country: req.Country, PostalCode: req.PostalCode,
		Latitude: nullFloat64(req.Latitude), Longitude: nullFloat64(req.Longitude),
		Features: features,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create property"})
	}
	return c.JSON(http.StatusCreated, h.toResp(c, p))
}

// Get GET /api/v1/properties/:id — public if published; else owner or admin.
// Unauthenticated -> 401 (not 404: existence of a draft is not leaked beyond
// "authentication required"); authenticated non-owner non-admin -> 403.
func (h *Handler) Get(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid property id"})
	}
	p, err := h.q.GetPropertyByID(c.Request().Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "property not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
	if p.Status != "published" {
		u := auth.CurrentUser(c)
		if u == nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authentication required"})
		}
		if !isOwnerOrAdmin(u, p.AgentID) {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
	}
	resp := h.toResp(c, p)
	resp = h.attachCovers(c.Request().Context(), []propertyResponse{resp})[0]
	return c.JSON(http.StatusOK, resp)
}

// List GET /api/v1/properties — published only, no auth required.
// Bounded default LIMIT 50 (documented; not search/filtering — no other params
// except ?currency= and ?limit=/?offset= for basic paging).
func (h *Handler) List(c echo.Context) error {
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
	rows, err := h.q.ListPublishedProperties(c.Request().Context(), db.ListPublishedPropertiesParams{
		Limit: limit, Offset: offset,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
	out := make([]propertyResponse, 0, len(rows))
	for _, p := range rows {
		out = append(out, h.toResp(c, p))
	}
	out = h.attachCovers(c.Request().Context(), out)
	return c.JSON(http.StatusOK, map[string]interface{}{"properties": out, "limit": limit, "offset": offset})
}

// Mine GET /api/v1/properties/mine — authenticated agent/admin's own properties
// (any status). Agent-dashboard helper, not search.
func (h *Handler) Mine(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authentication required"})
	}
	uid, err := uuid.Parse(u.ID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
	rows, err := h.q.ListPropertiesByAgent(c.Request().Context(), db.ListPropertiesByAgentParams{
		AgentID: uid, Limit: 100, Offset: 0,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
	out := make([]propertyResponse, 0, len(rows))
	for _, p := range rows {
		out = append(out, h.toResp(c, p))
	}
	out = h.attachCovers(c.Request().Context(), out)
	return c.JSON(http.StatusOK, map[string]interface{}{"properties": out})
}

// Update PUT /api/v1/properties/:id — owner agent or admin (check-then-act).
func (h *Handler) Update(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authentication required"})
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid property id"})
	}
	existing, err := h.q.GetPropertyByID(c.Request().Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "property not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
	if !isOwnerOrAdmin(u, existing.AgentID) {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
	}
	var req createRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	status, msg := validateCreate(&req)
	if msg != "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": msg})
	}
	features := req.Features
	if len(features) == 0 {
		features = []byte("{}")
	}
	updated, err := h.q.UpdateProperty(c.Request().Context(), db.UpdatePropertyParams{
		ID:    id,
		Title: req.Title, Description: req.Description,
		ListingType: req.ListingType, Status: status, PropertyType: req.PropertyType,
		PriceAmount:   strconv.FormatFloat(req.PriceAmount, 'f', 2, 64),
		PriceCurrency: req.PriceCurrency,
		Bedrooms:      nullInt32(req.Bedrooms),
		Bathrooms:     nullInt32(req.Bathrooms),
		AreaValue:     nullStringFromFloat(req.AreaValue),
		AreaUnit:      nullStringFromStr(req.AreaUnit),
		AddressLine:   req.AddressLine, City: req.City, Region: req.Region,
		Country: req.Country, PostalCode: req.PostalCode,
		Latitude: nullFloat64(req.Latitude), Longitude: nullFloat64(req.Longitude),
		Features: features,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update property"})
	}
	return c.JSON(http.StatusOK, h.toResp(c, updated))
}

// Delete DELETE /api/v1/properties/:id — hard delete, owner agent or admin.
// Draft/archived status is the intended soft mechanism; hard delete is the
// distinct, rarer operation (e.g. mistaken/duplicate listing removal).
func (h *Handler) Delete(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authentication required"})
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid property id"})
	}
	existing, err := h.q.GetPropertyByID(c.Request().Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "property not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
	if !isOwnerOrAdmin(u, existing.AgentID) {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
	}
	// Stage-06: explicitly clean up media storage objects BEFORE the DB
	// delete. The FK CASCADE below clears rows but cannot reach cloud
	// storage — without this, objects would silently orphan. Any cleanup
	// failure aborts the whole deletion (no silent leaks).
	if err := h.deletePropertyMedia(c.Request().Context(), id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to clean up property photos"})
	}
	if err := h.q.DeleteProperty(c.Request().Context(), id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete property"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "property deleted"})
}
