// Package agent serves the public agent profile endpoints (Stage-12A/12B).
package agent

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
	"github.com/townandsea/townandsea/internal/storage"
)

// Handler serves public agent profile data. No auth required.
type Handler struct {
	q       *db.Queries
	storage storage.Storage
	urls    *storage.URLResolver
}

func NewHandler(q *db.Queries) *Handler {
	return NewHandlerWithStorage(q, nil, nil)
}

// NewHandlerWithStorage injects the storage backend (S3 in production, fake in
// tests) and the config that decides public vs presigned media URLs. cfg may be
// nil (unit-test wiring): the resolver then signs with the default TTLs.
func NewHandlerWithStorage(q *db.Queries, cfg *config.Config, st storage.Storage) *Handler {
	if st == nil {
		st = storage.Disabled{}
	}
	return &Handler{q: q, storage: st, urls: cfg.URLResolver(st)}
}

// avatarURL maps a stored avatar reference (a key, or a legacy public URL) to a
// fetchable URL: the public base when configured, otherwise a presigned URL
// (Stage-15). og selects the long crawler TTL used for ?og=1.
func (h *Handler) avatarURL(ctx context.Context, stored string, og bool) string {
	if og {
		return h.urls.ResolveStoredOG(ctx, stored)
	}
	return h.urls.ResolveStored(ctx, stored)
}

// --- Response types ---

type agentProfileResponse struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Slug         string      `json:"slug"`
	Bio          string      `json:"bio"`
	SocialLinks  interface{} `json:"social_links"`
	AvatarURL    string      `json:"avatar_url,omitempty"`
	CreatedAt    string      `json:"created_at"`
	ListingCount int32       `json:"listing_count"`
}

type agentListingResponse struct {
	ID                string  `json:"id"`
	Title             string  `json:"title"`
	Description       string  `json:"description"`
	ListingType       string  `json:"listing_type"`
	PropertyType      string  `json:"property_type"`
	PriceAmount       string  `json:"price_amount"`
	PriceCurrency     string  `json:"price_currency"`
	Bedrooms          *int32  `json:"bedrooms,omitempty"`
	Bathrooms         *int32  `json:"bathrooms,omitempty"`
	AreaValue         *string `json:"area_value,omitempty"`
	AreaUnit          *string `json:"area_unit,omitempty"`
	AddressLine       string  `json:"address_line"`
	City              string  `json:"city"`
	Region            string  `json:"region"`
	Country           string  `json:"country"`
	CoverThumbnailURL *string `json:"cover_thumbnail_url,omitempty"`
	CreatedAt         string  `json:"created_at"`
}

type agentDirectoryItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug,omitempty"`
	Bio          string `json:"bio,omitempty"`
	AvatarURL    string `json:"avatar_url,omitempty"`
	ListingCount int32  `json:"listing_count"`
}

// GetAgentProfile GET /api/v1/agents/by-slug/:slug — public
// Slug redirects: if slug is old but valid, returns 301 with current URL.
// ?og=1 signs the avatar with the long crawler TTL (Stage-15).
func (h *Handler) GetAgentProfile(c echo.Context) error {
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		return observe.RespondError(c, http.StatusBadRequest, "slug is required", nil)
	}

	// Try direct slug lookup
	agent, err := h.q.GetAgentBySlug(c.Request().Context(), sql.NullString{String: slug, Valid: true})
	if err == nil {
		return h.respondProfile(c, agent)
	}
	if err != sql.ErrNoRows {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to load agent", err)
	}

	// Slug not found directly — check redirects
	redirect, err := h.q.GetSlugRedirect(c.Request().Context(), slug)
	if err == nil {
		// Found redirect — check expiry
		if time.Now().Before(redirect.ExpiresAt) {
			// Not expired: find current user by redirect user_id
			currentAgent, err := h.q.GetAgentByID(c.Request().Context(), redirect.UserID)
			if err == nil && currentAgent.Slug.Valid {
				return c.Redirect(http.StatusMovedPermanently, "/agents/detail?slug="+currentAgent.Slug.String)
			}
		}
		// Expired or user not found: clean up
		_ = h.q.DeleteSlugRedirect(c.Request().Context(), slug)
	}

	return observe.RespondError(c, http.StatusNotFound, "agent not found", nil)
}

func (h *Handler) respondProfile(c echo.Context, agent db.GetAgentBySlugRow) error {
	count, err := h.q.CountPublishedByAgent(c.Request().Context(), agent.ID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to count listings", err)
	}

	var socialLinks interface{}
	if agent.SocialLinks.Valid {
		socialLinks = agent.SocialLinks.RawMessage
	}

	return c.JSON(http.StatusOK, agentProfileResponse{
		ID:           agent.ID.String(),
		Name:         agent.Name,
		Slug:         agent.Slug.String,
		Bio:          nullToEmpty(agent.Bio),
		SocialLinks:  socialLinks,
		AvatarURL:    h.avatarURL(c.Request().Context(), nullToEmpty(agent.AvatarUrl), wantsOG(c)),
		CreatedAt:    agent.CreatedAt.Format("2006-01-02T15:04:05Z"),
		ListingCount: count,
	})
}

