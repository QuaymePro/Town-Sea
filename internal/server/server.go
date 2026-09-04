// Package server sets up the Echo HTTP server with routes and middleware.
package server

import (
	"context"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/health"
)

// Server wraps the Echo instance and application state.
type Server struct {
	echo *echo.Echo
	cfg  *config.Config
}

// New creates a configured Server instance.
func New(cfg *config.Config) (*Server, error) {
	e := echo.New()
	e.HideBanner = true

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.Secure())

	// Health check routes
	e.GET("/healthz", health.Liveness)
	e.GET("/readyz", health.Readiness)

	// API v1 group
	v1 := e.Group("/api/v1")
	_ = v1 // Reserved for future API routes.

	return &Server{echo: e, cfg: cfg}, nil
}

// Start begins listening for HTTP requests.
func (s *Server) Start() error {
	return s.echo.Start(s.cfg.ListenAddr)
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.echo.Shutdown(ctx)
}
