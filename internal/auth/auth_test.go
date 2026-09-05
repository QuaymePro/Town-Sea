//go:build integration

package auth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"

	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
)

func testSetup(t *testing.T) (*db.Queries, *config.Config, func()) {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres@localhost:5432/townandsea?sslmode=disable"
	}
	sqlDB, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping db: %v", err)
	}
	// Clean users/sessions for test isolation (delete sessions first due FK)
	_, _ = sqlDB.Exec("DELETE FROM sessions")
	_, _ = sqlDB.Exec("DELETE FROM users")
	q := db.New(sqlDB)
	cfg := &config.Config{
		ListenAddr:  ":0",
		DatabaseURL: dbURL,
		Environment: "development", // Secure false for test
	}
	cleanup := func() {
		_, _ = sqlDB.Exec("DELETE FROM sessions")
		_, _ = sqlDB.Exec("DELETE FROM users")
		sqlDB.Close()
	}
	return q, cfg, cleanup
}

func newEchoWithAuth(q *db.Queries, cfg *config.Config) (*echo.Echo, *Handler) {
	e := echo.New()
	h := NewHandler(q, cfg)
	// Session middleware
	api := e.Group("/api/v1")
	api.Use(SessionMiddleware(q, cfg))
	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)
	api.POST("/auth/logout", h.Logout)
	api.GET("/auth/me", h.Me)
	admin := api.Group("/admin")
	admin.Use(RequireRole("admin"))
	admin.POST("/users", h.AdminCreateUser)
	// Protected example routes
	api.GET("/protected", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"ok": "yes"})
	}, RequireAuth())
	admin.GET("/secret", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"secret": "42"})
	})
	return e, h
}

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash prefix wrong: %s", hash[:20])
	}
	if strings.Contains(hash, "correct-horse") {
		t.Fatalf("hash contains plaintext")
	}
	ok, err := VerifyPassword("correct-horse-battery-staple", hash)
	if err != nil || !ok {
		t.Fatalf("verify correct failed: %v ok=%v", err, ok)
	}
	ok, _ = VerifyPassword("wrong-password", hash)
	if ok {
		t.Fatalf("verify wrong should fail")
	}
}

