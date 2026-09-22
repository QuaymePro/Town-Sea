//go:build integration

package property

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/disintegration/imaging"
	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/storage"
	"github.com/townandsea/townandsea/internal/testdb"
)

func newMediaEcho(q *db.Queries, cfg *config.Config, st *storage.Fake) *echo.Echo {
	e := echo.New()
	ah := auth.NewHandler(q, cfg)
	ph := NewHandlerWithStorage(q, cfg, st)
	api := e.Group("/api/v1")
	api.Use(auth.SessionMiddleware(q, cfg))
	api.POST("/auth/register", ah.Register)
	api.POST("/auth/login", ah.Login)
	api.GET("/properties", ph.List)
	api.GET("/properties/:id", ph.Get)
	api.GET("/properties/:id/media", ph.ListMedia)
	w := api.Group("/properties")
	w.Use(auth.RequireRole("agent", "admin"))
	w.POST("", ph.Create)
	w.PUT("/:id", ph.Update)
	w.DELETE("/:id", ph.Delete)
	w.POST("/:id/media", ph.UploadMedia)
	w.PATCH("/:id/media/reorder", ph.ReorderMedia)
	w.DELETE("/:id/media/:media_id", ph.DeleteMedia)
	return e
}

func openMediaDB(t *testing.T) *sql.DB {
	t.Helper()
	dbURL := testdb.URL(t)
	sqlDB, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping db: %v", err)
	}
	return sqlDB
}

func mediaSetup(t *testing.T) (*echo.Echo, *storage.Fake, *sql.DB, func()) {
	t.Helper()
	q, cfg, cleanup := testSetup(t)
	sqlDB := openMediaDB(t)
	st := storage.NewFake("")
	e := newMediaEcho(q, cfg, st)
	return e, st, sqlDB, func() { cleanup(); sqlDB.Close() }
}

