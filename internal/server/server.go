// Package server sets up the Echo HTTP server with routes and middleware.
package server

import (
	"context"
	"database/sql"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/townandsea/townandsea/internal/auth"
	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/health"
	"github.com/townandsea/townandsea/internal/lead"
	"github.com/townandsea/townandsea/internal/property"
)

// Server wraps the Echo instance and application state.
type Server struct {
	echo *echo.Echo
	cfg  *config.Config
	db   *sql.DB
	q    *db.Queries
}

// New creates a configured Server instance. If db is nil, auth routes are still
// registered but will fail at request time — useful for tests that don't need DB.
func New(cfg *config.Config) (*Server, error) {
	return NewWithDB(cfg, nil)
}

// NewWithDB creates a server with an explicit sql.DB connection.
func NewWithDB(cfg *config.Config, sqlDB *sql.DB) (*Server, error) {
	e := echo.New()
	e.HideBanner = true

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.Secure())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:4321", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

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
		if err == nil {
			q = db.New(sqlDB)
		}
	}

	// API v1 group
	v1 := e.Group("/api/v1")

	if q != nil {
		ah := auth.NewHandler(q, cfg)

		// Session middleware applied globally to API routes (also to non-API for cookie refresh)
		v1.Use(auth.SessionMiddleware(q, cfg))

		// Public auth endpoints
		v1.POST("/auth/register", ah.Register)
		v1.POST("/auth/login", ah.Login)
		v1.POST("/auth/logout", ah.Logout)
		v1.GET("/auth/me", ah.Me)

		// Admin-only endpoints
		admin := v1.Group("/admin")
		admin.Use(auth.RequireRole("admin"))
		admin.POST("/users", ah.AdminCreateUser)

		// Stage-02: property aggregate
		ph := property.NewHandler(q, cfg)

		// Public reads (handler enforces draft/archived visibility)
		v1.GET("/properties", ph.List)
		v1.GET("/properties/mine", ph.Mine, auth.RequireAuth())
		v1.GET("/properties/:id", ph.Get)

		// Agent/admin writes (handler enforces ownership on update/delete)
		propWrite := v1.Group("/properties")
		propWrite.Use(auth.RequireRole("agent", "admin"))
		propWrite.POST("", ph.Create)
		propWrite.PUT("/:id", ph.Update)
		propWrite.DELETE("/:id", ph.Delete)

		// Stage-03: leads & inquiries
		lh := lead.NewHandler(q, cfg)

		// Public write-only submission (no auth; never readable back publicly)
		v1.POST("/inquiries", lh.CreateInquiry)
		v1.POST("/contact", lh.CreateContact)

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
	}

	return &Server{echo: e, cfg: cfg, db: sqlDB, q: q}, nil
}

// Echo returns the underlying Echo instance (for testing).
func (s *Server) Echo() *echo.Echo {
	return s.echo
}

// Start begins listening for HTTP requests.
func (s *Server) Start() error {
	return s.echo.Start(s.cfg.ListenAddr)
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.echo.Shutdown(ctx)
}
