// Package httpapi wires the API router, middleware, and JSON response helpers.
package httpapi

import (
	"context"
	"log/slog"
	"math"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/health"
)

const serviceName = "galsenai-data-explorer-api"

// Options configures the API router.
type Options struct {
	Logger         *slog.Logger
	Version        string
	Commit         string
	AllowedOrigins []string
	Readiness      *health.Checker
	StartedAt      time.Time
	ForceHSTS      bool
	// AdminSessions authenticates admin routes from the opaque session cookie.
	AdminSessions AdminSessionStore
	// Sync backs the admin catalog sync trigger, status, and history routes.
	Sync SyncService
	// Catalog backs the public catalog routes; when nil they return 503.
	Catalog CatalogService
	// Proxy backs the datasets-server preview routes; when nil they return 503.
	Proxy DataProxy
	// Mount exposes the router before it is returned, used by tests and by feature modules
	// that register additional routes.
	Mount func(r chi.Router)
}

type api struct {
	version   string
	commit    string
	readiness *health.Checker
	startedAt time.Time
	sync      SyncService
}

type healthResponse struct {
	Status        string  `json:"status"`
	Service       string  `json:"service"`
	Version       string  `json:"version"`
	Commit        string  `json:"commit"`
	UptimeSeconds float64 `json:"uptime_seconds"`
}

type readinessResponse struct {
	Status string                   `json:"status"`
	Checks map[string]health.Result `json:"checks"`
}

// NewRouter builds the fully wrapped HTTP handler.
func NewRouter(opts Options) http.Handler {
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	readiness := opts.Readiness
	if readiness == nil {
		readiness = health.New(2 * time.Second)
	}
	startedAt := opts.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now()
	}
	version := opts.Version
	if version == "" {
		version = "dev"
	}
	commit := opts.Commit
	if commit == "" {
		commit = "unknown"
	}

	a := &api{
		version:   version,
		commit:    commit,
		readiness: readiness,
		startedAt: startedAt,
		sync:      opts.Sync,
	}

	r := chi.NewRouter()
	r.Use(requestIDMiddleware)
	r.Use(requestLoggerMiddleware(logger))
	r.Use(recovererMiddleware(logger))
	r.Use(securityHeadersMiddleware(opts.ForceHSTS))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   opts.AllowedOrigins,
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowedHeaders:   []string{"Accept", "Content-Type", "X-CSRF-Token", "X-Request-ID"},
		ExposedHeaders:   []string{headerRequestID, "Retry-After"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, r, http.StatusNotFound, "not_found", "The requested resource was not found.", nil)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "The request method is not allowed for this resource.", nil)
	})

	r.Get("/healthz", a.handleHealth)
	r.Get("/readyz", a.handleReadiness)

	registerCatalogRoutes(r, opts.Catalog)
	registerProxyRoutes(r, opts.Proxy)

	adminAuth := adminAuthMiddleware(opts.AdminSessions, opts.AllowedOrigins)
	r.With(adminAuth).Post("/api/v1/admin/sync", a.handleTriggerSync)
	r.With(adminAuth).Get("/api/v1/admin/sync/status", a.handleSyncStatus)
	r.With(adminAuth).Get("/api/v1/admin/sync/runs", a.handleListSyncRuns)
	r.With(adminAuth).Post("/api/v1/admin/datasets/{namespace}/{name}/resync", a.handleResyncDataset)

	if opts.Mount != nil {
		opts.Mount(r)
	}
	return r
}

func (a *api) handleHealth(w http.ResponseWriter, r *http.Request) {
	uptime := math.Round(time.Since(a.startedAt).Seconds()*1000) / 1000
	if uptime < 0 {
		uptime = 0
	}
	WriteJSON(w, r, http.StatusOK, healthResponse{
		Status:        "ok",
		Service:       serviceName,
		Version:       a.version,
		Commit:        a.commit,
		UptimeSeconds: uptime,
	})
}

func (a *api) handleReadiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	ready, checks := a.readiness.Run(ctx)
	status := http.StatusOK
	label := "ready"
	if !ready {
		status = http.StatusServiceUnavailable
		label = "not_ready"
	}
	WriteJSON(w, r, status, readinessResponse{Status: label, Checks: checks})
}
