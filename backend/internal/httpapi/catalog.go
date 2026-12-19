package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/catalog"
)

const (
	catalogTimeout = 5 * time.Second
	// The catalog changes at most every sync (6h by default), so short shared
	// caching is safe and absorbs bursts.
	catalogCacheControl = "public, max-age=60, stale-while-revalidate=300"
)

// CatalogService is the public catalog read surface.
type CatalogService interface {
	List(ctx context.Context, q catalog.ListQuery) (catalog.Page, error)
	Facets(ctx context.Context) (catalog.Facets, error)
	Stats(ctx context.Context) (catalog.Stats, error)
	Detail(ctx context.Context, namespace, name string) (catalog.DatasetDetail, error)
	Download(ctx context.Context, namespace, name, file, clientIP string) (string, error)
}

type catalogHandlers struct {
	service CatalogService
}

func registerCatalogRoutes(r chi.Router, service CatalogService) {
	h := catalogHandlers{service: service}
	r.Get("/api/v1/datasets", h.list)
	r.Get("/api/v1/datasets/facets", h.facets)
	r.Get("/api/v1/stats", h.stats)
	r.Get("/api/v1/datasets/{namespace}/{name}", h.detail)
	r.Get("/api/v1/datasets/{namespace}/{name}/download", h.download)
}

func (h catalogHandlers) available(w http.ResponseWriter, r *http.Request) bool {
	if h.service == nil {
		w.Header().Set("Retry-After", "30")
		WriteError(w, r, http.StatusServiceUnavailable, "catalog_unavailable", "The catalog is not available right now. Try again shortly.", nil)
		return false
	}
	return true
}

func (h catalogHandlers) list(w http.ResponseWriter, r *http.Request) {
	if !h.available(w, r) {
		return
	}
	query, problems := catalog.ParseListQuery(r.URL.Query())
	if len(problems) > 0 {
		WriteError(w, r, http.StatusBadRequest, "invalid_query", "Some query parameters are invalid.", map[string]any{"fields": problems})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), catalogTimeout)
	defer cancel()
	page, err := h.service.List(ctx, query)
	if err != nil {
		writeCatalogError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", catalogCacheControl)
	WriteJSON(w, r, http.StatusOK, page)
}

func (h catalogHandlers) facets(w http.ResponseWriter, r *http.Request) {
	if !h.available(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), catalogTimeout)
	defer cancel()
	facets, err := h.service.Facets(ctx)
	if err != nil {
		writeCatalogError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", catalogCacheControl)
	WriteJSON(w, r, http.StatusOK, facets)
}

func (h catalogHandlers) stats(w http.ResponseWriter, r *http.Request) {
	if !h.available(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), catalogTimeout)
	defer cancel()
	stats, err := h.service.Stats(ctx)
	if err != nil {
		writeCatalogError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", catalogCacheControl)
	WriteJSON(w, r, http.StatusOK, stats)
}

func (h catalogHandlers) detail(w http.ResponseWriter, r *http.Request) {
	if !h.available(w, r) {
		return
	}
	namespace, name, ok := repoFromPath(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), catalogTimeout)
	defer cancel()
	detail, err := h.service.Detail(ctx, namespace, name)
	if errors.Is(err, catalog.ErrNotFound) {
		writeDatasetNotFound(w, r, namespace, name)
		return
	}
	if err != nil {
		writeCatalogError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", catalogCacheControl)
	WriteJSON(w, r, http.StatusOK, detail)
}

func (h catalogHandlers) download(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !h.available(w, r) {
		return
	}
	namespace, name, ok := repoFromPath(w, r)
	if !ok {
		return
	}
	file := r.URL.Query().Get("file")
	if strings.TrimSpace(file) == "" {
		WriteError(w, r, http.StatusBadRequest, "invalid_file", "The file query parameter is required.", map[string]any{"fields": map[string]string{"file": "is required"}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), catalogTimeout)
	defer cancel()
	target, err := h.service.Download(ctx, namespace, name, file, remoteIP(r))
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		writeDatasetNotFound(w, r, namespace, name)
	case errors.Is(err, catalog.ErrInvalidFile):
		WriteError(w, r, http.StatusBadRequest, "invalid_file", "The file is not part of this dataset.", map[string]any{"fields": map[string]string{"file": "must be a file listed for the dataset"}})
	case err != nil:
		writeCatalogError(w, r, err)
	case !strings.HasPrefix(target, catalog.HubBaseURL+"/datasets/"):
		// Defense in depth: targets are built from stored metadata only.
		writeCatalogError(w, r, errors.New("download target outside the Hugging Face hub: "+target))
	default:
		http.Redirect(w, r, target, http.StatusFound) //nolint:gosec // target is a Hub URL built from stored repo/file metadata (checked above)
	}
}

func repoFromPath(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	namespace := chi.URLParam(r, "namespace")
	name := chi.URLParam(r, "name")
	if !repoSegmentPattern.MatchString(namespace) || !repoSegmentPattern.MatchString(name) {
		WriteError(w, r, http.StatusBadRequest, "invalid_dataset", "The dataset identifier is invalid.", nil)
		return "", "", false
	}
	return namespace, name, true
}

func writeDatasetNotFound(w http.ResponseWriter, r *http.Request, namespace, name string) {
	WriteError(w, r, http.StatusNotFound, "dataset_not_found", "Dataset "+namespace+"/"+name+" was not found in the catalog.", nil)
}

func writeCatalogError(w http.ResponseWriter, r *http.Request, err error) {
	var connectErr *pgconn.ConnectError
	if errors.As(err, &connectErr) || errors.Is(err, context.DeadlineExceeded) {
		loggerFromContext(r.Context()).WarnContext(r.Context(), "catalog unavailable", "error", err)
		w.Header().Set("Retry-After", "30")
		WriteError(w, r, http.StatusServiceUnavailable, "catalog_unavailable", "The catalog is not available right now. Try again shortly.", nil)
		return
	}
	loggerFromContext(r.Context()).ErrorContext(r.Context(), "catalog request failed", "error", err)
	WriteError(w, r, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.", nil)
}
