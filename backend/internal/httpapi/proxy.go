package httpapi

import (
	"context"
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/hfproxy"
)

const (
	proxyTimeout = 30 * time.Second
	// Previews change only when the Hub revision changes, and the server-side
	// cache already keys on it; browsers may reuse a page briefly.
	proxyCacheControl = "public, max-age=60, stale-while-revalidate=300"
	mediaCacheControl = "public, max-age=3600"
	mediaWriteTimeout = 10 * time.Minute
)

// DataProxy is the datasets-server preview surface (hfproxy.Service).
type DataProxy interface {
	Splits(ctx context.Context, namespace, name string) (hfproxy.SplitsResponse, error)
	Size(ctx context.Context, namespace, name string) (hfproxy.SizeResponse, error)
	FirstRows(ctx context.Context, namespace, name, config, split string) (hfproxy.FirstRowsResponse, error)
	Rows(ctx context.Context, namespace, name, config, split string, window hfproxy.RowWindow) (hfproxy.RowsResponse, error)
	Filter(ctx context.Context, namespace, name, config, split, where, orderby string, window hfproxy.RowWindow) (hfproxy.RowsResponse, error)
	Statistics(ctx context.Context, namespace, name, config, split string) (hfproxy.StatisticsResponse, error)
	Media(ctx context.Context, namespace, name, config, split string, rowIdx int64, column, rangeHeader string) (*hfproxy.MediaStream, error)
}

type proxyHandlers struct {
	proxy DataProxy
}

func registerProxyRoutes(r chi.Router, proxy DataProxy) {
	h := proxyHandlers{proxy: proxy}
	r.Get("/api/v1/datasets/{namespace}/{name}/splits", h.splits)
	r.Get("/api/v1/datasets/{namespace}/{name}/size", h.size)
	r.Get("/api/v1/datasets/{namespace}/{name}/first-rows", h.firstRows)
	r.Get("/api/v1/datasets/{namespace}/{name}/rows", h.rows)
	r.Get("/api/v1/datasets/{namespace}/{name}/filter", h.filter)
	r.Get("/api/v1/datasets/{namespace}/{name}/statistics", h.statistics)
	r.Get("/api/v1/datasets/{namespace}/{name}/media", h.media)
}

// prepare checks availability and the repo path, and returns a bounded context.
func (h proxyHandlers) prepare(w http.ResponseWriter, r *http.Request) (context.Context, context.CancelFunc, string, string, bool) {
	if h.proxy == nil {
		w.Header().Set("Retry-After", "30")
		WriteError(w, r, http.StatusServiceUnavailable, "upstream_unavailable", "Dataset previews are not available right now. Try again shortly.", nil)
		return nil, nil, "", "", false
	}
	namespace, name, ok := repoFromPath(w, r)
	if !ok {
		return nil, nil, "", "", false
	}
	ctx, cancel := context.WithTimeout(r.Context(), proxyTimeout)
	return ctx, cancel, namespace, name, true
}

func (h proxyHandlers) splits(w http.ResponseWriter, r *http.Request) {
	ctx, cancel, namespace, name, ok := h.prepare(w, r)
	if !ok {
		return
	}
	defer cancel()
	out, err := h.proxy.Splits(ctx, namespace, name)
	writeProxyResult(w, r, out, err)
}

func (h proxyHandlers) size(w http.ResponseWriter, r *http.Request) {
	ctx, cancel, namespace, name, ok := h.prepare(w, r)
	if !ok {
		return
	}
	defer cancel()
	out, err := h.proxy.Size(ctx, namespace, name)
	writeProxyResult(w, r, out, err)
}

func (h proxyHandlers) firstRows(w http.ResponseWriter, r *http.Request) {
	ctx, cancel, namespace, name, ok := h.prepare(w, r)
	if !ok {
		return
	}
	defer cancel()
	query := r.URL.Query()
	out, err := h.proxy.FirstRows(ctx, namespace, name, query.Get("config"), query.Get("split"))
	writeProxyResult(w, r, out, err)
}

func (h proxyHandlers) rows(w http.ResponseWriter, r *http.Request) {
	ctx, cancel, namespace, name, ok := h.prepare(w, r)
	if !ok {
		return
	}
	defer cancel()
	query := r.URL.Query()
	window, problem := hfproxy.ParseRowWindow(query)
	if problem != nil {
		writeProxyError(w, r, problem)
		return
	}
	out, err := h.proxy.Rows(ctx, namespace, name, query.Get("config"), query.Get("split"), window)
	writeProxyResult(w, r, out, err)
}

