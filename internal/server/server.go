// Package server sets up the Echo HTTP server with routes and middleware.
package server

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq"

	"github.com/townandsea/townandsea/internal/admin"
	"github.com/townandsea/townandsea/internal/agent"
	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/health"
	"github.com/townandsea/townandsea/internal/lead"
	"github.com/townandsea/townandsea/internal/notify"
	"github.com/townandsea/townandsea/internal/observe"
	"github.com/townandsea/townandsea/internal/property"
	"github.com/townandsea/townandsea/internal/ratelimit"
	"github.com/townandsea/townandsea/internal/storage"
	"github.com/townandsea/townandsea/internal/user"
)

// corsAllowMethods is the single source for the CORS allow-list. The
// startup self-check (checkCORSMethodCoverage) compares it against the
// methods actually registered so the two can never drift silently.
var corsAllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}

// Server wraps the Echo instance and application state.
type Server struct {
	echo *echo.Echo
	cfg  *config.Config
	db   *sql.DB
	q    *db.Queries
	// notifyProc is nil unless SMTP is configured (Stage-07).
	notifyProc *notify.Processor
	// alertProc is nil unless SMTP is configured (Stage-10).
	alertProc *property.AlertProcessor
}

// New creates a configured Server instance. If db is nil, auth routes are still
// registered but will fail at request time — useful for tests that don't need DB.
func New(cfg *config.Config) (*Server, error) {
	return NewWithDB(cfg, nil)
}

