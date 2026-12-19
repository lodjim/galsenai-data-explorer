package hf

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Default Hugging Face endpoints and client policy values.
const (
	DefaultHubBaseURL        = "https://huggingface.co"
	DefaultServerBaseURL     = "https://datasets-server.huggingface.co"
	DefaultTimeout           = 10 * time.Second
	DefaultMaxAttempts       = 3
	DefaultBaseRetryDelay    = 250 * time.Millisecond
	DefaultMaxRetryDelay     = 5 * time.Second
	DefaultMaxRetryAfter     = 30 * time.Second
	maxResponseBytes         = 32 << 20
	maxErrorBodyBytes        = 4 << 10
	maxErrorMessageRunes     = 300
	maxCacheEntries          = 512
	defaultUserAgent         = "galsenai-data-explorer/1.0 (+https://github.com/lodjim/galsenai-data-explorer)"
	authorPattern            = `^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$`
	repositoryPattern        = `^[A-Za-z0-9][A-Za-z0-9._-]{0,95}/[A-Za-z0-9][A-Za-z0-9._-]{0,95}$`
	redactedTokenReplacement = "[REDACTED]"
)

var (
	authorRegexp     = regexp.MustCompile(authorPattern)
	repositoryRegexp = regexp.MustCompile(repositoryPattern)
)

// Client is the Hugging Face API surface consumed by catalog sync and proxy
// features. Concrete implementations are safe for concurrent use.
type Client interface {
	ListOrgDatasets(ctx context.Context, author string) ([]Dataset, error)
	GetDataset(ctx context.Context, repo string) (Dataset, error)
	GetReadme(ctx context.Context, repo string) (string, error)
	GetSplits(ctx context.Context, repo string) (SplitsResponse, error)
	GetSize(ctx context.Context, repo string) (SizeResponse, error)
	GetFirstRows(ctx context.Context, repo, config, split string) (FirstRowsResponse, error)
	GetRows(ctx context.Context, repo, config, split string, offset, length int) (RowsResponse, error)
	FilterRows(ctx context.Context, repo, config, split, where string, offset, length int) (RowsResponse, error)
	GetStatistics(ctx context.Context, repo, config, split string) (StatisticsResponse, error)
}

// Config configures an HTTPClient. Zero values select production defaults.
type Config struct {
	HubBaseURL     string
	ServerBaseURL  string
	Token          string
	Timeout        time.Duration
	MaxAttempts    int
	BaseRetryDelay time.Duration
	MaxRetryDelay  time.Duration
	MaxRetryAfter  time.Duration
	HTTPClient     *http.Client
	Logger         *slog.Logger
}

// HTTPClient is the HTTP implementation of Client.
type HTTPClient struct {
	hubURL         *url.URL
	serverURL      *url.URL
	token          string
	timeout        time.Duration
	maxAttempts    int
	baseRetryDelay time.Duration
	maxRetryDelay  time.Duration
	maxRetryAfter  time.Duration
	httpClient     *http.Client
	logger         *slog.Logger
	cache          *responseCache
	sleep          func(context.Context, time.Duration) error
	jitter         func() float64
}

var _ Client = (*HTTPClient)(nil)