// testJPEG renders a real JPEG of the given size.
func testJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := imaging.New(w, h, color.NRGBA{R: 200, G: 100, B: 50, A: 255})
	var buf bytes.Buffer
	if err := imaging.Encode(&buf, img, imaging.JPEG); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := imaging.New(w, h, color.NRGBA{R: 50, G: 150, B: 200, A: 255})
	var buf bytes.Buffer
	if err := imaging.Encode(&buf, img, imaging.PNG); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func doUpload(e *echo.Echo, path, field, filename string, data []byte, token string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile(field, filename)
	if err != nil {
		panic(err)
	}
	_, _ = io.Copy(fw, bytes.NewReader(data))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func createMediaProperty(t *testing.T, e *echo.Echo, token, title, status string) string {
	t.Helper()
	body := fmt.Sprintf(`{"title":%q,"listing_type":"sale","status":%q,"property_type":"house",`+
		`"price_amount":500000,"price_currency":"USD","address_line":"1 Ave","city":"Monaco","country":"Monaco"}`,
		title, status)
	rec := doReq(e, "POST", "/api/v1/properties", body, token)
	if rec.Code != 201 {
		t.Fatalf("create property: %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	return created["id"].(string)
}

func uploadPhoto(t *testing.T, e *echo.Echo, propID, filename string, data []byte, token string) map[string]interface{} {
	t.Helper()
	rec := doUpload(e, "/api/v1/properties/"+propID+"/media", "photo", filename, data, token)
	if rec.Code != 201 {
		t.Fatalf("upload %s: %d %s", filename, rec.Code, rec.Body.String())
	}
	var m map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	return m
}

// mockSignedTTL is the URL suffix the fake storage embeds for a TTL
// (storage.SignedURL mock-signed://<key>?ttl=<ttl>).
func mockSignedTTL(og bool) string {
	if og {
		return "ttl=168h0m0s"
	}
	return "ttl=1h0m0s"
}

// toMockSignedURL rebuilds the expected fake-signed URL from a response map's
// own keyhint: the URL must embed the same storage key the DB holds, so we
// derive the expected value from the property/media id present in the row.
//
// Simpler and just as strict: assert the URL shape (mock-signed scheme,
// key suffix, TTL). Exact key equality is covered by the unit tests of
// storage.KeyFromStoredValue / URLResolver.
func toMockSignedURL(t *testing.T, field string, row map[string]interface{}, kind string, og bool) string {
	t.Helper()
	got, _ := row[field].(string)
	prefix := "mock-signed://"
	if !strings.HasPrefix(got, prefix) || !strings.HasSuffix(got, "?"+mockSignedTTL(og)) {
		t.Fatalf("%s is not a standard fake-signed URL: %v", field, row[field])
	}
	key := strings.TrimSuffix(strings.TrimPrefix(got, prefix), "?"+mockSignedTTL(og))
	if !strings.HasPrefix(key, "properties/") {
		t.Fatalf("%s key wrong: %v", field, row[field])
	}
	switch kind {
	case "original":
		if strings.HasSuffix(key, "/thumb.jpg") {
			t.Fatalf("%s should be the original, got thumb: %v", field, row[field])
		}
	case "thumb":
		if !strings.HasSuffix(key, "/thumb.jpg") {
			t.Fatalf("%s should be the thumbnail: %v", field, row[field])
		}
	}
	return got
}

func TestMediaUploadAndThumbnail(t *testing.T) {
	e, st, sqlDB, cleanup := mediaSetup(t)
	defer cleanup()
	agent := registerToken(t, e, sqlDB, "ph@example.com", "password123", "Ph", "agent")
	propID := createMediaProperty(t, e, agent, "Photo House", "published")

	jpeg := testJPEG(t, 800, 600)
	m1 := uploadPhoto(t, e, propID, "front.jpg", jpeg, agent)
	if m1["position"].(float64) != 0 {
		t.Fatalf("first photo position should be 0: %v", m1)
	}
	// Stage-15: with no public base URL (test cfg has none), media URLs are
	// presigned via the fake storage — mock-signed:// embedding the TTL.
	if got := m1["url"].(string); got != toMockSignedURL(t, "url", m1, "original", false) {
		t.Fatalf("url wrong: %v", m1["url"])
	}
	if got := m1["thumbnail_url"].(string); got != toMockSignedURL(t, "thumbnail_url", m1, "thumb", false) {
		t.Fatalf("thumb url wrong: %v", m1["thumbnail_url"])
	}

	png := testPNG(t, 400, 400)
	m2 := uploadPhoto(t, e, propID, "side.png", png, agent)
	if m2["position"].(float64) != 1 {
		t.Fatalf("second photo position should be 1: %v", m2)
	}

	// 2 photos × (original + thumb) = 4 stored objects.
	if len(st.Objects) != 4 {
		t.Fatalf("expected 4 stored objects, got %d", len(st.Objects))
	}
	// Thumbnail is a real 600px-wide JPEG.
	// NOTE (Stage-12C fix): pick the FIRST photo's thumb specifically — the
	// fake storage is a map (random iteration order), so matching any
	// /thumb.jpg key flakily grabbed the second (square) photo's thumb.
	var thumbBytes []byte
	media1ID, _ := m1["id"].(string)
	for k, v := range st.Objects {
		if strings.HasSuffix(k, "/thumb.jpg") && strings.Contains(k, media1ID) {
			thumbBytes = v
			break
		}
	}
	if thumbBytes == nil {
		t.Fatalf("no thumbnail stored")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(thumbBytes))
	if err != nil {
		t.Fatalf("thumb not decodable: %v", err)
	}
	if format != "jpeg" || cfg.Width != 600 || cfg.Height != 450 {
		t.Fatalf("thumb should be 600x450 jpeg, got %dx%d %s", cfg.Width, cfg.Height, format)
	}
	// DB rows exist with keys (not full URLs).
	var keyCount int
	_ = sqlDB.QueryRow(`SELECT COUNT(*) FROM property_media WHERE property_id=$1 AND storage_key LIKE 'properties/%'`, propID).Scan(&keyCount)
	if keyCount != 2 {
		t.Fatalf("db rows with keys: %d", keyCount)
	}
	// Cover attached on property GET (first-position thumbnail).
	rec := doReq(e, "GET", "/api/v1/properties/"+propID, "", "")
	if rec.Code != 200 {
		t.Fatalf("get property: %d", rec.Code)
	}
	var prop map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &prop)
	cover, _ := prop["cover_thumbnail_url"].(string)
	// Stage-15: signed standard-TTL cover on a plain GET.
	if cover != toMockSignedURL(t, "cover_thumbnail_url", prop, "thumb", false) {
		t.Fatalf("cover thumbnail missing: %v", prop["cover_thumbnail_url"])
	}
	// ?og=1: same cover under the long TTL.
	rec = doReq(e, "GET", "/api/v1/properties/"+propID+"?og=1", "", "")
	if rec.Code != 200 {
		t.Fatalf("get property ?og=1: %d", rec.Code)
	}
	var ogProp map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &ogProp)
	if got, _ := ogProp["cover_thumbnail_url"].(string); got != toMockSignedURL(t, "cover_thumbnail_url", ogProp, "thumb", true) {
		t.Fatalf("og cover thumbnail wrong: %v", ogProp["cover_thumbnail_url"])
	}
	// Cover attached on public list too.
	rec = doReq(e, "GET", "/api/v1/properties", "", "")
	var list map[string][]map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	found := false
	for _, p := range list["properties"] {
		if p["id"] == propID {
			found = true
			if c, _ := p["cover_thumbnail_url"].(string); c == "" {
				t.Fatalf("list cover missing for %s", propID)
			}
		}
	}
	if !found {
		t.Fatalf("property missing from public list")
	}
}

func TestMediaValidation(t *testing.T) {
	e, st, sqlDB, cleanup := mediaSetup(t)
	defer cleanup()
	_ = st
	agent := registerToken(t, e, sqlDB, "pv@example.com", "password123", "Pv", "agent")
	agentB := registerToken(t, e, sqlDB, "pvb@example.com", "password123", "PvB", "agent")
	client := registerToken(t, e, sqlDB, "pvc@example.com", "password123", "PvC", "client")
	propID := createMediaProperty(t, e, agent, "Valid House", "published")

	// Text file renamed to .jpg → rejected by content sniffing, not extension.
	rec := doUpload(e, "/api/v1/properties/"+propID+"/media", "photo", "evil.jpg", []byte("this is plain text, not an image"), agent)
	if rec.Code != 400 {
		t.Fatalf("fake image should be 400, got %d %s", rec.Code, rec.Body.String())
	}
	// Oversized upload rejected.
	big := make([]byte, MaxUploadBytes+1)
	rec = doUpload(e, "/api/v1/properties/"+propID+"/media", "photo", "big.jpg", big, agent)
	if rec.Code != 400 {
		t.Fatalf("oversize should be 400, got %d %s", rec.Code, rec.Body.String())
	}
	// Missing field name.
	rec = doUpload(e, "/api/v1/properties/"+propID+"/media", "wrongfield", "a.jpg", testJPEG(t, 10, 10), agent)
	if rec.Code != 400 {
		t.Fatalf("missing field should be 400, got %d", rec.Code)
	}
	// Cross-agent upload forbidden; client forbidden; unauthenticated 401.
	jpeg := testJPEG(t, 10, 10)
	if rec := doUpload(e, "/api/v1/properties/"+propID+"/media", "photo", "a.jpg", jpeg, agentB); rec.Code != 403 {
		t.Fatalf("agentB upload should be 403, got %d", rec.Code)
	}
	if rec := doUpload(e, "/api/v1/properties/"+propID+"/media", "photo", "a.jpg", jpeg, client); rec.Code != 403 {
		t.Fatalf("client upload should be 403, got %d", rec.Code)
	}
	if rec := doUpload(e, "/api/v1/properties/"+propID+"/media", "photo", "a.jpg", jpeg, ""); rec.Code != 401 {
		t.Fatalf("unauth upload should be 401, got %d", rec.Code)
	}
}

func TestMediaListVisibility(t *testing.T) {
	e, _, sqlDB, cleanup := mediaSetup(t)
	defer cleanup()
	agent := registerToken(t, e, sqlDB, "pl@example.com", "password123", "Pl", "agent")
	agentB := registerToken(t, e, sqlDB, "plb@example.com", "password123", "PlB", "agent")
	pubID := createMediaProperty(t, e, agent, "Pub House", "published")
	draftID := createMediaProperty(t, e, agent, "Draft House", "draft")
	uploadPhoto(t, e, pubID, "a.jpg", testJPEG(t, 20, 20), agent)
	uploadPhoto(t, e, draftID, "b.jpg", testJPEG(t, 20, 20), agent)

	// Published: public, no auth.
	if rec := doReq(e, "GET", "/api/v1/properties/"+pubID+"/media", "", ""); rec.Code != 200 {
		t.Fatalf("public list should be 200, got %d", rec.Code)
	}
	// Draft: unauth 401, other agent 403, owner 200.
	if rec := doReq(e, "GET", "/api/v1/properties/"+draftID+"/media", "", ""); rec.Code != 401 {
		t.Fatalf("unauth draft media should be 401, got %d", rec.Code)
	}
	if rec := doReq(e, "GET", "/api/v1/properties/"+draftID+"/media", "", agentB); rec.Code != 403 {
		t.Fatalf("agentB draft media should be 403, got %d", rec.Code)
	}
	rec := doReq(e, "GET", "/api/v1/properties/"+draftID+"/media", "", agent)
	if rec.Code != 200 {
		t.Fatalf("owner draft media should be 200, got %d", rec.Code)
	}
	var body map[string][]map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if len(body["media"]) != 1 {
		t.Fatalf("expected 1 draft photo: %s", rec.Body.String())
	}
	// Stage-15: media list items are signed too (standard TTL).
	if got := body["media"][0]["url"].(string); !strings.HasPrefix(got, "mock-signed://") || !strings.HasSuffix(got, "?ttl=1h0m0s") {
		t.Fatalf("list url not signed with standard TTL: %v", body["media"][0]["url"])
	}
}

// TestMediaPublicBaseFallback: with STORAGE_PUBLIC_BASE_URL set, Stage-06
// behaviour is preserved byte-for-byte — plain public URLs, no signing.
func TestMediaPublicBaseFallback(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	sqlDB := openMediaDB(t)
	defer sqlDB.Close()
	cfg.StoragePublicURL = "https://media.example.com"
	st := storage.NewFake("")
	e := newMediaEcho(q, cfg, st)

	agent := registerToken(t, e, sqlDB, "pb@example.com", "password123", "Pb", "agent")
	propID := createMediaProperty(t, e, agent, "Public Base House", "published")
	m := uploadPhoto(t, e, propID, "front.jpg", testJPEG(t, 800, 600), agent)
	if got := m["url"].(string); !strings.HasPrefix(got, "https://media.example.com/properties/") {
		t.Fatalf("public-base url wrong: %v", m["url"])
	}
	if got := m["thumbnail_url"].(string); !strings.HasSuffix(got, "/thumb.jpg") || strings.Contains(got, "mock-signed") {
		t.Fatalf("public-base thumb wrong: %v", m["thumbnail_url"])
	}
	rec := doReq(e, "GET", "/api/v1/properties/"+propID, "", "")
	if rec.Code != 200 {
		t.Fatalf("get property: %d", rec.Code)
	}
	var prop map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &prop)
	if got, _ := prop["cover_thumbnail_url"].(string); !strings.HasPrefix(got, "https://media.example.com/properties/") {
		t.Fatalf("public-base cover wrong: %v", prop["cover_thumbnail_url"])
	}
}