// NewWithDB creates a server with an explicit sql.DB connection.
// It refuses to configure (let alone listen) when production cookie safety
// fails — callers (main) treat a non-nil error as fatal startup.
func NewWithDB(cfg *config.Config, sqlDB *sql.DB) (*Server, error) {
	observe.Init(cfg.Environment)
	observe.InitSentry(os.Getenv("SENTRY_DSN"), cfg.Environment)
	if err := auth.CheckCookieSafety(cfg.Environment, auth.CookieSecureForEnv); err != nil {
		return nil, err
	}

	e := echo.New()
	e.HideBanner = true

	// Middleware (order matters: request ID first so the access log line
	// and every downstream error log share one ID; Echo's Recover sits
	// outside sentryecho so re-panicked errors get the identical 500).
	e.Use(observe.RequestIDMiddleware())
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(observe.SentryMiddleware())
	e.Use(middleware.Secure())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     corsAllowMethods,
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))
	if !slices.Equal(cfg.CORSOrigins, config.DefaultCORSOrigins) {
		slog.Info("server: CORS origins configured", "origins", cfg.CORSOrigins)
	}

	// Health check routes
	e.GET("/healthz", health.Liveness)
	e.GET("/readyz", health.Readiness)

	// Setup DB queries if connection provided
	var q *db.Queries
	if sqlDB != nil {
		q = db.New(sqlDB)
	} else if cfg.DatabaseURL != "" {
		// Lazily open DB if URL provided and no explicit DB
		var err error
		sqlDB, err = sql.Open("postgres", cfg.DatabaseURL)
		if err != nil {
			slog.Warn("server: opening database failed, API routes disabled", "error", err.Error())
		} else {
			q = db.New(sqlDB)
		}
	}

	// API v1 group
	v1 := e.Group("/api/v1")

	if q != nil {
		ah := auth.NewHandler(q, cfg)

		// Session middleware applied globally to API routes (also to non-API for cookie refresh)
		v1.Use(auth.SessionMiddleware(q, cfg))

		// Stage-04: per-IP rate limits on credential-checking and public
		// write endpoints. Burst = limit; see internal/ratelimit for tuning.
		registerLimit := ratelimit.New(5) // 5 registrations/min/IP (argon2-heavy)
		submitLimit := ratelimit.New(20)  // 20 inquiries|contacts/min/IP

		// Public auth endpoints
		v1.POST("/auth/register", ah.Register, ratelimit.Middleware(registerLimit))
		if cfg.LoginRateLimit > 0 {
			loginLimit := ratelimit.New(cfg.LoginRateLimit)
			v1.POST("/auth/login", ah.Login, ratelimit.Middleware(loginLimit))
		} else {
			v1.POST("/auth/login", ah.Login) // rate limiting disabled (E2E / test mode)
		}
		v1.POST("/auth/logout", ah.Logout)
		v1.GET("/auth/me", ah.Me)

		// Admin-only endpoints
		adminH := admin.NewHandler(q)
		admin := v1.Group("/admin")
		admin.Use(auth.RequireRole("admin"))
		admin.POST("/users", ah.AdminCreateUser)
		admin.GET("/users", adminH.ListUsers)
		admin.GET("/stats", adminH.GetStats)
		admin.PATCH("/users/:id/role", adminH.ChangeUserRole)
		admin.POST("/users/:id/deactivate", adminH.DeactivateUser)
		admin.POST("/users/:id/reactivate", adminH.ReactivateUser)
		admin.DELETE("/users/:id", adminH.DeleteUser)
		// Stage-11C: agent directory (admin-only, lives under /agents not /admin/agents).
		adminH.SetConfig(cfg)
		admin.GET("/system", adminH.GetSystemInfo)
		// Stage-12C: featured-property curation (admin-only; group already
		// carries RequireRole("admin")).
		admin.POST("/properties/:id/feature", adminH.FeatureProperty)
		admin.DELETE("/properties/:id/feature", adminH.UnfeatureProperty)

		// Stage-12A: public agent profile endpoints (no auth required).
		agentH := agent.NewHandlerWithStorage(q, cfg, newStorageFromConfig(cfg))
		v1.GET("/agents/by-slug/:slug", agentH.GetAgentProfile)
		v1.GET("/agents/:id/listings", agentH.GetAgentListings)

		// Stage-12B: public agent directory (no auth required).
		v1.GET("/agents", agentH.ListAgentsDirectory)

		// Stage-12B: authenticated user profile endpoints.
		userH := user.NewHandler(q, cfg, newStorageFromConfig(cfg))
		v1.GET("/users/me", userH.GetMe, auth.RequireAuth())
		v1.PATCH("/users/me", userH.PatchMe, auth.RequireAuth())
		v1.POST("/users/me/avatar", userH.UploadAvatar, auth.RequireAuth())
		v1.DELETE("/users/me/avatar", userH.DeleteAvatar, auth.RequireAuth())

		// Stage-02: property aggregate (Stage-06: storage injected for media).
		ph := property.NewHandlerWithStorage(q, cfg, newStorageFromConfig(cfg))

		// Public reads (handler enforces draft/archived visibility)
		v1.GET("/properties", ph.List)
		v1.GET("/properties/search", ph.Search)
		// Stage-12C: featured list for the landing page (static path — Echo
		// resolves it before the /properties/:id param route).
		v1.GET("/properties/featured", ph.Featured)
		v1.GET("/properties/mine", ph.Mine, auth.RequireAuth())
		v1.GET("/properties/:id", ph.Get)
		v1.GET("/properties/:id/media", ph.ListMedia)

		// Agent/admin writes (handler enforces ownership on update/delete)
		propWrite := v1.Group("/properties")
		propWrite.Use(auth.RequireRole("agent", "admin"))
		propWrite.POST("", ph.Create)
		propWrite.PUT("/:id", ph.Update)
		propWrite.DELETE("/:id", ph.Delete)
		// Stage-06: media management (same ownership pattern).
		propWrite.POST("/:id/media", ph.UploadMedia)
		propWrite.PATCH("/:id/media/reorder", ph.ReorderMedia)
		propWrite.DELETE("/:id/media/:media_id", ph.DeleteMedia)

		// Stage-03: leads & inquiries
		lh := lead.NewHandler(q, cfg)

		// Public write-only submission (no auth; never readable back publicly)
		// Rate-limited per IP (shared submission bucket).
		v1.POST("/inquiries", lh.CreateInquiry, ratelimit.Middleware(submitLimit))
		v1.POST("/contact", lh.CreateContact, ratelimit.Middleware(submitLimit))

		// Agent/admin lead management (handler enforces assignment visibility;
		// client role is rejected by RequireRole, unauthenticated by handlers)
		leadRW := v1.Group("/leads")
		leadRW.Use(auth.RequireRole("agent", "admin"))
		leadRW.GET("", lh.List)
		leadRW.GET("/:id", lh.Get)
		leadRW.PATCH("/:id", lh.Patch)

		inqRW := v1.Group("/inquiries")
		inqRW.Use(auth.RequireRole("agent", "admin"))
		inqRW.GET("/:id", lh.GetInquiry)

		// Stage-10: saved searches (any authenticated role, including
		// clients — ownership is per-user, enforced in handlers).
		savedRW := v1.Group("/saved-searches")
		savedRW.Use(auth.RequireAuth())
		savedRW.POST("", ph.CreateSavedSearch)
		savedRW.GET("", ph.ListSavedSearches)
		savedRW.GET("/:id", ph.GetSavedSearch)
		savedRW.PUT("/:id", ph.UpdateSavedSearch)
		savedRW.DELETE("/:id", ph.DeleteSavedSearch)
		savedRW.POST("/:id/run", ph.RunSavedSearch)
		savedRW.GET("/:id/matches", ph.SavedSearchMatches)

		// Stage-07: outbox processor (in-process ticker goroutine). Started
		// only when an SMTP relay is configured; otherwise logged once and
		// skipped — no dials, no sends, nothing to shut down.
		srv := &Server{echo: e, cfg: cfg, db: sqlDB, q: q}
		srv.notifyProc = startNotifier(q, cfg)
		srv.alertProc = startAlerter(q, ph, cfg)
		checkCORSMethodCoverage(e)
		return srv, nil
	}

	return &Server{echo: e, cfg: cfg, db: sqlDB, q: q}, nil
}