// GetAgentListings GET /api/v1/agents/:id/listings — public, paginated
func (h *Handler) GetAgentListings(c echo.Context) error {
	idStr := c.Param("id")
	agentID, err := uuid.Parse(idStr)
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid agent id", err)
	}

	// Verify agent exists and is active
	agent, err := h.q.GetAgentByID(c.Request().Context(), agentID)
	if err != nil {
		if err == sql.ErrNoRows {
			return observe.RespondError(c, http.StatusNotFound, "agent not found", err)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "failed to load agent", err)
	}

	// Parse pagination
	limit := int32(20)
	offset := int32(0)
	if v := c.QueryParam("limit"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n > 0 && n <= 100 {
			limit = int32(n)
		}
	}
	if v := c.QueryParam("offset"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n >= 0 {
			offset = int32(n)
		}
	}

	count, err := h.q.CountPublishedByAgent(c.Request().Context(), agent.ID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to count listings", err)
	}

	properties, err := h.q.ListPublishedByAgent(c.Request().Context(), db.ListPublishedByAgentParams{
		AgentID: agentID,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to list properties", err)
	}

	// Get cover thumbnails
	ids := make([]uuid.UUID, len(properties))
	for i, p := range properties {
		ids[i] = p.ID
	}
	covers := make(map[uuid.UUID]string)
	if len(ids) > 0 {
		coverRows, err := h.q.ListCoversForProperties(c.Request().Context(), ids)
		if err == nil {
			for _, cr := range coverRows {
				if cr.ThumbnailKey != "" {
					covers[cr.PropertyID] = cr.ThumbnailKey
				}
			}
		}
	}

	_ = agent // used above for count

	resp := make([]agentListingResponse, len(properties))
	for i, p := range properties {
		var coverURL *string
		if key, ok := covers[p.ID]; ok {
			u := h.urls.Resolve(c.Request().Context(), key)
			coverURL = &u
		}
		resp[i] = agentListingResponse{
			ID:                p.ID.String(),
			Title:             p.Title,
			Description:       p.Description,
			ListingType:       p.ListingType,
			PropertyType:      p.PropertyType,
			PriceAmount:       p.PriceAmount,
			PriceCurrency:     p.PriceCurrency,
			Bedrooms:          nullInt32Ptr(p.Bedrooms),
			Bathrooms:         nullInt32Ptr(p.Bathrooms),
			AreaValue:         nullToStrPtr(p.AreaValue),
			AreaUnit:          nullToStrPtr(p.AreaUnit),
			AddressLine:       p.AddressLine,
			City:              p.City,
			Region:            p.Region,
			Country:           p.Country,
			CoverThumbnailURL: coverURL,
			CreatedAt:         p.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"properties": resp,
		"total":      count,
		"limit":      limit,
		"offset":     offset,
	})
}

// ListAgentsDirectory GET /api/v1/agents — public, paginated, optional search
func (h *Handler) ListAgentsDirectory(c echo.Context) error {
	// Parse pagination
	limit := int32(24)
	offset := int32(0)
	if v := c.QueryParam("limit"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n > 0 && n <= 100 {
			limit = int32(n)
		}
	}
	if v := c.QueryParam("offset"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n >= 0 {
			offset = int32(n)
		}
	}

	query := strings.TrimSpace(c.QueryParam("q"))

	agents, err := h.q.ListAgentsDirectory(c.Request().Context(), db.ListAgentsDirectoryParams{
		Column1: query,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to list agents", err)
	}

	total, err := h.q.CountAgentsDirectory(c.Request().Context(), query)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to count agents", err)
	}

	resp := make([]agentDirectoryItem, len(agents))
	ctx := c.Request().Context()
	for i, a := range agents {
		resp[i] = agentDirectoryItem{
			ID:           a.ID.String(),
			Name:         a.Name,
			Slug:         nullToEmpty(a.Slug),
			Bio:          nullToEmpty(a.Bio),
			AvatarURL:    h.avatarURL(ctx, nullToEmpty(a.AvatarUrl), false),
			ListingCount: a.ListingCount,
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"agents": resp,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// wantsOG reports whether the caller asked for crawler/OpenGraph-length signed
// media URLs (?og=1). Only the two SSR-fetched endpoints honor it (Stage-15):
// GET /api/v1/properties/:id and GET /api/v1/agents/by-slug/:slug. Everywhere
// else the standard (short) TTL applies.
func wantsOG(c echo.Context) bool {
	return c.QueryParam("og") == "1"
}

func nullToEmpty(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func nullInt32Ptr(n sql.NullInt32) *int32 {
	if n.Valid {
		return &n.Int32
	}
	return nil
}

func nullToStrPtr(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}
