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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/catalog"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/catalogsync"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/config"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/db"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/health"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/hfproxy"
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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	readiness := health.New(2 * time.Second)
	routerOpts := httpapi.Options{
		Logger:         logger,
		Version:        version,
		Commit:         commit,
		AllowedOrigins: cfg.AllowedOrigins,
		Readiness:      readiness,
		StartedAt:      time.Now(),
		ForceHSTS:      cfg.Environment == config.EnvironmentProduction || cfg.Environment == config.EnvironmentStaging,
	}

	var syncService *catalogsync.Service
	if cfg.DatabaseURL != "" {
		pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			return fmt.Errorf("create database pool: %w", err)
		}
		defer pool.Close()

		readiness.Register("postgres", pool.Ping)

		queries := db.New(pool)
		client, err := hf.NewClient(hf.Config{
			HubBaseURL:    cfg.HF.HubBaseURL,
			ServerBaseURL: cfg.HF.ServerBaseURL,
			Token:         cfg.HF.Token,
			Timeout:       cfg.HF.Timeout,
			Logger:        logger,
		})
		if err != nil {
			return fmt.Errorf("configure hugging face client: %w", err)
		}
		syncService, err = catalogsync.New(catalogsync.Config{
			Pool:     pool,
			Queries:  queries,
			Client:   client,
			Logger:   logger,
			Interval: cfg.Sync.Interval,
		})
		if err != nil {
			return fmt.Errorf("configure catalog sync: %w", err)
		}
		catalogService, err := catalog.New(catalog.Config{
			Queries:   queries,
			Logger:    logger,
			IPHashKey: cfg.IPHashKey,
		})
		if err != nil {
			return fmt.Errorf("configure catalog: %w", err)
		}
		if cfg.IPHashKey == "" {
			logger.Warn("IP_HASH_KEY is not set; download IP hashes use a random per-process key")
		}
		proxyService, err := hfproxy.New(hfproxy.Config{
			Upstream: client,
			Catalog:  hfproxy.DBCatalog{Queries: queries},
			Logger:   logger,
		})
		if err != nil {
			return fmt.Errorf("configure data proxy: %w", err)
		}
		routerOpts.Proxy = proxyService
		routerOpts.AdminSessions = httpapi.NewDBAdminSessionStore(queries)
		routerOpts.Sync = syncService
		routerOpts.Catalog = catalogService
	}

	handler := httpapi.NewRouter(routerOpts)

	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           handler,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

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
	if syncService != nil {
		waitCtx, cancelWait := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelWait()
		if err := syncService.Wait(waitCtx); err != nil {
			logger.Warn("active catalog sync did not finish before shutdown", "error", err)
		}
	}
	return nil
}
