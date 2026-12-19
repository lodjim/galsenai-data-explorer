// Package hfproxy serves Hugging Face datasets-server previews (splits, size,
// rows, filters, statistics, and row media) for catalog datasets. Requests are
// validated against catalog metadata, cached per Hub revision, deduplicated,
// protected by a circuit breaker, and normalized into the API contract.
package hfproxy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
)

// Bounds from the API contract.
const (
	MaxRowLength     = 100
	DefaultRowLength = 100
	MaxRowOffset     = 100_000_000
)

// Cache lifetimes. Rows embed signed media URLs, so they expire sooner than
// metadata.
const (
	metadataTTL = 10 * time.Minute
	rowsTTL     = 5 * time.Minute
	datasetTTL  = time.Minute
	mediaTTL    = 10 * time.Minute
)

const (
	defaultCacheEntries     = 2048
	defaultBreakerThreshold = 5
	defaultBreakerCooldown  = 30 * time.Second
	defaultUpstreamTimeout  = 25 * time.Second
	defaultRetryAfter       = 30 * time.Second
)

// Upstream is the datasets-server surface the proxy uses (hf.HTTPClient).
type Upstream interface {
	GetSplits(ctx context.Context, repo string) (hf.SplitsResponse, error)
	GetSize(ctx context.Context, repo string) (hf.SizeResponse, error)
	GetFirstRows(ctx context.Context, repo, config, split string) (hf.FirstRowsResponse, error)
	GetRows(ctx context.Context, repo, config, split string, offset, length int) (hf.RowsResponse, error)
	FilterRowsOrdered(ctx context.Context, repo, config, split, where, orderby string, offset, length int) (hf.RowsResponse, error)
	GetStatistics(ctx context.Context, repo, config, split string) (hf.StatisticsResponse, error)
}

// Config configures a Service.
type Config struct {
	Upstream Upstream
	Catalog  Catalog
	Logger   *slog.Logger
	// MediaClient fetches media assets. Defaults to a client that only dials
	// public addresses and only follows redirects to allowlisted hosts.
	MediaClient *http.Client
	// AllowMediaURL decides which asset URLs may be fetched. Defaults to
	// AllowedMediaURL (Hugging Face hosts over HTTPS only).
	AllowMediaURL    func(*url.URL) bool
	CacheEntries     int
	BreakerThreshold int
	BreakerCooldown  time.Duration
	UpstreamTimeout  time.Duration
	Now              func() time.Time
}

// Service implements the data proxy.
type Service struct {
	upstream        Upstream
	catalog         Catalog
	logger          *slog.Logger
	mediaClient     *http.Client
	allowMedia      func(*url.URL) bool
	cache           *ttlCache // upstream responses
	datasets        *ttlCache // catalog lookups
	media           *ttlCache // media sources seen in rows
	breaker         *breaker
	upstreamTimeout time.Duration
}

// New validates cfg and returns a Service.
func New(cfg Config) (*Service, error) {
	if cfg.Upstream == nil || cfg.Catalog == nil {
		return nil, errors.New("hfproxy: upstream and catalog are required")
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	entries := cfg.CacheEntries
	if entries <= 0 {
		entries = defaultCacheEntries
	}
	threshold := cfg.BreakerThreshold
	if threshold <= 0 {
		threshold = defaultBreakerThreshold
	}
	cooldown := cfg.BreakerCooldown
	if cooldown <= 0 {
		cooldown = defaultBreakerCooldown
	}
	timeout := cfg.UpstreamTimeout
	if timeout <= 0 {
		timeout = defaultUpstreamTimeout
	}
	allow := cfg.AllowMediaURL
	if allow == nil {
		allow = AllowedMediaURL
	}
	mediaClient := cfg.MediaClient
	if mediaClient == nil {
		mediaClient = newMediaClient(allow)
	}
	return &Service{
		upstream:        cfg.Upstream,
		catalog:         cfg.Catalog,
		logger:          logger,
		mediaClient:     mediaClient,
		allowMedia:      allow,
		cache:           newTTLCache(entries, now),
		datasets:        newTTLCache(512, now),
		media:           newTTLCache(entries*8, now),
		breaker:         newBreaker(threshold, cooldown, now),
		upstreamTimeout: timeout,
	}, nil
}

// Error is a proxy failure that maps directly onto an API error response.
type Error struct {
	Status     int
	Code       string
	Message    string
	RetryAfter time.Duration
	Fields     map[string]string
	Err        error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.Err }

func invalidParam(field, message string) *Error {
	return &Error{
		Status:  http.StatusBadRequest,
		Code:    "invalid_query",
		Message: "Some query parameters are invalid.",
		Fields:  map[string]string{field: message},
	}
}

// RowWindow is a validated offset/length pair.
type RowWindow struct {
	Offset int
	Length int
}

// ParseRowWindow validates the offset and length query parameters.
func ParseRowWindow(values url.Values) (RowWindow, *Error) {
	window := RowWindow{Offset: 0, Length: DefaultRowLength}
	if raw := values.Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil || offset < 0 || offset > MaxRowOffset {
			return window, invalidParam("offset", fmt.Sprintf("must be an integer between 0 and %d", MaxRowOffset))
		}
		window.Offset = offset
	}
	if raw := values.Get("length"); raw != "" {
		length, err := strconv.Atoi(raw)
		if err != nil || length < 1 || length > MaxRowLength {
			return window, invalidParam("length", fmt.Sprintf("must be an integer between 1 and %d", MaxRowLength))
		}
		window.Length = length
	}
	return window, nil
}