// NewClient validates cfg and returns a resilient Hugging Face HTTP client.
func NewClient(cfg Config) (*HTTPClient, error) {
	hubURL, err := baseURL(cfg.HubBaseURL, DefaultHubBaseURL)
	if err != nil {
		return nil, fmt.Errorf("hf hub base URL: %w", err)
	}
	serverURL, err := baseURL(cfg.ServerBaseURL, DefaultServerBaseURL)
	if err != nil {
		return nil, fmt.Errorf("hf datasets-server base URL: %w", err)
	}
	timeout, err := positiveDuration("timeout", cfg.Timeout, DefaultTimeout)
	if err != nil {
		return nil, err
	}
	baseDelay, err := nonNegativeDuration("base retry delay", cfg.BaseRetryDelay, DefaultBaseRetryDelay)
	if err != nil {
		return nil, err
	}
	maxDelay, err := positiveDuration("max retry delay", cfg.MaxRetryDelay, DefaultMaxRetryDelay)
	if err != nil {
		return nil, err
	}
	if maxDelay < baseDelay {
		return nil, fmt.Errorf("max retry delay %s must be >= base retry delay %s", maxDelay, baseDelay)
	}
	maxRetryAfter, err := positiveDuration("max retry-after", cfg.MaxRetryAfter, DefaultMaxRetryAfter)
	if err != nil {
		return nil, err
	}
	maxAttempts := cfg.MaxAttempts
	if maxAttempts == 0 {
		maxAttempts = DefaultMaxAttempts
	}
	if maxAttempts < 1 || maxAttempts > 10 {
		return nil, fmt.Errorf("max attempts must be between 1 and 10")
	}

	c := &HTTPClient{
		hubURL:         hubURL,
		serverURL:      serverURL,
		token:          strings.TrimSpace(cfg.Token),
		timeout:        timeout,
		maxAttempts:    maxAttempts,
		baseRetryDelay: baseDelay,
		maxRetryDelay:  maxDelay,
		maxRetryAfter:  maxRetryAfter,
		logger:         cfg.Logger,
		cache:          newResponseCache(maxCacheEntries),
		sleep:          sleepWithContext,
		jitter:         randomJitter,
	}

	var httpClient http.Client
	if cfg.HTTPClient != nil {
		httpClient = *cfg.HTTPClient
	} else {
		httpClient = http.Client{}
	}
	originalRedirect := httpClient.CheckRedirect
	httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		if originalRedirect != nil {
			if err := originalRedirect(req, via); err != nil {
				return err
			}
		}
		if len(via) > 0 && !sameHost(req.URL, via[0].URL) {
			req.Header.Del("Authorization")
		}
		return nil
	}
	c.httpClient = &httpClient
	return c, nil
}

// New is an alias for NewClient.
func New(cfg Config) (*HTTPClient, error) {
	return NewClient(cfg)
}

// ListOrgDatasets lists every dataset repository owned by author with full card data.
func (c *HTTPClient) ListOrgDatasets(ctx context.Context, author string) ([]Dataset, error) {
	const op = "list_org_datasets"
	author = strings.TrimSpace(author)
	if !authorRegexp.MatchString(author) {
		return nil, invalidArgument(op, "author %q must match %s", author, authorPattern)
	}
	query := url.Values{}
	query.Set("author", author)
	query.Set("full", "true")
	target := c.hubEndpoint("api", "datasets")
	target = withQuery(target, query)

	var datasets []Dataset
	if err := c.getJSON(ctx, op, target, &datasets); err != nil {
		return nil, err
	}
	return datasets, nil
}

// GetDataset fetches metadata for one dataset repository.
func (c *HTTPClient) GetDataset(ctx context.Context, repo string) (Dataset, error) {
	const op = "get_dataset"
	namespace, name, err := splitRepo(op, repo)
	if err != nil {
		return Dataset{}, err
	}
	target := c.hubEndpoint("api", "datasets", namespace, name)

	var dataset Dataset
	if err := c.getJSON(ctx, op, target, &dataset); err != nil {
		return Dataset{}, err
	}
	return dataset, nil
}

