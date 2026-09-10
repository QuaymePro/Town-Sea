package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/townandsea/townandsea/internal/config"
	"github.com/townandsea/townandsea/internal/server"
)

func main() {
	// Local convenience: load .env from the repo root so `go run
	// ./cmd/server` works in a fresh terminal with no manual exports.
	// Missing file is normal in production (real env vars) — INFO and
	// continue. Unparseable file warns and continues with OS env.
	if err := godotenv.Load(); err != nil {
		if os.IsNotExist(err) {
			slog.Info("no .env file found, relying on OS environment variables")
		} else {
			slog.Warn("could not parse .env file, relying on OS environment variables", "error", err.Error())
		}
	}

	// Load configuration from environment.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration: %v", err)
	}

	// Create and start server.
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("server init: %v", err)
	}

	// Graceful shutdown on signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("starting server", "addr", cfg.ListenAddr)
		if err := srv.Start(); err != nil {
			log.Fatalf("server: %v", err)
		}
	}()

	<-quit
	slog.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}

	slog.Info("server stopped")
}
