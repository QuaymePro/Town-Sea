package property

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
)

// Featured GET /api/v1/properties/featured — public, no auth.
//
// Returns up to ?limit= (default 6, cap 50) featured + published properties,
// newest first. FALLBACK: when fewer properties are featured than the limit,
// the grid is padded with the most recent published properties (excluding the
// already-included featured ones), so the landing page always shows live
// inventory when any published listing exists. The response marks each row's
// featured flag so the frontend could style real-featured rows distinctly
// (it currently renders the grid uniformly).
//
// Response shape: {"properties": [...], "limit": n} — same property objects
// as /properties (including display_price via ?currency=).
func (h *Handler) Featured(c echo.Context) error {
	limit := int32(6)
	if v := strings.TrimSpace(c.QueryParam("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 50 {
			limit = int32(n)
		}
	}
	ctx := c.Request().Context()

	rows, err := h.q.ListFeaturedProperties(ctx, limit)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	out := make([]propertyResponse, 0, limit)
	seen := make(map[uuid.UUID]bool, len(rows))
	for _, p := range rows {
		seen[p.ID] = true
		out = append(out, h.toResp(c, p))
	}

	// Fallback padding: fill the grid with recent published listings when the
	// featured set is smaller than the limit. Empty DB -> empty grid (frontend
	// hides the section).
	if int32(len(out)) < limit {
		recent, err := h.q.ListPublishedProperties(ctx, db.ListPublishedPropertiesParams{
			Limit: limit, Offset: 0,
		})
		if err != nil {
			return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
		}
		for _, p := range recent {
			if int32(len(out)) >= limit {
				break
			}
			if seen[p.ID] {
				continue
			}
			seen[p.ID] = true
			out = append(out, h.toResp(c, p))
		}
	}

	out = h.attachCovers(ctx, out)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"properties": out, "limit": limit,
	})
}