// dataset resolves a catalog dataset through a short-lived cache.
func (s *Service) dataset(ctx context.Context, namespace, name string) (Dataset, error) {
	value, _, err := s.datasets.do(namespace+"/"+name, datasetTTL, func() (any, error) {
		return s.catalog.LookupDataset(ctx, namespace, name)
	})
	if errors.Is(err, ErrDatasetNotFound) {
		return Dataset{}, &Error{
			Status:  http.StatusNotFound,
			Code:    "dataset_not_found",
			Message: "Dataset " + namespace + "/" + name + " was not found in the catalog.",
		}
	}
	if err != nil {
		return Dataset{}, &Error{
			Status:     http.StatusServiceUnavailable,
			Code:       "catalog_unavailable",
			Message:    "The catalog is not available right now. Try again shortly.",
			RetryAfter: defaultRetryAfter,
			Err:        err,
		}
	}
	return value.(Dataset), nil
}

func (s *Service) cacheKey(ds Dataset, parts ...string) string {
	revision := ds.Revision
	if revision == "" {
		revision = "main"
	}
	return strings.Join(append([]string{ds.Repo(), revision}, parts...), "\x1f")
}

// fetch runs load through the cache, singleflight, and circuit breaker, and
// logs the cache status, latency, and running hit ratio.
func (s *Service) fetch(ctx context.Context, op, key string, ttl time.Duration, load func(context.Context) (any, error)) (any, error) {
	start := time.Now()
	value, status, err := s.cache.do(op+"\x1f"+key, ttl, func() (any, error) {
		if ok, wait := s.breaker.allow(); !ok {
			return nil, &Error{
				Status:     http.StatusServiceUnavailable,
				Code:       "upstream_unavailable",
				Message:    "Hugging Face previews are unavailable right now. Try again shortly.",
				RetryAfter: wait,
			}
		}
		// Detach from the caller so one cancelled request does not fail the
		// others sharing this singleflight call.
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.upstreamTimeout)
		defer cancel()
		value, err := load(loadCtx)
		s.breaker.record(isOutage(err))
		return value, err
	})
	s.logger.InfoContext(ctx, "hf proxy request",
		slog.String("op", op),
		slog.String("cache", string(status)),
		slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
		slog.Float64("cache_hit_ratio", s.cache.hitRatio()),
		slog.Bool("ok", err == nil),
	)
	if err != nil {
		return nil, s.upstreamError(ctx, op, err)
	}
	return value, nil
}

// isOutage reports whether err means Hugging Face itself is failing.
func isOutage(err error) bool {
	var hfErr *hf.Error
	if !errors.As(err, &hfErr) {
		return false
	}
	switch hfErr.Kind {
	case hf.KindTimeout, hf.KindTransport:
		return true
	case hf.KindServer:
		return hfErr.StatusCode != http.StatusNotImplemented
	default:
		return false
	}
}