// GetReadme fetches the raw dataset card README from the main revision.
func (c *HTTPClient) GetReadme(ctx context.Context, repo string) (string, error) {
	const op = "get_readme"
	namespace, name, err := splitRepo(op, repo)
	if err != nil {
		return "", err
	}
	target := c.hubEndpoint("datasets", namespace, name, "raw", "main", "README.md")
	body, err := c.getBytes(ctx, op, target, "text/plain, text/markdown;q=0.9, */*;q=0.1")
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// GetSplits fetches available config/split pairs from the datasets-server.
func (c *HTTPClient) GetSplits(ctx context.Context, repo string) (SplitsResponse, error) {
	const op = "get_splits"
	if err := validateRepo(op, repo); err != nil {
		return SplitsResponse{}, err
	}
	query := url.Values{}
	query.Set("dataset", repo)
	target := c.serverEndpoint("splits", query)

	var response SplitsResponse
	if err := c.getJSON(ctx, op, target, &response); err != nil {
		return SplitsResponse{}, err
	}
	return response, nil
}

// GetSize fetches dataset/config/split row and byte counts from the datasets-server.
func (c *HTTPClient) GetSize(ctx context.Context, repo string) (SizeResponse, error) {
	const op = "get_size"
	if err := validateRepo(op, repo); err != nil {
		return SizeResponse{}, err
	}
	query := url.Values{}
	query.Set("dataset", repo)
	target := c.serverEndpoint("size", query)

	var response SizeResponse
	if err := c.getJSON(ctx, op, target, &response); err != nil {
		return SizeResponse{}, err
	}
	return response, nil
}

// GetFirstRows fetches the first rows of a config/split.
func (c *HTTPClient) GetFirstRows(ctx context.Context, repo, config, split string) (FirstRowsResponse, error) {
	const op = "get_first_rows"
	if err := validateSplitSelector(op, repo, config, split); err != nil {
		return FirstRowsResponse{}, err
	}
	query := splitQuery(repo, config, split)
	target := c.serverEndpoint("first-rows", query)

	var response FirstRowsResponse
	if err := c.getJSON(ctx, op, target, &response); err != nil {
		return FirstRowsResponse{}, err
	}
	return response, nil
}

// GetRows fetches a page of rows from a config/split.
func (c *HTTPClient) GetRows(ctx context.Context, repo, config, split string, offset, length int) (RowsResponse, error) {
	const op = "get_rows"
	if err := validateSplitSelector(op, repo, config, split); err != nil {
		return RowsResponse{}, err
	}
	if err := validatePagination(op, offset, length); err != nil {
		return RowsResponse{}, err
	}
	query := splitQuery(repo, config, split)
	query.Set("offset", strconv.Itoa(offset))
	query.Set("length", strconv.Itoa(length))
	target := c.serverEndpoint("rows", query)

	var response RowsResponse
	if err := c.getJSON(ctx, op, target, &response); err != nil {
		return RowsResponse{}, err
	}
	return response, nil
}

// FilterRows fetches rows matching a datasets-server SQL-like where clause.
func (c *HTTPClient) FilterRows(ctx context.Context, repo, config, split, where string, offset, length int) (RowsResponse, error) {
	if strings.TrimSpace(where) == "" {
		return RowsResponse{}, invalidArgument("filter_rows", "where must be between 1 and 1000 characters")
	}
	return c.FilterRowsOrdered(ctx, repo, config, split, where, "", offset, length)
}

// FilterRowsOrdered fetches rows matching an optional where clause, ordered by
// an optional orderby clause. At least one of where and orderby is required.
// Callers must pass clauses they have already validated; the datasets-server
// interprets them as DuckDB SQL fragments.
func (c *HTTPClient) FilterRowsOrdered(ctx context.Context, repo, config, split, where, orderby string, offset, length int) (RowsResponse, error) {
	const op = "filter_rows"
	if err := validateSplitSelector(op, repo, config, split); err != nil {
		return RowsResponse{}, err
	}
	if err := validatePagination(op, offset, length); err != nil {
		return RowsResponse{}, err
	}
	trimmedWhere := strings.TrimSpace(where)
	trimmedOrder := strings.TrimSpace(orderby)
	if trimmedWhere == "" && trimmedOrder == "" {
		return RowsResponse{}, invalidArgument(op, "where or orderby is required")
	}
	if len(trimmedWhere) > 1000 || len(trimmedOrder) > 200 {
		return RowsResponse{}, invalidArgument(op, "where must be at most 1000 characters and orderby at most 200")
	}
	query := splitQuery(repo, config, split)
	if trimmedWhere != "" {
		query.Set("where", trimmedWhere)
	}
	if trimmedOrder != "" {
		query.Set("orderby", trimmedOrder)
	}
	query.Set("offset", strconv.Itoa(offset))
	query.Set("length", strconv.Itoa(length))
	target := c.serverEndpoint("filter", query)

	var response RowsResponse
	if err := c.getJSON(ctx, op, target, &response); err != nil {
		return RowsResponse{}, err
	}
	return response, nil
}

// GetStatistics fetches per-column statistics for a config/split.
func (c *HTTPClient) GetStatistics(ctx context.Context, repo, config, split string) (StatisticsResponse, error) {
	const op = "get_statistics"
	if err := validateSplitSelector(op, repo, config, split); err != nil {
		return StatisticsResponse{}, err
	}
	query := splitQuery(repo, config, split)
	target := c.serverEndpoint("statistics", query)

	var response StatisticsResponse
	if err := c.getJSON(ctx, op, target, &response); err != nil {
		return StatisticsResponse{}, err
	}
	return response, nil
}

func (c *HTTPClient) getJSON(ctx context.Context, op, target string, out any) error {
	body, err := c.getBytes(ctx, op, target, "application/json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return &Error{
			Kind:    KindDecode,
			Op:      op,
			Message: "decode json response: " + err.Error(),
			Err:     err,
		}
	}
	return nil
}