func (h proxyHandlers) filter(w http.ResponseWriter, r *http.Request) {
	ctx, cancel, namespace, name, ok := h.prepare(w, r)
	if !ok {
		return
	}
	defer cancel()
	query := r.URL.Query()
	window, problem := hfproxy.ParseRowWindow(query)
	if problem != nil {
		writeProxyError(w, r, problem)
		return
	}
	out, err := h.proxy.Filter(ctx, namespace, name, query.Get("config"), query.Get("split"), query.Get("where"), query.Get("orderby"), window)
	writeProxyResult(w, r, out, err)
}

func (h proxyHandlers) statistics(w http.ResponseWriter, r *http.Request) {
	ctx, cancel, namespace, name, ok := h.prepare(w, r)
	if !ok {
		return
	}
	defer cancel()
	query := r.URL.Query()
	out, err := h.proxy.Statistics(ctx, namespace, name, query.Get("config"), query.Get("split"))
	writeProxyResult(w, r, out, err)
}

func (h proxyHandlers) media(w http.ResponseWriter, r *http.Request) {
	if h.proxy == nil {
		w.Header().Set("Retry-After", "30")
		WriteError(w, r, http.StatusServiceUnavailable, "upstream_unavailable", "Dataset previews are not available right now. Try again shortly.", nil)
		return
	}
	namespace, name, ok := repoFromPath(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	rowIdx, err := strconv.ParseInt(query.Get("row_idx"), 10, 64)
	if err != nil || rowIdx < 0 || rowIdx > math.MaxInt32 {
		WriteError(w, r, http.StatusBadRequest, "invalid_query", "Some query parameters are invalid.", map[string]any{"fields": map[string]string{"row_idx": "must be a non-negative integer"}})
		return
	}
	// No overall timeout: the stream lasts as long as the client reads it, and
	// the media client bounds connection and header wait times.
	stream, err := h.proxy.Media(r.Context(), namespace, name, query.Get("config"), query.Get("split"), rowIdx, query.Get("column"), r.Header.Get("Range"))
	if err != nil {
		writeProxyError(w, r, err)
		return
	}
	defer func() { _ = stream.Body.Close() }()

	header := w.Header()
	header.Set("Content-Type", stream.ContentType)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	header.Set("Cache-Control", mediaCacheControl)
	disposition := "inline"
	if query.Get("download") == "1" {
		disposition = "attachment"
	}
	header.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": stream.Filename}))
	for key, value := range map[string]string{
		"Content-Length": stream.ContentLength,
		"Content-Range":  stream.ContentRange,
		"Accept-Ranges":  stream.AcceptRanges,
		"ETag":           stream.ETag,
		"Last-Modified":  stream.LastModified,
	} {
		if value != "" {
			header.Set(key, value)
		}
	}
	// The server-wide write timeout suits JSON; a large clip on a slow phone
	// needs longer.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(mediaWriteTimeout))
	w.WriteHeader(stream.Status)
	if _, err := io.Copy(w, stream.Body); err != nil && !errors.Is(err, context.Canceled) {
		loggerFromContext(r.Context()).DebugContext(r.Context(), "media stream ended early", "error", err)
	}
}

func writeProxyResult(w http.ResponseWriter, r *http.Request, payload any, err error) {
	if err != nil {
		writeProxyError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", proxyCacheControl)
	WriteJSON(w, r, http.StatusOK, payload)
}

func writeProxyError(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Cache-Control", "no-store")
	var proxyErr *hfproxy.Error
	if !errors.As(err, &proxyErr) {
		loggerFromContext(r.Context()).ErrorContext(r.Context(), "data proxy request failed", "error", err)
		WriteError(w, r, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.", nil)
		return
	}
	if proxyErr.RetryAfter > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(proxyErr.RetryAfter.Seconds()))))
	}
	var details any
	if len(proxyErr.Fields) > 0 {
		details = map[string]any{"fields": proxyErr.Fields}
	}
	WriteError(w, r, proxyErr.Status, proxyErr.Code, proxyErr.Message, details)
}