// upstreamError maps Hugging Face failures onto the API error envelope.
// Upstream messages are already redacted and truncated by the hf client.
func (s *Service) upstreamError(ctx context.Context, op string, err error) error {
	var proxyErr *Error
	if errors.As(err, &proxyErr) {
		return proxyErr
	}
	var hfErr *hf.Error
	if !errors.As(err, &hfErr) {
		s.logger.ErrorContext(ctx, "hf proxy failed", slog.String("op", op), slog.Any("error", err))
		return &Error{Status: http.StatusBadGateway, Code: "upstream_invalid", Message: "Hugging Face returned an unexpected response.", Err: err}
	}
	s.logger.WarnContext(ctx, "hf proxy upstream error", slog.String("op", op), slog.String("kind", string(hfErr.Kind)), slog.Int("status", hfErr.StatusCode), slog.String("message", hfErr.Message))
	switch hfErr.Kind {
	case hf.KindNotFound:
		return &Error{Status: http.StatusNotFound, Code: "preview_not_found", Message: "Hugging Face has no preview for this dataset, config, or split.", Err: err}
	case hf.KindRateLimited:
		wait := hfErr.RetryAfter
		if wait <= 0 {
			wait = defaultRetryAfter
		}
		return &Error{Status: http.StatusTooManyRequests, Code: "upstream_rate_limited", Message: "Hugging Face is rate limiting previews. Try again shortly.", RetryAfter: wait, Err: err}
	case hf.KindInvalidArgument:
		return &Error{Status: http.StatusUnprocessableEntity, Code: "upstream_rejected", Message: "Hugging Face rejected the request: " + hfErr.Message, Err: err}
	case hf.KindUnauthorized, hf.KindForbidden:
		return &Error{Status: http.StatusBadGateway, Code: "upstream_forbidden", Message: "Hugging Face refused access to this dataset's preview.", Err: err}
	case hf.KindServer:
		if hfErr.StatusCode == http.StatusNotImplemented {
			return &Error{Status: http.StatusBadGateway, Code: "preview_unsupported", Message: "Hugging Face cannot preview rows for this dataset.", Err: err}
		}
		fallthrough
	case hf.KindTimeout, hf.KindTransport:
		return &Error{Status: http.StatusServiceUnavailable, Code: "upstream_unavailable", Message: "Hugging Face previews are unavailable right now. Try again shortly.", RetryAfter: defaultRetryAfter, Err: err}
	default:
		return &Error{Status: http.StatusBadGateway, Code: "upstream_invalid", Message: "Hugging Face returned an unexpected response.", Err: err}
	}
}

// knownSplits returns config -> splits from the catalog, or from the
// datasets-server when sync recorded none.
func (s *Service) knownSplits(ctx context.Context, ds Dataset) (map[string][]string, error) {
	known := map[string][]string{}
	for _, cfg := range ds.Configs {
		for _, split := range cfg.Splits {
			known[cfg.Name] = append(known[cfg.Name], split.Name)
		}
		if _, ok := known[cfg.Name]; !ok {
			known[cfg.Name] = nil
		}
	}
	hasSplits := false
	for _, splits := range known {
		hasSplits = hasSplits || len(splits) > 0
	}
	if hasSplits {
		return known, nil
	}
	upstream, err := s.upstreamSplits(ctx, ds)
	if err != nil {
		return nil, err
	}
	known = map[string][]string{}
	for _, ref := range upstream.Splits {
		known[ref.Config] = append(known[ref.Config], ref.Split)
	}
	return known, nil
}

func (s *Service) upstreamSplits(ctx context.Context, ds Dataset) (hf.SplitsResponse, error) {
	value, err := s.fetch(ctx, "splits", s.cacheKey(ds), metadataTTL, func(ctx context.Context) (any, error) {
		return s.upstream.GetSplits(ctx, ds.Repo())
	})
	if err != nil {
		return hf.SplitsResponse{}, err
	}
	return value.(hf.SplitsResponse), nil
}

// resolve looks up the dataset and checks config/split against known values.
func (s *Service) resolve(ctx context.Context, namespace, name, config, split string) (Dataset, error) {
	if config == "" || len(config) > 100 {
		return Dataset{}, invalidParam("config", "is required and must be at most 100 characters")
	}
	if split == "" || len(split) > 100 {
		return Dataset{}, invalidParam("split", "is required and must be at most 100 characters")
	}
	ds, err := s.dataset(ctx, namespace, name)
	if err != nil {
		return Dataset{}, err
	}
	known, err := s.knownSplits(ctx, ds)
	if err != nil {
		return Dataset{}, err
	}
	splits, ok := known[config]
	if !ok {
		return Dataset{}, invalidParam("config", "must be a config of this dataset")
	}
	for _, candidate := range splits {
		if candidate == split {
			return ds, nil
		}
	}
	return Dataset{}, invalidParam("split", "must be a split of the "+config+" config")
}