func (c *HTTPClient) getBytes(ctx context.Context, op, target, accept string) ([]byte, error) {
	cached, hasCached := c.cache.get(target)
	var lastErr *Error
	for attempt := 0; attempt < c.maxAttempts; attempt++ {
		body, err := c.attempt(ctx, op, target, accept, cached, hasCached)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !err.retryable() || attempt == c.maxAttempts-1 {
			break
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, contextError(op, ctxErr)
		}
		delay := c.retryDelay(attempt, err.RetryAfter)
		c.logRetry(op, attempt+1, err, delay)
		if sleepErr := c.sleep(ctx, delay); sleepErr != nil {
			return nil, contextError(op, sleepErr)
		}
		// A concurrent request could have populated the cache while we slept.
		cached, hasCached = c.cache.get(target)
	}
	if lastErr == nil {
		return nil, &Error{Kind: KindTransport, Op: op, Message: "request failed without an error"}
	}
	return nil, lastErr
}

func (c *HTTPClient) attempt(ctx context.Context, op, target, accept string, cached cacheEntry, hasCached bool) ([]byte, *Error) {
	attemptCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(attemptCtx, http.MethodGet, target, nil)
	if err != nil {
		return nil, &Error{Kind: KindInvalidArgument, Op: op, Message: "build request: " + c.redact(err.Error()), Err: err}
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", defaultUserAgent)
	if c.token != "" && c.allowedTokenHost(req.URL) {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if hasCached {
		if cached.etag != "" {
			req.Header.Set("If-None-Match", cached.etag)
		}
		if cached.lastModified != "" {
			req.Header.Set("If-Modified-Since", cached.lastModified)
		}
	}

	resp, err := c.httpClient.Do(req) //nolint:gosec // target is built from validated, configured base URLs
	if err != nil {
		return nil, c.transportError(op, ctx, attemptCtx, err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusNotModified {
		current, ok := c.cache.get(target)
		if !ok {
			return nil, &Error{Kind: KindServer, Op: op, StatusCode: resp.StatusCode, Message: "received 304 without a cached response"}
		}
		c.cache.refreshValidators(target, resp.Header.Get("ETag"), resp.Header.Get("Last-Modified"))
		return current.body, nil
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		errorBody, readErr := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		if readErr != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, contextError(op, ctxErr)
			}
			return nil, c.transportError(op, ctx, attemptCtx, readErr)
		}
		return nil, c.statusError(op, resp.StatusCode, resp.Header, errorBody, time.Now())
	}

	body, err := readResponseBody(resp.Body)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, contextError(op, ctxErr)
		}
		if errors.Is(err, errResponseTooLarge) {
			return nil, &Error{Kind: KindDecode, Op: op, StatusCode: resp.StatusCode, Message: "response exceeds maximum size"}
		}
		return nil, c.transportError(op, ctx, attemptCtx, err)
	}

	c.cache.put(target, body, resp.Header.Get("ETag"), resp.Header.Get("Last-Modified"))
	return body, nil
}

func (c *HTTPClient) transportError(op string, parentCtx, attemptCtx context.Context, err error) *Error {
	if parentErr := parentCtx.Err(); parentErr != nil {
		return contextError(op, parentErr)
	}
	var netErr net.Error
	timedOut := errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(attemptCtx.Err(), context.DeadlineExceeded) ||
		(errors.As(err, &netErr) && netErr.Timeout())
	if timedOut {
		return &Error{
			Kind:    KindTimeout,
			Op:      op,
			Message: fmt.Sprintf("request timed out after %s", c.timeout),
			Err:     context.DeadlineExceeded,
		}
	}
	return &Error{
		Kind:    KindTransport,
		Op:      op,
		Message: "request failed",
		Err:     sanitizedCause{message: c.redact(err.Error()), cause: err},
	}
}

func (c *HTTPClient) statusError(op string, status int, headers http.Header, body []byte, now time.Time) *Error {
	kind := KindClient
	switch {
	case status == http.StatusUnauthorized:
		kind = KindUnauthorized
	case status == http.StatusForbidden:
		kind = KindForbidden
	case status == http.StatusNotFound:
		kind = KindNotFound
	case status == http.StatusRequestTimeout:
		kind = KindTimeout
	case status == http.StatusTooManyRequests:
		kind = KindRateLimited
	case status == http.StatusBadRequest || status == http.StatusUnprocessableEntity:
		kind = KindInvalidArgument
	case status >= http.StatusInternalServerError:
		kind = KindServer
	}
	message := c.redact(extractErrorMessage(body))
	if message == "" {
		message = http.StatusText(status)
	}
	return &Error{
		Kind:       kind,
		Op:         op,
		StatusCode: status,
		RetryAfter: parseRetryAfter(headers.Get("Retry-After"), now),
		Message:    message,
	}
}