func TestMediaReorder(t *testing.T) {
	e, _, sqlDB, cleanup := mediaSetup(t)
	defer cleanup()
	agent := registerToken(t, e, sqlDB, "pr@example.com", "password123", "Pr", "agent")
	agentB := registerToken(t, e, sqlDB, "prb@example.com", "password123", "PrB", "agent")
	propID := createMediaProperty(t, e, agent, "Reorder House", "published")
	m1 := uploadPhoto(t, e, propID, "1.jpg", testJPEG(t, 10, 10), agent)
	m2 := uploadPhoto(t, e, propID, "2.jpg", testJPEG(t, 10, 10), agent)
	m3 := uploadPhoto(t, e, propID, "3.jpg", testJPEG(t, 10, 10), agent)

	// Reverse order → positions swap, cover changes.
	reorder := fmt.Sprintf(`{"order":[%q,%q,%q]}`, m3["id"], m2["id"], m1["id"])
	rec := doReq(e, "PATCH", "/api/v1/properties/"+propID+"/media/reorder", reorder, agent)
	if rec.Code != 200 {
		t.Fatalf("reorder: %d %s", rec.Code, rec.Body.String())
	}
	var body map[string][]map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	media := body["media"]
	if len(media) != 3 || media[0]["id"] != m3["id"] || media[0]["position"].(float64) != 0 {
		t.Fatalf("reorder wrong: %s", rec.Body.String())
	}
	if media[2]["id"] != m1["id"] || media[2]["position"].(float64) != 2 {
		t.Fatalf("reorder wrong: %s", rec.Body.String())
	}

	// Partial set rejected; unknown id rejected; cross-agent rejected.
	bad := fmt.Sprintf(`{"order":[%q,%q]}`, m1["id"], m2["id"])
	if rec := doReq(e, "PATCH", "/api/v1/properties/"+propID+"/media/reorder", bad, agent); rec.Code != 400 {
		t.Fatalf("partial order should be 400, got %d", rec.Code)
	}
	bad2 := fmt.Sprintf(`{"order":[%q,%q,"00000000-0000-7000-8000-000000000001"]}`, m1["id"], m2["id"])
	if rec := doReq(e, "PATCH", "/api/v1/properties/"+propID+"/media/reorder", bad2, agent); rec.Code != 400 {
		t.Fatalf("unknown id order should be 400, got %d", rec.Code)
	}
	if rec := doReq(e, "PATCH", "/api/v1/properties/"+propID+"/media/reorder", reorder, agentB); rec.Code != 403 {
		t.Fatalf("agentB reorder should be 403, got %d", rec.Code)
	}
}