// Splits lists configs and splits with row counts.
func (s *Service) Splits(ctx context.Context, namespace, name string) (SplitsResponse, error) {
	ds, err := s.dataset(ctx, namespace, name)
	if err != nil {
		return SplitsResponse{}, err
	}
	out := SplitsResponse{Dataset: ds.Repo(), Configs: []ConfigSplits{}}
	stored := map[string]map[string]StoredSplit{}
	for _, cfg := range ds.Configs {
		stored[cfg.Name] = map[string]StoredSplit{}
		for _, split := range cfg.Splits {
			stored[cfg.Name][split.Name] = split
		}
	}
	upstream, err := s.upstreamSplits(ctx, ds)
	if err != nil {
		// Fall back to catalog metadata when it is complete enough to answer.
		if len(ds.Configs) == 0 {
			return SplitsResponse{}, err
		}
		for _, cfg := range ds.Configs {
			entry := ConfigSplits{Config: cfg.Name, Splits: []SplitInfo{}}
			for _, split := range cfg.Splits {
				entry.Splits = append(entry.Splits, SplitInfo{Split: split.Name, NumExamples: split.NumExamples, NumBytes: split.NumBytes})
			}
			out.Configs = append(out.Configs, entry)
		}
		return out, nil
	}
	index := map[string]int{}
	for _, ref := range upstream.Splits {
		position, ok := index[ref.Config]
		if !ok {
			position = len(out.Configs)
			index[ref.Config] = position
			out.Configs = append(out.Configs, ConfigSplits{Config: ref.Config, Splits: []SplitInfo{}})
		}
		info := SplitInfo{Split: ref.Split}
		if known, ok := stored[ref.Config][ref.Split]; ok {
			info.NumExamples, info.NumBytes = known.NumExamples, known.NumBytes
		}
		out.Configs[position].Splits = append(out.Configs[position].Splits, info)
	}
	return out, nil
}

// Size returns size estimates by config and split.
func (s *Service) Size(ctx context.Context, namespace, name string) (SizeResponse, error) {
	ds, err := s.dataset(ctx, namespace, name)
	if err != nil {
		return SizeResponse{}, err
	}
	value, err := s.fetch(ctx, "size", s.cacheKey(ds), metadataTTL, func(ctx context.Context) (any, error) {
		upstream, loadErr := s.upstream.GetSize(ctx, ds.Repo())
		if loadErr != nil {
			return nil, loadErr
		}
		return normalizeSize(ds.Repo(), upstream), nil
	})
	if err != nil {
		return SizeResponse{}, err
	}
	return value.(SizeResponse), nil
}

// FirstRows returns the first rows of a split.
func (s *Service) FirstRows(ctx context.Context, namespace, name, config, split string) (FirstRowsResponse, error) {
	ds, err := s.resolve(ctx, namespace, name, config, split)
	if err != nil {
		return FirstRowsResponse{}, err
	}
	value, err := s.fetch(ctx, "first_rows", s.cacheKey(ds, config, split), rowsTTL, func(ctx context.Context) (any, error) {
		upstream, loadErr := s.upstream.GetFirstRows(ctx, ds.Repo(), config, split)
		if loadErr != nil {
			return nil, loadErr
		}
		features := normalizeFeatures(upstream.Features)
		rc := rowContext{namespace: ds.Namespace, name: ds.Name, config: config, split: split}
		return FirstRowsResponse{
			Dataset:  ds.Repo(),
			Config:   config,
			Split:    split,
			Features: features,
			Rows:     normalizeRows(rc, features, upstream.Rows, s.rememberMedia(ds, config, split)),
			Partial:  upstream.Truncated,
		}, nil
	})
	if err != nil {
		return FirstRowsResponse{}, err
	}
	return value.(FirstRowsResponse), nil
}

// Rows returns a bounded page of rows.
func (s *Service) Rows(ctx context.Context, namespace, name, config, split string, window RowWindow) (RowsResponse, error) {
	ds, err := s.resolve(ctx, namespace, name, config, split)
	if err != nil {
		return RowsResponse{}, err
	}
	return s.rows(ctx, ds, config, split, window)
}

func (s *Service) rowsKey(ds Dataset, config, split string, window RowWindow) string {
	return s.cacheKey(ds, config, split, strconv.Itoa(window.Offset), strconv.Itoa(window.Length))
}

func (s *Service) rows(ctx context.Context, ds Dataset, config, split string, window RowWindow) (RowsResponse, error) {
	value, err := s.fetch(ctx, "rows", s.rowsKey(ds, config, split, window), rowsTTL, func(ctx context.Context) (any, error) {
		upstream, err := s.upstream.GetRows(ctx, ds.Repo(), config, split, window.Offset, window.Length)
		if err != nil {
			return nil, err
		}
		return s.rowsResponse(ds, config, split, window, upstream, "", ""), nil
	})
	if err != nil {
		return RowsResponse{}, err
	}
	return value.(RowsResponse), nil
}