func (c *HTTPClient) retryDelay(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		if retryAfter > c.maxRetryAfter {
			return c.maxRetryAfter
		}
		return retryAfter
	}
	delay := c.baseRetryDelay
	for i := 0; i < attempt; i++ {
		if delay >= c.maxRetryDelay/2 {
			delay = c.maxRetryDelay
			break
		}
		delay *= 2
	}
	if delay > c.maxRetryDelay {
		delay = c.maxRetryDelay
	}
	fraction := 0.5
	if c.jitter != nil {
		fraction = math.Max(0, math.Min(1, c.jitter()))
	}
	half := delay / 2
	return half + time.Duration(float64(half)*fraction)
}

func (c *HTTPClient) logRetry(op string, attempt int, err *Error, delay time.Duration) {
	if c.logger == nil {
		return
	}
	attrs := []any{
		"op", op,
		"attempt", attempt,
		"max_attempts", c.maxAttempts,
		"retry_in_ms", delay.Milliseconds(),
		"error", c.redact(err.Error()),
	}
	if err.StatusCode > 0 {
		attrs = append(attrs, "status_code", err.StatusCode)
	}
	c.logger.Warn("hf request retry", attrs...)
}

func (c *HTTPClient) redact(value string) string {
	if c.token == "" {
		return value
	}
	return strings.ReplaceAll(value, c.token, redactedTokenReplacement)
}

func (c *HTTPClient) allowedTokenHost(target *url.URL) bool {
	return sameHost(target, c.hubURL) || sameHost(target, c.serverURL)
}

func sameHost(a, b *url.URL) bool {
	return a != nil && b != nil && strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

func (c *HTTPClient) hubEndpoint(segments ...string) string {
	return appendPath(c.hubURL, segments...)
}

func (c *HTTPClient) serverEndpoint(endpoint string, query url.Values) string {
	target := appendPath(c.serverURL, endpoint)
	return withQuery(target, query)
}

func appendPath(base *url.URL, segments ...string) string {
	u := *base
	var path strings.Builder
	path.WriteString(strings.TrimRight(u.Path, "/"))
	for _, segment := range segments {
		path.WriteByte('/')
		path.WriteString(url.PathEscape(segment))
	}
	u.Path = path.String()
	u.RawPath = ""
	return u.String()
}

func withQuery(raw string, values url.Values) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	parsed.RawQuery = values.Encode()
	return parsed.String()
}

func baseURL(raw, fallback string) (*url.URL, error) {
	if strings.TrimSpace(raw) == "" {
		raw = fallback
	}
	return validateBaseURL(raw)
}

func positiveDuration(field string, value, fallback time.Duration) (time.Duration, error) {
	if value == 0 {
		return fallback, nil
	}
	if value < 0 {
		return 0, fmt.Errorf("%s must be greater than zero", field)
	}
	return value, nil
}

func nonNegativeDuration(field string, value, fallback time.Duration) (time.Duration, error) {
	if value == 0 {
		return fallback, nil
	}
	if value < 0 {
		return 0, fmt.Errorf("%s must be >= 0", field)
	}
	return value, nil
}

func splitRepo(op, repo string) (string, string, error) {
	if err := validateRepo(op, repo); err != nil {
		return "", "", err
	}
	namespace, name, _ := strings.Cut(repo, "/")
	return namespace, name, nil
}

func validateRepo(op, repo string) error {
	if !repositoryRegexp.MatchString(repo) {
		return invalidArgument(op, "dataset repository %q must be namespace/name with allowed characters", repo)
	}
	return nil
}

func validateName(op, field, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || len(value) > 100 || strings.ContainsAny(value, "\r\n") {
		return invalidArgument(op, "%s must be between 1 and 100 characters without control characters", field)
	}
	return nil
}

func validatePagination(op string, offset, length int) error {
	if offset < 0 {
		return invalidArgument(op, "offset must be >= 0")
	}
	if length < 1 || length > 100 {
		return invalidArgument(op, "length must be between 1 and 100")
	}
	return nil
}

