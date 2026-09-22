package property

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log/slog"
	"net/http"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"golang.org/x/image/webp"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
	"github.com/townandsea/townandsea/internal/storage"
)

// Media limits (documented, tunable in one place).
const (
	// MaxUploadBytes caps a single upload (15MB — generous for real-estate photography).
	MaxUploadBytes = 15 << 20
	// MaxPhotosPerProperty caps list growth (position 0 is the cover).
	MaxPhotosPerProperty = 20
	// ThumbWidthPx is the single thumbnail width; aspect ratio preserved.
	ThumbWidthPx = 600
)

// mediaResponse is the API shape for one photo. URLs are derived from stored
// keys at read time so a base-URL change never stale-writes the database.
type mediaResponse struct {
	ID           string `json:"id"`
	PropertyID   string `json:"property_id"`
	URL          string `json:"url"`
	ThumbnailURL string `json:"thumbnail_url"`
	Position     int32  `json:"position"`
	CreatedAt    string `json:"created_at"`
}

func toMediaResponse(m db.PropertyMedium, urlFor func(key string) string) mediaResponse {
	return mediaResponse{
		ID: m.ID.String(), PropertyID: m.PropertyID.String(),
		URL: urlFor(m.StorageKey), ThumbnailURL: urlFor(m.ThumbnailKey),
		Position:  m.Position,
		CreatedAt: m.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// decodeImage decodes JPEG/PNG/WebP. The blank imports above register the
// stdlib codecs; webp comes from golang.org/x/image (Go team, maintained).
func decodeImage(data []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		// Retry explicitly as WebP for a clearer error surface.
		var werr error
		img, werr = webp.Decode(bytes.NewReader(data))
		if werr != nil {
			return nil, err
		}
	}
	return img, nil
}

// sniffType validates content by magic bytes (net/http spare: DetectContentType
// reads the same signatures). Never trusts client Content-Type or extension.
func sniffType(data []byte) (contentType, ext string, ok bool) {
	ct := http.DetectContentType(first512(data))
	switch ct {
	case "image/jpeg":
		return ct, ".jpg", true
	case "image/png":
		return ct, ".png", true
	case "image/webp":
		return ct, ".webp", true
	}
	return "", "", false
}

func first512(data []byte) []byte {
	if len(data) > 512 {
		return data[:512]
	}
	return data
}

// mediaKeys derives deterministic storage keys for a photo.
func mediaKeys(propertyID, mediaID uuid.UUID, ext string) (orig, thumb string) {
	base := fmt.Sprintf("properties/%s/%s", propertyID.String(), mediaID.String())
	return base + "/original" + ext, base + "/thumb.jpg"
}

// Upload POST /api/v1/properties/:id/media — multipart "photo", owner/admin.
func (h *Handler) UploadMedia(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	propID, prop, ok := h.ownedProperty(c, u)
	if !ok {
		return nil // ownedProperty already responded
	}
	_ = prop
	if _, disabled := h.storage.(storage.Disabled); disabled {
		return observe.RespondError(c, http.StatusNotImplemented, "photo upload is not configured on this server", nil)
	}

	count, err := h.q.CountMediaForProperty(c.Request().Context(), propID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	if count >= MaxPhotosPerProperty {
		return observe.RespondError(c, http.StatusBadRequest, "photo limit reached for this property", nil)
	}

	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, MaxUploadBytes+1024)
	fh, err := c.FormFile("photo")
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "photo file is required", err)
	}
	f, err := fh.Open()
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "cannot read photo file", err)
	}
	defer f.Close()
	// Belt and suspenders: MaxBytesReader bounds the stream, ReadAll is capped.
	data := make([]byte, 0, 512<<10)
	buf := make([]byte, 32<<10)
	for {
		n, rerr := f.Read(buf)
		data = append(data, buf[:n]...)
		if len(data) > MaxUploadBytes {
			return observe.RespondError(c, http.StatusBadRequest, "photo exceeds maximum size", nil)
		}
		if rerr != nil {
			break
		}
	}

	contentType, ext, ok := sniffType(data)
	if !ok {
		return observe.RespondError(c, http.StatusBadRequest, "unsupported image type (jpeg, png, webp only)", nil)
	}
	img, err := decodeImage(data)
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "file is not a readable image", err)
	}

	thumb := imaging.Resize(img, ThumbWidthPx, 0, imaging.Lanczos)
	var thumbBuf bytes.Buffer
	if err := imaging.Encode(&thumbBuf, thumb, imaging.JPEG, imaging.JPEGQuality(80)); err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to process image", err)
	}

	mediaID, err := uuid.NewV7()
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	origKey, thumbKey := mediaKeys(propID, mediaID, ext)
	ctx := c.Request().Context()

	if _, err := h.storage.Put(ctx, origKey, bytes.NewReader(data), contentType); err != nil {
		if errors.Is(err, storage.ErrDisabled) {
			return observe.RespondError(c, http.StatusNotImplemented, "photo upload is not configured on this server", err)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "failed to store photo", err)
	}
	if _, err := h.storage.Put(ctx, thumbKey, &thumbBuf, "image/jpeg"); err != nil {
		h.compensate(ctx, origKey) // no orphaned original
		return observe.RespondError(c, http.StatusInternalServerError, "failed to store thumbnail", err)
	}

	var pos int32
	maxPos, err := h.q.MaxMediaPosition(ctx, propID)
	if err != nil {
		h.compensate(ctx, origKey, thumbKey)
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	pos = int32(maxPos) + 1

	m, err := h.q.CreateMedia(ctx, db.CreateMediaParams{
		ID: mediaID, PropertyID: propID,
		StorageKey: origKey, ThumbnailKey: thumbKey, Position: pos,
	})
	if err != nil {
		h.compensate(ctx, origKey, thumbKey)
		return observe.RespondError(c, http.StatusInternalServerError, "failed to record photo", err)
	}
	return c.JSON(http.StatusCreated, toMediaResponse(m, h.urlFor(ctx, false)))
}