func TestRegisterLoginLogout(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e, _ := newEchoWithAuth(q, cfg)

	// Register
	body := `{"email":"alice@example.com","password":"password123","name":"Alice"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("register status %d body %s", rec.Code, rec.Body.String())
	}
	var regResp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &regResp)
	if regResp["role"] != "client" {
		t.Fatalf("expected client role, got %v", regResp["role"])
	}
	if _, hasHash := regResp["password_hash"]; hasHash {
		t.Fatalf("response must not contain password_hash")
	}
	cookie := rec.Header().Get("Set-Cookie")
	if !strings.Contains(cookie, "session_token=") {
		t.Fatalf("register should set session cookie, got %q", cookie)
	}
	if !strings.Contains(cookie, "HttpOnly") {
		t.Fatalf("cookie missing HttpOnly: %q", cookie)
	}
	if !strings.Contains(strings.ToLower(cookie), "samesite=lax") {
		t.Fatalf("cookie missing SameSite=Lax: %q", cookie)
	}
	// In development, Secure should NOT be present (we allow HTTP)
	if strings.Contains(cookie, "Secure") {
		t.Fatalf("dev cookie should not have Secure flag: %q", cookie)
	}

	// Duplicate email should be 409 case-insensitive
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	e.ServeHTTP(rec2, req2)
	if rec2.Code != 409 {
		t.Fatalf("duplicate should be 409 got %d %s", rec2.Code, rec2.Body.String())
	}
	// Duplicate with different case
	bodyUpper := `{"email":"ALICE@EXAMPLE.COM","password":"password123","name":"Alice2"}`
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(bodyUpper))
	req3.Header.Set("Content-Type", "application/json")
	rec3 := httptest.NewRecorder()
	e.ServeHTTP(rec3, req3)
	if rec3.Code != 409 {
		t.Fatalf("case-insensitive duplicate should be 409 got %d %s", rec3.Code, rec3.Body.String())
	}

	// Login with correct credentials
	loginBody := `{"email":"alice@example.com","password":"password123"}`
	reqL := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(loginBody))
	reqL.Header.Set("Content-Type", "application/json")
	recL := httptest.NewRecorder()
	e.ServeHTTP(recL, reqL)
	if recL.Code != 200 {
		t.Fatalf("login status %d body %s", recL.Code, recL.Body.String())
	}
	cookieLogin := recL.Header().Get("Set-Cookie")
	if !strings.Contains(cookieLogin, "session_token=") {
		t.Fatalf("login should set cookie")
	}
	// Extract token
	tokenVal := strings.Split(strings.Split(cookieLogin, "session_token=")[1], ";")[0]

	// Login wrong password -> generic error
	reqW := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"alice@example.com","password":"wrongpass1"}`))
	reqW.Header.Set("Content-Type", "application/json")
	recW := httptest.NewRecorder()
	e.ServeHTTP(recW, reqW)
	if recW.Code != 401 {
		t.Fatalf("wrong password should be 401 got %d", recW.Code)
	}
	var errResp map[string]string
	json.Unmarshal(recW.Body.Bytes(), &errResp)
	if !strings.Contains(strings.ToLower(errResp["error"]), "invalid credentials") {
		t.Fatalf("wrong password should return generic invalid credentials, got %v", errResp)
	}

	// Unknown email same generic error
	reqU := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"nobody@example.com","password":"password123"}`))
	reqU.Header.Set("Content-Type", "application/json")
	recU := httptest.NewRecorder()
	e.ServeHTTP(recU, reqU)
	if recU.Code != 401 {
		t.Fatalf("unknown email should be 401 got %d", recU.Code)
	}
	json.Unmarshal(recU.Body.Bytes(), &errResp)
	if !strings.Contains(strings.ToLower(errResp["error"]), "invalid credentials") {
		t.Fatalf("unknown email should return same generic error")
	}
	if recW.Body.String() != recU.Body.String() {
		// Both should be identical messages; compare error field
		var w, u map[string]string
		json.Unmarshal(recW.Body.Bytes(), &w)
		json.Unmarshal(recU.Body.Bytes(), &u)
		if w["error"] != u["error"] {
			t.Fatalf("error messages differ: %q vs %q", w["error"], u["error"])
		}
	}

	// Me with valid cookie
	reqMe := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	reqMe.AddCookie(&http.Cookie{Name: SessionCookieName, Value: tokenVal})
	recMe := httptest.NewRecorder()
	e.ServeHTTP(recMe, reqMe)
	if recMe.Code != 200 {
		t.Fatalf("me should be 200 got %d %s", recMe.Code, recMe.Body.String())
	}
	var meResp map[string]map[string]interface{}
	json.Unmarshal(recMe.Body.Bytes(), &meResp)
	if meResp["user"]["email"] != "alice@example.com" {
		t.Fatalf("me email mismatch %v", meResp)
	}

	// Sliding expiry: record expiry, then make another request and check it advanced
	sqlDB, _ := sql.Open("postgres", cfg.DatabaseURL)
	defer sqlDB.Close()
	q2 := db.New(sqlDB)
	hash := HashToken(tokenVal)
	sessBefore, err := q2.GetSessionByTokenHashRaw(context.Background(), hash)
	if err != nil {
		// try with background context via direct query
		var expires time.Time
		err2 := sqlDB.QueryRow("SELECT expires_at FROM sessions WHERE token_hash=$1", hash).Scan(&expires)
		if err2 != nil {
			t.Fatalf("get session before: %v %v", err, err2)
		}
		sessBefore = db.Session{ExpiresAt: expires}
	}
	time.Sleep(1100 * time.Millisecond)
	reqMe2 := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	reqMe2.AddCookie(&http.Cookie{Name: SessionCookieName, Value: tokenVal})
	recMe2 := httptest.NewRecorder()
	e.ServeHTTP(recMe2, reqMe2)
	var expiresAfter time.Time
	err = sqlDB.QueryRow("SELECT expires_at FROM sessions WHERE token_hash=$1", hash).Scan(&expiresAfter)
	if err != nil {
		t.Fatalf("get session after: %v", err)
	}
	if !expiresAfter.After(sessBefore.ExpiresAt) {
		t.Fatalf("sliding expiry should advance: before %v after %v", sessBefore.ExpiresAt, expiresAfter)
	}

	// Logout deletes row
	reqOut := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	reqOut.AddCookie(&http.Cookie{Name: SessionCookieName, Value: tokenVal})
	recOut := httptest.NewRecorder()
	e.ServeHTTP(recOut, reqOut)
	if recOut.Code != 200 {
		t.Fatalf("logout status %d", recOut.Code)
	}
	// Cookie cleared
	co := recOut.Header().Get("Set-Cookie")
	if !strings.Contains(co, "Max-Age=0") && !strings.Contains(co, "Max-Age=-1") && !strings.Contains(co, "Expires=Thu, 01 Jan 1970") {
		// Check MaxAge=-1 present
		if !strings.Contains(co, "MaxAge") && !strings.Contains(co, "Max-Age") {
			t.Fatalf("logout should clear cookie, got %q", co)
		}
	}
	var count int
	err = sqlDB.QueryRow("SELECT COUNT(*) FROM sessions WHERE token_hash=$1", hash).Scan(&count)
	if err != nil {
		t.Fatalf("count query: %v", err)
	}
	if count != 0 {
		t.Fatalf("session row should be deleted after logout, count=%d", count)
	}
	// Me after logout should be 401
	reqMeAfter := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	reqMeAfter.AddCookie(&http.Cookie{Name: SessionCookieName, Value: tokenVal})
	recMeAfter := httptest.NewRecorder()
	e.ServeHTTP(recMeAfter, reqMeAfter)
	if recMeAfter.Code != 401 {
		t.Fatalf("me after logout should be 401 got %d", recMeAfter.Code)
	}
}

func TestRBAC(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e, _ := newEchoWithAuth(q, cfg)

	// Helper to register and get token
	registerAndGetToken := func(email, password, name string) string {
		body := `{"email":"` + email + `","password":"` + password + `","name":"` + name + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != 201 {
			t.Fatalf("register %s failed %d %s", email, rec.Code, rec.Body.String())
		}
		cookie := rec.Header().Get("Set-Cookie")
		return strings.Split(strings.Split(cookie, "session_token=")[1], ";")[0]
	}

	clientToken := registerAndGetToken("client@example.com", "password123", "Client")
	_ = clientToken

	// Create admin user via DB directly then login to get admin token
	// First create admin via direct DB insert with hashed password
	hash, _ := HashPassword("adminpass123")
	sqlDB, _ := sql.Open("postgres", cfg.DatabaseURL)
	defer sqlDB.Close()
	// Use google uuid
	// We need to insert admin manually
	adminUUID := "00000000-0000-7000-8000-000000000001"
	_, err := sqlDB.Exec("INSERT INTO users (id, email, password_hash, role, name) VALUES ($1,$2,$3,'admin','Admin')", adminUUID, "admin@example.com", hash)
	if err != nil {
		t.Fatalf("insert admin: %v", err)
	}
	// Login as admin
	reqL := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"admin@example.com","password":"adminpass123"}`))
	reqL.Header.Set("Content-Type", "application/json")
	recL := httptest.NewRecorder()
	e.ServeHTTP(recL, reqL)
	if recL.Code != 200 {
		t.Fatalf("admin login failed %d %s", recL.Code, recL.Body.String())
	}
	adminToken := strings.Split(strings.Split(recL.Header().Get("Set-Cookie"), "session_token=")[1], ";")[0]

	// Client cannot access admin route
	reqAdminClient := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", bytes.NewBufferString(`{"email":"newagent@example.com","password":"password123","name":"New Agent","role":"agent"}`))
	reqAdminClient.Header.Set("Content-Type", "application/json")
	reqAdminClient.AddCookie(&http.Cookie{Name: SessionCookieName, Value: clientToken})
	recAdminClient := httptest.NewRecorder()
	e.ServeHTTP(recAdminClient, reqAdminClient)
	if recAdminClient.Code != 403 {
		t.Fatalf("client accessing admin should be 403 got %d %s", recAdminClient.Code, recAdminClient.Body.String())
	}

	// Unauthenticated cannot access admin
	reqNoAuth := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", bytes.NewBufferString(`{"email":"newagent2@example.com","password":"password123","name":"New Agent2","role":"agent"}`))
	reqNoAuth.Header.Set("Content-Type", "application/json")
	recNoAuth := httptest.NewRecorder()
	e.ServeHTTP(recNoAuth, reqNoAuth)
	if recNoAuth.Code != 401 {
		t.Fatalf("unauthenticated admin should be 401 got %d", recNoAuth.Code)
	}

	// Admin can create agent
	reqAdmin := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", bytes.NewBufferString(`{"email":"agent1@example.com","password":"password123","name":"Agent One","role":"agent"}`))
	reqAdmin.Header.Set("Content-Type", "application/json")
	reqAdmin.AddCookie(&http.Cookie{Name: SessionCookieName, Value: adminToken})
	recAdmin := httptest.NewRecorder()
	e.ServeHTTP(recAdmin, reqAdmin)
	if recAdmin.Code != 201 {
		t.Fatalf("admin create agent failed %d %s", recAdmin.Code, recAdmin.Body.String())
	}
	var created map[string]interface{}
	json.Unmarshal(recAdmin.Body.Bytes(), &created)
	if created["role"] != "agent" {
		t.Fatalf("expected agent role got %v", created)
	}

	// Admin can create client and admin
	for _, role := range []string{"client", "admin"} {
		body := `{"email":"` + role + `2@example.com","password":"password123","name":"` + role + `","role":"` + role + `"}` 
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: adminToken})
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != 201 {
			t.Fatalf("admin create %s failed %d %s", role, rec.Code, rec.Body.String())
		}
	}

	// Verify password stored as hash not plaintext
	var storedHash string
	err = sqlDB.QueryRow("SELECT password_hash FROM users WHERE email='agent1@example.com'").Scan(&storedHash)
	if err != nil {
		t.Fatalf("query hash: %v", err)
	}
	if !strings.HasPrefix(storedHash, "$argon2id$") {
		t.Fatalf("stored hash should be argon2id, got %q", storedHash[:30])
	}
	if strings.Contains(storedHash, "password123") {
		t.Fatalf("hash must not contain plaintext")
	}
}

func TestShortPasswordRejected(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e, _ := newEchoWithAuth(q, cfg)
	body := `{"email":"short@example.com","password":"short","name":"Short"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("short password should be 400 got %d %s", rec.Code, rec.Body.String())
	}
}