func TestMediaDeleteCleansStorage(t *testing.T) {
	e, st, sqlDB, cleanup := mediaSetup(t)
	defer cleanup()
	agent := registerToken(t, e, sqlDB, "pd@example.com", "password123", "Pd", "agent")
	agentB := registerToken(t, e, sqlDB, "pdb@example.com", "password123", "PdB", "agent")
	propID := createMediaProperty(t, e, agent, "Del House", "published")
	m := uploadPhoto(t, e, propID, "x.jpg", testJPEG(t, 10, 10), agent)
	mediaID := m["id"].(string)

	// Cross-agent delete forbidden.
	if rec := doReq(e, "DELETE", "/api/v1/properties/"+propID+"/media/"+mediaID, "", agentB); rec.Code != 403 {
		t.Fatalf("agentB delete should be 403, got %d", rec.Code)
	}
	// Owner delete: 200, row gone, BOTH storage objects gone.
	if rec := doReq(e, "DELETE", "/api/v1/properties/"+propID+"/media/"+mediaID, "", agent); rec.Code != 200 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
	var n int
	_ = sqlDB.QueryRow(`SELECT COUNT(*) FROM property_media WHERE id=$1`, mediaID).Scan(&n)
	if n != 0 {
		t.Fatalf("db row not deleted")
	}
	if len(st.Objects) != 0 {
		t.Fatalf("storage objects leaked: %v", keysOf(st))
	}
	// Deleting another agent's photo via own property id → 404 (no cross-link).
	propB := createMediaProperty(t, e, agentB, "B House", "published")
	mB := uploadPhoto(t, e, propB, "y.jpg", testJPEG(t, 10, 10), agentB)
	if rec := doReq(e, "DELETE", "/api/v1/properties/"+propID+"/media/"+mB["id"].(string), "", agent); rec.Code != 404 {
		t.Fatalf("foreign photo via own property should be 404, got %d", rec.Code)
	}
}