func validateSplitSelector(op, repo, config, split string) error {
	if err := validateRepo(op, repo); err != nil {
		return err
	}
	if err := validateName(op, "config", config); err != nil {
		return err
	}
	if err := validateName(op, "split", split); err != nil {
		return err
	}
	return nil
}

func splitQuery(repo, config, split string) url.Values {
	query := url.Values{}
	query.Set("dataset", repo)
	query.Set("config", config)
	query.Set("split", split)
	return query
}

var errResponseTooLarge = errors.New("response exceeds maximum size")

func readResponseBody(reader io.Reader) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(reader, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxResponseBytes {
		return nil, errResponseTooLarge
	}
	return body, nil
}

func extractErrorMessage(body []byte) string {
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return ""
	}
	var envelope struct {
		Error   json.RawMessage `json:"error"`
		Message string          `json:"message"`
	}
	if err := json.Unmarshal(body, &envelope); err == nil {
		if len(envelope.Error) > 0 {
			var text string
			if err := json.Unmarshal(envelope.Error, &text); err == nil && strings.TrimSpace(text) != "" {
				return truncateMessage(text)
			}
			var nested struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(envelope.Error, &nested); err == nil && strings.TrimSpace(nested.Message) != "" {
				return truncateMessage(nested.Message)
			}
		}
		if strings.TrimSpace(envelope.Message) != "" {
			return truncateMessage(envelope.Message)
		}
	}
	return truncateMessage(trimmed)
}

func truncateMessage(value string) string {
	normalized := strings.Join(strings.Fields(value), " ")
	runes := []rune(normalized)
	if len(runes) <= maxErrorMessageRunes {
		return normalized
	}
	return string(runes[:maxErrorMessageRunes])
}

func parseRetryAfter(raw string, now time.Time) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(raw); err == nil {
		if seconds <= 0 {
			return 0
		}
		return time.Duration(seconds) * time.Second
	}
	if when, err := http.ParseTime(raw); err == nil {
		if delay := when.Sub(now); delay > 0 {
			return delay
		}
	}
	return 0
}

func contextError(op string, err error) *Error {
	kind := KindTransport
	message := "request canceled"
	if errors.Is(err, context.DeadlineExceeded) {
		kind = KindTimeout
		message = "request deadline exceeded"
	}
	return &Error{Kind: kind, Op: op, Message: message, Err: err}
}

type sanitizedCause struct {
	message string
	cause   error
}

func (e sanitizedCause) Error() string { return e.message }
func (e sanitizedCause) Unwrap() error { return e.cause }

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func randomJitter() float64 {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return 0.5
	}
	const maxFloatBits = 53
	value := binary.LittleEndian.Uint64(buf[:]) >> (64 - maxFloatBits)
	return float64(value) / float64(uint64(1)<<maxFloatBits)
}

type cacheEntry struct {
	body         []byte
	etag         string
	lastModified string
	storedAt     time.Time
}

type responseCache struct {
	mu         sync.Mutex
	entries    map[string]cacheEntry
	maxEntries int
}

func newResponseCache(maxEntries int) *responseCache {
	if maxEntries < 1 {
		maxEntries = 1
	}
	return &responseCache{entries: make(map[string]cacheEntry), maxEntries: maxEntries}
}

func (c *responseCache) get(key string) (cacheEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	return entry, ok
}

func (c *responseCache) put(key string, body []byte, etag, lastModified string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if etag == "" && lastModified == "" {
		delete(c.entries, key)
		return
	}
	if _, exists := c.entries[key]; !exists && len(c.entries) >= c.maxEntries {
		c.evictOldestLocked()
	}
	c.entries[key] = cacheEntry{
		body:         append([]byte(nil), body...),
		etag:         etag,
		lastModified: lastModified,
		storedAt:     time.Now(),
	}
}

func (c *responseCache) refreshValidators(key, etag, lastModified string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return
	}
	if etag != "" {
		entry.etag = etag
	}
	if lastModified != "" {
		entry.lastModified = lastModified
	}
	c.entries[key] = entry
}

func (c *responseCache) evictOldestLocked() {
	var oldestKey string
	var oldest time.Time
	for key, entry := range c.entries {
		if oldestKey == "" || entry.storedAt.Before(oldest) {
			oldestKey = key
			oldest = entry.storedAt
		}
	}
	if oldestKey != "" {
		delete(c.entries, oldestKey)
	}
}