// compensate best-effort deletes keys after a failed upload step, logging
// failures for operators instead of failing silently.
func (h *Handler) compensate(ctx context.Context, keys ...string) {
	for _, k := range keys {
		if err := h.storage.Delete(ctx, k); err != nil {
			slog.Warn("media: compensate delete failed", "key", k, "error", err.Error())
		}
	}
}

// ownedProperty fetches the property and enforces owner/admin. It responds
// directly on failure and reports false; callers return nil afterwards.
// Exact Stage-02 check-then-act pattern, reused — not reinvented.
func (h *Handler) ownedProperty(c echo.Context, u *auth.AuthUser) (uuid.UUID, db.Property, bool) {
	var zero db.Property
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = observe.RespondError(c, http.StatusBadRequest, "invalid property id", err)
		return uuid.Nil, zero, false
	}
	p, err := h.q.GetPropertyByID(c.Request().Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			_ = observe.RespondError(c, http.StatusNotFound, "property not found", nil)
		} else {
			_ = observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
		}
		return uuid.Nil, zero, false
	}
	if !isOwnerOrAdmin(u, p.AgentID) {
		_ = observe.RespondError(c, http.StatusForbidden, "forbidden", nil)
		return uuid.Nil, zero, false
	}
	return id, p, true
}

// visibleProperty fetches the property enforcing Stage-02 read visibility:
// published is public; otherwise owner/admin (401 unauthenticated, 403 wrong
// user — same semantics as property GET).
func (h *Handler) visibleProperty(c echo.Context) (db.Property, bool) {
	var zero db.Property
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = observe.RespondError(c, http.StatusBadRequest, "invalid property id", err)
		return zero, false
	}
	p, err := h.q.GetPropertyByID(c.Request().Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			_ = observe.RespondError(c, http.StatusNotFound, "property not found", nil)
		} else {
			_ = observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
		}
		return zero, false
	}
	if p.Status != "published" {
		u := auth.CurrentUser(c)
		if u == nil {
			_ = observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
			return zero, false
		}
		if !isOwnerOrAdmin(u, p.AgentID) {
			_ = observe.RespondError(c, http.StatusForbidden, "forbidden", nil)
			return zero, false
		}
	}
	return p, true
}

// ListMedia GET /api/v1/properties/:id/media — property visibility applies.
func (h *Handler) ListMedia(c echo.Context) error {
	p, ok := h.visibleProperty(c)
	if !ok {
		return nil
	}
	rows, err := h.q.ListMediaForProperty(c.Request().Context(), p.ID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	out := make([]mediaResponse, 0, len(rows))
	urlFor := h.urlFor(c.Request().Context(), false)
	for _, m := range rows {
		out = append(out, toMediaResponse(m, urlFor))
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"media": out})
}

// reorderRequest carries the full desired order: every current media id,
// exactly once, in the new display order.
type reorderRequest struct {
	Order []string `json:"order"`
}