func TestPropertyDeleteCleansStorage(t *testing.T) {
	e, st, sqlDB, cleanup := mediaSetup(t)
	defer cleanup()
	agent := registerToken(t, e, sqlDB, "px@example.com", "password123", "Px", "agent")
	propID := createMediaProperty(t, e, agent, "Gone House", "published")
	uploadPhoto(t, e, propID, "1.jpg", testJPEG(t, 10, 10), agent)
	uploadPhoto(t, e, propID, "2.jpg", testJPEG(t, 10, 10), agent)
	if len(st.Objects) != 4 {
		t.Fatalf("setup: expected 4 objects, got %d", len(st.Objects))
	}

	if rec := doReq(e, "DELETE", "/api/v1/properties/"+propID, "", agent); rec.Code != 200 {
		t.Fatalf("property delete: %d %s", rec.Code, rec.Body.String())
	}
	var n int
	_ = sqlDB.QueryRow(`SELECT COUNT(*) FROM property_media WHERE property_id=$1`, propID).Scan(&n)
	if n != 0 {
		t.Fatalf("media rows not cascaded: %d", n)
	}
	if len(st.Objects) != 0 {
		t.Fatalf("STORAGE LEAK: %d objects remain: %v", len(st.Objects), keysOf(st))
	}
}