func (s *Service) rowsResponse(ds Dataset, config, split string, window RowWindow, upstream hf.RowsResponse, where, orderby string) RowsResponse {
	features := normalizeFeatures(upstream.Features)
	rc := rowContext{namespace: ds.Namespace, name: ds.Name, config: config, split: split}
	sources := map[string]mediaSource{}
	remember := s.rememberMedia(ds, config, split)
	rows := normalizeRows(rc, features, upstream.Rows, func(rowIdx int64, column string, src mediaSource) {
		sources[strconv.FormatInt(rowIdx, 10)+"\x1f"+column] = src
		remember(rowIdx, column, src)
	})
	out := RowsResponse{
		Dataset:  ds.Repo(),
		Config:   config,
		Split:    split,
		Features: features,
		Rows:     rows,
		Offset:   int64(window.Offset),
		Length:   window.Length,
		sources:  sources,
	}
	if upstream.NumRowsTotal > 0 || len(upstream.Rows) == 0 {
		total := upstream.NumRowsTotal
		out.TotalRows = &total
	}
	if where != "" {
		out.Where = &where
	}
	if orderby != "" {
		out.OrderBy = &orderby
	}
	return out
}

// Filter returns rows matching a validated where clause and/or ordering.
func (s *Service) Filter(ctx context.Context, namespace, name, config, split, where, orderby string, window RowWindow) (RowsResponse, error) {
	ds, err := s.resolve(ctx, namespace, name, config, split)
	if err != nil {
		return RowsResponse{}, err
	}
	if strings.TrimSpace(where) == "" && strings.TrimSpace(orderby) == "" {
		return s.rows(ctx, ds, config, split, window)
	}
	// The grammar is checked against the split's real columns, taken from a
	// one-row page (cheap, and cached like any other page).
	sample, err := s.rows(ctx, ds, config, split, RowWindow{Offset: 0, Length: 1})
	if err != nil {
		return RowsResponse{}, err
	}
	columns := filterColumns(sample.Features)
	canonicalWhere, err := ParseWhere(where, columns)
	if err != nil {
		return RowsResponse{}, grammarError(err)
	}
	canonicalOrder, err := ParseOrderBy(orderby, columns)
	if err != nil {
		return RowsResponse{}, grammarError(err)
	}
	key := s.cacheKey(ds, config, split, canonicalWhere, canonicalOrder, strconv.Itoa(window.Offset), strconv.Itoa(window.Length))
	value, err := s.fetch(ctx, "filter", key, rowsTTL, func(ctx context.Context) (any, error) {
		upstream, loadErr := s.upstream.FilterRowsOrdered(ctx, ds.Repo(), config, split, canonicalWhere, canonicalOrder, window.Offset, window.Length)
		if loadErr != nil {
			return nil, loadErr
		}
		return s.rowsResponse(ds, config, split, window, upstream, canonicalWhere, canonicalOrder), nil
	})
	if err != nil {
		return RowsResponse{}, err
	}
	return value.(RowsResponse), nil
}

func grammarError(err error) error {
	var whereErr *WhereError
	if errors.As(err, &whereErr) {
		return &Error{
			Status:  http.StatusBadRequest,
			Code:    "invalid_filter",
			Message: "The filter is not valid: " + whereErr.Message + ".",
			Fields:  map[string]string{whereErr.Field: whereErr.Message},
		}
	}
	return err
}

// Statistics returns normalized column statistics.
func (s *Service) Statistics(ctx context.Context, namespace, name, config, split string) (StatisticsResponse, error) {
	ds, err := s.resolve(ctx, namespace, name, config, split)
	if err != nil {
		return StatisticsResponse{}, err
	}
	value, err := s.fetch(ctx, "statistics", s.cacheKey(ds, config, split), metadataTTL, func(ctx context.Context) (any, error) {
		upstream, loadErr := s.upstream.GetStatistics(ctx, ds.Repo(), config, split)
		if loadErr != nil {
			return nil, loadErr
		}
		return normalizeStatistics(ds.Repo(), config, split, upstream), nil
	})
	if err != nil {
		return StatisticsResponse{}, err
	}
	return value.(StatisticsResponse), nil
}

func mediaKey(ds Dataset, config, split string, rowIdx int64, column string) string {
	revision := ds.Revision
	if revision == "" {
		revision = "main"
	}
	return strings.Join([]string{ds.Repo(), revision, config, split, strconv.FormatInt(rowIdx, 10), column}, "\x1f")
}

func (s *Service) rememberMedia(ds Dataset, config, split string) func(int64, string, mediaSource) {
	return func(rowIdx int64, column string, src mediaSource) {
		s.media.put(mediaKey(ds, config, split, rowIdx, column), src, mediaTTL)
	}
}