// ReorderMedia PATCH /api/v1/properties/:id/media/reorder — owner/admin.
func (h *Handler) ReorderMedia(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	propID, _, ok := h.ownedProperty(c, u)
	if !ok {
		return nil
	}
	var req reorderRequest
	if err := c.Bind(&req); err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid request body", err)
	}
	rows, err := h.q.ListMediaForProperty(c.Request().Context(), propID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	if len(req.Order) != len(rows) {
		return observe.RespondError(c, http.StatusBadRequest, "order must contain exactly the property's current photo ids", nil)
	}
	known := make(map[string]bool, len(rows))
	for _, m := range rows {
		known[m.ID.String()] = true
	}
	seen := make(map[string]bool, len(req.Order))
	for _, id := range req.Order {
		if !known[id] || seen[id] {
			return observe.RespondError(c, http.StatusBadRequest, "order must contain exactly the property's current photo ids", nil)
		}
		seen[id] = true
	}
	ctx := c.Request().Context()
	for pos, idStr := range req.Order {
		mid, _ := uuid.Parse(idStr) // validated above via known-set
		if err := h.q.UpdateMediaPosition(ctx, db.UpdateMediaPositionParams{
			ID: mid, Position: int32(pos),
		}); err != nil {
			return observe.RespondError(c, http.StatusInternalServerError, "failed to reorder photos", err)
		}
	}
	updated, err := h.q.ListMediaForProperty(ctx, propID)
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	out := make([]mediaResponse, 0, len(updated))
	urlFor := h.urlFor(ctx, false)
	for _, m := range updated {
		out = append(out, toMediaResponse(m, urlFor))
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"media": out})
}

// DeleteMedia DELETE /api/v1/properties/:id/media/:media_id — owner/admin.
// Storage objects first: a storage failure fails the request (retryable) so
// objects are never silently orphaned; the DB row goes last.
func (h *Handler) DeleteMedia(c echo.Context) error {
	u := auth.CurrentUser(c)
	if u == nil {
		return observe.RespondError(c, http.StatusUnauthorized, "authentication required", nil)
	}
	propID, _, ok := h.ownedProperty(c, u)
	if !ok {
		return nil
	}
	mediaID, err := uuid.Parse(c.Param("media_id"))
	if err != nil {
		return observe.RespondError(c, http.StatusBadRequest, "invalid media id", err)
	}
	ctx := c.Request().Context()
	m, err := h.q.GetMediaByID(ctx, mediaID)
	if err != nil {
		if err == sql.ErrNoRows {
			return observe.RespondError(c, http.StatusNotFound, "photo not found", nil)
		}
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	if m.PropertyID != propID {
		return observe.RespondError(c, http.StatusNotFound, "photo not found", nil)
	}
	if err := h.storage.Delete(ctx, m.StorageKey); err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to delete stored photo", err)
	}
	if err := h.storage.Delete(ctx, m.ThumbnailKey); err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to delete stored thumbnail", err)
	}
	if err := h.q.DeleteMedia(ctx, mediaID); err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "failed to delete photo", err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "photo deleted"})
}

// attachCovers fills CoverThumbnailURL for a response list in one batch query.
// Best-effort: on error the list is returned without covers (covers enhance,
// never gate, the response). Uses the standard signed-URL TTL — attachCoversWith
// is the variant that can pass the long ?og=1 TTL.
func (h *Handler) attachCovers(ctx context.Context, out []propertyResponse) []propertyResponse {
	return h.attachCoversWith(ctx, out, h.urlFor(ctx, false))
}

// attachCoversWith is attachCovers with an explicit key→URL function, so the
// property GET handler can sign covers with the crawler/OG TTL (?og=1).
func (h *Handler) attachCoversWith(ctx context.Context, out []propertyResponse, urlFor func(key string) string) []propertyResponse {
	if len(out) == 0 {
		return out
	}
	ids := make([]uuid.UUID, 0, len(out))
	for _, p := range out {
		if id, err := uuid.Parse(p.ID); err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return out
	}
	rows, err := h.q.ListCoversForProperties(ctx, ids)
	if err != nil {
		return out
	}
	byProp := make(map[string]string, len(rows))
	for _, r := range rows {
		byProp[r.PropertyID.String()] = urlFor(r.ThumbnailKey)
	}
	for i := range out {
		if u, ok := byProp[out[i].ID]; ok {
			u := u
			out[i].CoverThumbnailURL = &u
		}
	}
	return out
}

// deletePropertyMedia removes every storage object for a property. Called by
// the property hard-delete handler BEFORE the DB delete (FK cascade clears
// rows, but no cascade can reach cloud storage). Any failure aborts the
// whole deletion — no silent orphans.
func (h *Handler) deletePropertyMedia(ctx context.Context, propID uuid.UUID) error {
	rows, err := h.q.ListMediaForProperty(ctx, propID)
	if err != nil {
		return err
	}
	for _, m := range rows {
		if err := h.storage.Delete(ctx, m.StorageKey); err != nil {
			return fmt.Errorf("delete %s: %w", m.StorageKey, err)
		}
		if err := h.storage.Delete(ctx, m.ThumbnailKey); err != nil {
			return fmt.Errorf("delete %s: %w", m.ThumbnailKey, err)
		}
	}
	return nil
}