// checkCORSMethodCoverage logs a WARN for every registered route method
// missing from corsAllowMethods. Browsers enforce CORS preflight while
// curl and integration tests bypass it entirely, so without this check a
// new route method surfaces only as a mysterious browser-only failure
// (Stage-11B lesson). Warn-only: never fatal, never behavior-changing.
func checkCORSMethodCoverage(e *echo.Echo) {
	allowed := make(map[string]bool, len(corsAllowMethods))
	for _, m := range corsAllowMethods {
		allowed[strings.ToUpper(m)] = true
	}
	missing := make(map[string]bool)
	for _, r := range e.Routes() {
		// Echo registers its 404 handler under a sentinel method that
		// never appears on the wire — not a real route method.
		if r.Method == echo.RouteNotFound {
			continue
		}
		if m := strings.ToUpper(r.Method); !allowed[m] {
			missing[m] = true
		}
	}
	for m := range missing {
		slog.Warn("server: CORS allow-list missing registered route method; browser requests with this method will fail preflight", "method", m)
	}
}

// startAlerter wires the saved-search alert processor. Same SMTP gating as
// the notifier: no relay, no goroutine. Shares the sender construction.
func startAlerter(q *db.Queries, ph *property.Handler, cfg *config.Config) *property.AlertProcessor {
	if cfg.SMTPHost == "" {
		slog.Info("server: saved-search alerts disabled (SMTP_HOST not set)")
		return nil
	}
	proc := property.NewAlertProcessor(q, ph, newSMTPSender(cfg), cfg.AppBaseURL, slog.Default(), cfg.AlertInterval)
	proc.Start(context.Background())
	slog.Info("server: saved-search alert processor started", "interval", cfg.AlertInterval.String())
	return proc
}

// newSMTPSender builds the shared relay sender from configuration.
func newSMTPSender(cfg *config.Config) notify.Sender {
	return notify.NewSMTP(notify.SMTPConfig{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
		From:     cfg.SMTPFromAddress,
	})
}

// startNotifier wires the notification processor (nil when SMTP unconfigured).
func startNotifier(q *db.Queries, cfg *config.Config) *notify.Processor {
	if cfg.SMTPHost == "" {
		slog.Info("server: notifications disabled (SMTP_HOST not set)")
		return nil
	}
	proc := notify.NewProcessor(q, newSMTPSender(cfg), cfg.AppBaseURL, slog.Default())
	proc.Start(context.Background())
	slog.Info("server: notification processor started", "interval", notify.DefaultInterval.String())
	return proc
}

// newStorageFromConfig wires the object-storage backend from configuration.
// No bucket configured → Disabled (uploads 501 loudly instead of attempting
// real network calls). S3 construction failures also fall back to Disabled
// with a startup log — media uploads 501 rather than crashing the server.
func newStorageFromConfig(cfg *config.Config) storage.Storage {
	if cfg.StorageBucket == "" {
		return storage.Disabled{}
	}
	s3c, err := storage.NewS3(storage.S3Config{
		Endpoint:  cfg.StorageEndpoint,
		Region:    cfg.StorageRegion,
		Bucket:    cfg.StorageBucket,
		AccessKey: cfg.StorageKey,
		SecretKey: cfg.StorageSecret,
		PublicURL: cfg.StoragePublicURL,
	})
	if err != nil {
		slog.Warn("server: storage disabled", "error", err.Error())
		return storage.Disabled{}
	}
	// Stage-15: make the media-URL policy explicit at startup — a private
	// bucket (no public base URL) serves presigned, expiring URLs.
	if cfg.StoragePublicURL == "" {
		slog.Info("server: media served via presigned URLs (private bucket)",
			"ttl", cfg.SignedURLTTL.String(), "og_ttl", cfg.SignedURLTTLOG.String())
	} else {
		slog.Info("server: media served via public base URL", "public_base_url", cfg.StoragePublicURL)
	}
	return s3c
}

// Echo returns the underlying Echo instance (for testing).
func (s *Server) Echo() *echo.Echo {
	return s.echo
}

// Start begins listening for HTTP requests.
func (s *Server) Start() error {
	return s.echo.Start(s.cfg.ListenAddr)
}

// Shutdown gracefully shuts down the server, stopping the background
// processors first (Stage-00 graceful pattern reused: caller supplies the
// timeout context). Buffered Sentry events get a bounded flush window.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.notifyProc != nil {
		s.notifyProc.Stop()
	}
	if s.alertProc != nil {
		s.alertProc.Stop()
	}
	observe.FlushOnShutdown()
	return s.echo.Shutdown(ctx)
}