func TestUploadDisabled501(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	sqlDB := openMediaDB(t)
	defer sqlDB.Close()
	// Plain NewHandler wires Disabled storage.
	e := echo.New()
	ah := auth.NewHandler(q, cfg)
	ph := NewHandler(q, cfg)
	api := e.Group("/api/v1")
	api.Use(auth.SessionMiddleware(q, cfg))
	api.POST("/auth/register", ah.Register)
	api.POST("/auth/login", ah.Login)
	w := api.Group("/properties")
	w.Use(auth.RequireRole("agent", "admin"))
	w.POST("", ph.Create)
	w.POST("/:id/media", ph.UploadMedia)

	agent := registerToken(t, e, sqlDB, "pz@example.com", "password123", "Pz", "agent")
	propID := createMediaProperty(t, e, agent, "No Store House", "published")
	rec := doUpload(e, "/api/v1/properties/"+propID+"/media", "photo", "a.jpg", testJPEG(t, 10, 10), agent)
	if rec.Code != 501 {
		t.Fatalf("unconfigured storage should be 501, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestMediaCap(t *testing.T) {
	e, _, sqlDB, cleanup := mediaSetup(t)
	defer cleanup()
	agent := registerToken(t, e, sqlDB, "pc@example.com", "password123", "Pc", "agent")
	propID := createMediaProperty(t, e, agent, "Many House", "published")
	jpeg := testJPEG(t, 8, 8)
	for i := 0; i < MaxPhotosPerProperty; i++ {
		rec := doUpload(e, "/api/v1/properties/"+propID+"/media", "photo", fmt.Sprintf("%d.jpg", i), jpeg, agent)
		if rec.Code != 201 {
			t.Fatalf("upload %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	rec := doUpload(e, "/api/v1/properties/"+propID+"/media", "photo", "over.jpg", jpeg, agent)
	if rec.Code != 400 {
		t.Fatalf("21st upload should be 400, got %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "limit") {
		t.Fatalf("cap error should mention limit: %s", rec.Body.String())
	}
}

func TestSniffDetection(t *testing.T) {
	// WebP is accepted by header sniffing (RIFF....WEBP), exercising the
	// webp branch without needing a full encoder in tests.
	header := []byte("RIFF\x00\x00\x00\x00WEBPVP8 ")
	if _, _, ok := sniffType(header); !ok {
		t.Fatalf("webp header should sniff as webp")
	}
	if _, _, ok := sniffType([]byte("GIF89a....")); ok {
		t.Fatalf("gif must be rejected")
	}
}

func keysOf(st *storage.Fake) []string {
	keys := []string{}
	for k := range st.Objects {
		keys = append(keys, k)
	}
	return keys
}
