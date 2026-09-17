package admin

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
)

// Stage-12C: featured-property curation. Admin toggles a boolean on the
// property row; the public GET /properties/featured endpoint reads it.
// Toggling does NOT bump updated_at (query-level decision) so "recently
// updated" surfaces and saved-search baselines stay untouched.

// FeatureProperty POST /api/v1/admin/properties/:id/feature — admin-only.
func (h *Handler) FeatureProperty(c echo.Context) error {
	return h.setFeatured(c, true)
}

// UnfeatureProperty DELETE /api/v1/admin/properties/:id/feature — admin-only.
func (h *Handler) UnfeatureProperty(c echo.Context) error {
	return h.setFeatured(c, false)
}

func (h *Handler) setFeatured(c echo.Context, featured bool) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid property id", err)
	}

	var row db.Property
	if featured {
		row, err = h.q.SetPropertyFeatured(c.Request().Context(), id)
	} else {
		row, err = h.q.UnsetPropertyFeatured(c.Request().Context(), id)
	}
	if err != nil {
		if err == sql.ErrNoRows {
			return observe.RespondError(c, http.StatusNotFound, "property not found", nil)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "failed to update featured flag", err)
	}

	slog.Debug("admin: set featured flag", "property_id", id.String(), "featured", featured)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"id": row.ID.String(), "featured": row.Featured,
	})
}
