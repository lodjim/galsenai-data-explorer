// Command worker runs the scheduled GalsenAI Hugging Face catalog sync.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/catalogsync"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/config"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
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
	cfg, err := config.LoadWorker()
	if err != nil {
		return err
	}

	logger := logging.New(os.Stdout, cfg.LogLevel,
		"service", "galsenai-data-explorer-worker",
		"env", string(cfg.Environment),
		"version", version,
		"commit", commit,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, 15*time.Second)
	err = pool.Ping(pingCtx)
	cancelPing()
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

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

	service, err := catalogsync.New(catalogsync.Config{
		Pool:     pool,
		Client:   client,
		Logger:   logger,
		Interval: cfg.Sync.Interval,
	})
	if err != nil {
		return fmt.Errorf("configure catalog sync: %w", err)
	}

	logger.Info("catalog sync worker started",
		"interval", cfg.Sync.Interval.String(),
		"run_on_start", cfg.Sync.RunOnStart,
		"author", "galsenai",
	)

	err = catalogsync.Schedule(ctx, service, cfg.Sync.Interval, cfg.Sync.RunOnStart, logger)
	if err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("catalog sync schedule: %w", err)
	}

	logger.Info("shutdown signal received, waiting for active syncs")
	waitCtx, cancelWait := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelWait()
	if err := service.Wait(waitCtx); err != nil {
		logger.Warn("active catalog sync did not finish before shutdown", "error", err)
	}
	logger.Info("catalog sync worker stopped")
	return nil
}
