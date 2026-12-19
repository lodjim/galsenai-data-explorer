// Command api runs the GalsenAI Data Explorer HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/config"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/health"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/httpapi"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/logging"
)

var (
	version = "dev"
	commit  = "unknown"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := logging.New(os.Stdout, cfg.LogLevel,
		"service", "galsenai-data-explorer-api",
		"env", string(cfg.Environment),
		"version", version,
		"commit", commit,
	)

	readiness := health.New(2 * time.Second)
	// GAL-6 registers a Postgres readiness check here once the database pool exists.

	handler := httpapi.NewRouter(httpapi.Options{
		Logger:         logger,
		Version:        version,
		Commit:         commit,
		AllowedOrigins: cfg.AllowedOrigins,
		Readiness:      readiness,
		StartedAt:      time.Now(),
		ForceHSTS:      cfg.Environment == config.EnvironmentProduction || cfg.Environment == config.EnvironmentStaging,
	})

	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           handler,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", cfg.HTTP.Addr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	case <-ctx.Done():
		logger.Info("shutdown signal received", "timeout", cfg.HTTP.ShutdownTimeout.String())
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	if err := <-serverErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}
	logger.Info("http server stopped")
	return nil
}
