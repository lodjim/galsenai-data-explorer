package hfproxy

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
)

// rowsFixture mirrors a datasets-server /rows payload for an audio dataset.
const rowsFixture = `{
  "features": [
    {"feature_idx": 0, "name": "audio", "type": {"sampling_rate": 16000, "_type": "Audio"}},
    {"feature_idx": 1, "name": "text", "type": {"dtype": "string", "_type": "Value"}},
    {"feature_idx": 2, "name": "label", "type": {"names": ["bad", "good"], "_type": "ClassLabel"}},
    {"feature_idx": 3, "name": "tokens", "type": {"feature": {"dtype": "string", "_type": "Value"}, "_type": "Sequence"}},
    {"feature_idx": 4, "name": "meta", "type": {"speaker": {"dtype": "int32", "_type": "Value"}}}
  ],
  "rows": [
    {"row_idx": 0, "row": {
      "audio": [{"src": "https://datasets-server.huggingface.co/assets/galsenai/wolof_tts/--/abc/--/default/train/0/audio/audio.wav?Expires=1&Signature=SIG", "type": "audio/wav"}],
      "text": "Naka nga def?", "label": 1, "tokens": ["naka", "nga", "def"], "meta": {"speaker": 7}
    }, "truncated_cells": []},
    {"row_idx": 1, "row": {"audio": null, "text": "Jërëjëf", "label": 0, "tokens": [], "meta": {"speaker": 3}}, "truncated_cells": ["text"]}
  ],
  "num_rows_total": 36009,
  "num_rows_per_page": 100,
  "partial": false
}`

type fakeUpstream struct {
	mu        sync.Mutex
	calls     map[string]int
	rows      func(offset, length int) (hf.RowsResponse, error)
	splits    hf.SplitsResponse
	splitsErr error
	filter    func(where, orderby string) (hf.RowsResponse, error)
	release   chan struct{} // when set, GetRows blocks until closed
}

func (f *fakeUpstream) count(op string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[op]++
}

func (f *fakeUpstream) callsTo(op string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[op]
}

func (f *fakeUpstream) GetSplits(context.Context, string) (hf.SplitsResponse, error) {
	f.count("splits")
	return f.splits, f.splitsErr
}

func (f *fakeUpstream) GetSize(context.Context, string) (hf.SizeResponse, error) {
	f.count("size")
	return hf.SizeResponse{}, nil
}

func (f *fakeUpstream) GetFirstRows(context.Context, string, string, string) (hf.FirstRowsResponse, error) {
	f.count("first_rows")
	rows, err := f.GetRows(context.Background(), "", "", "", 0, 100)
	return hf.FirstRowsResponse{Features: rows.Features, Rows: rows.Rows}, err
}

func (f *fakeUpstream) GetRows(_ context.Context, _, _, _ string, offset, length int) (hf.RowsResponse, error) {
	f.count("rows")
	if f.release != nil {
		<-f.release
	}
	if f.rows != nil {
		return f.rows(offset, length)
	}
	return decodeRows(rowsFixture), nil
}

func (f *fakeUpstream) FilterRowsOrdered(_ context.Context, _, _, _, where, orderby string, _, _ int) (hf.RowsResponse, error) {
	f.count("filter")
	if f.filter != nil {
		return f.filter(where, orderby)
	}
	return decodeRows(rowsFixture), nil
}

func (f *fakeUpstream) GetStatistics(context.Context, string, string, string) (hf.StatisticsResponse, error) {
	f.count("statistics")
	var out hf.StatisticsResponse
	_ = json.Unmarshal([]byte(`{"num_examples": 10, "statistics": [
	  {"column_name": "duration", "column_type": "float", "column_statistics": {"nan_count": 2, "min": 0.5, "max": 9.5, "mean": 3.1, "median": 2.9, "std": 1.2, "histogram": {"hist": [5, 3], "bin_edges": [0.5, 5, 9.5]}}},
	  {"column_name": "lang", "column_type": "string_label", "column_statistics": {"nan_count": 0, "n_unique": 2, "frequencies": {"wo": 7, "fr": 3}}}
	]}`), &out)
	return out, nil
}

func decodeRows(raw string) hf.RowsResponse {
	var out hf.RowsResponse
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		panic(err)
	}
	return out
}

type fakeCatalog struct {
	revision string
	configs  []StoredConfig
	missing  bool
}

func (c *fakeCatalog) LookupDataset(_ context.Context, namespace, name string) (Dataset, error) {
	if c.missing || namespace != "galsenai" || name != "wolof_tts" {
		return Dataset{}, ErrDatasetNotFound
	}
	return Dataset{Namespace: namespace, Name: name, Revision: c.revision, Configs: c.configs}, nil
}

func defaultConfigs() []StoredConfig {
	return []StoredConfig{{Name: "default", Splits: []StoredSplit{{Name: "train", NumExamples: 36009}, {Name: "test", NumExamples: 4001}}}}
}

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newTestService(t *testing.T, upstream *fakeUpstream, catalog *fakeCatalog, mutate func(*Config)) (*Service, *clock) {
	t.Helper()
	clk := &clock{now: time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)}
	cfg := Config{
		Upstream: upstream,
		Catalog:  catalog,
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:      clk.Now,
	}
	if mutate != nil {
		mutate(&cfg)
	}
	service, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return service, clk
}

func proxyError(t *testing.T, err error) *Error {
	t.Helper()
	var target *Error
	if !errors.As(err, &target) {
		t.Fatalf("error %v is not a *hfproxy.Error", err)
	}
	return target
}

func TestRowsNormalizesFeaturesRowsAndMedia(t *testing.T) {
	service, _ := newTestService(t, &fakeUpstream{}, &fakeCatalog{revision: "abc123", configs: defaultConfigs()}, nil)

	page, err := service.Rows(context.Background(), "galsenai", "wolof_tts", "default", "train", RowWindow{Offset: 0, Length: 25})
	if err != nil {
		t.Fatal(err)
	}
	if page.Dataset != "galsenai/wolof_tts" || page.Offset != 0 || page.Length != 25 || page.TotalRows == nil || *page.TotalRows != 36009 {
		t.Fatalf("unexpected page envelope: %+v", page)
	}

	types := map[string]string{}
	for _, feature := range page.Features {
		types[feature.Name] = feature.Type
	}
	want := map[string]string{"audio": "audio", "text": "string", "label": "class_label", "tokens": "list", "meta": "json"}
	for name, typ := range want {
		if types[name] != typ {
			t.Errorf("feature %s type = %q, want %q", name, types[name], typ)
		}
	}
	if page.Features[0].RawType != "Audio(sampling_rate=16000)" {
		t.Errorf("audio raw type = %q", page.Features[0].RawType)
	}
	if got := page.Features[2].ClassNames; len(got) != 2 || got[1] != "good" {
		t.Errorf("class names = %v", got)
	}
	if page.Features[4].Fields["speaker"].Type != "int" {
		t.Errorf("struct field type = %+v", page.Features[4].Fields)
	}

	first := page.Rows[0]
	media, ok := first.Media["audio"]
	if !ok || media.Kind != "audio" {
		t.Fatalf("audio media missing: %+v", first.Media)
	}
	if media.URL != "/api/v1/datasets/galsenai/wolof_tts/media?column=audio&config=default&row_idx=0&split=train" {
		t.Errorf("media URL = %q", media.URL)
	}
	if media.ContentType == nil || *media.ContentType != "audio/wav" {
		t.Errorf("content type = %v", media.ContentType)
	}
	if string(first.Data["audio"]) != "null" {
		t.Errorf("signed media URL leaked into data: %s", first.Data["audio"])
	}
	encoded, _ := json.Marshal(page)
	if strings.Contains(string(encoded), "Signature") {
		t.Error("signed asset URL leaked into the response")
	}
	if string(first.Data["text"]) != `"Naka nga def?"` {
		t.Errorf("text cell = %s", first.Data["text"])
	}
	if len(first.RowHash) != 64 {
		t.Errorf("row hash = %q", first.RowHash)
	}
	if _, ok := page.Rows[1].Media["audio"]; ok {
		t.Error("null audio cell produced media")
	}
	if got := page.Rows[1].TruncatedCells; len(got) != 1 || got[0] != "text" {
		t.Errorf("truncated cells = %v", got)
	}
}

func TestRowHashIgnoresMediaSignatures(t *testing.T) {
	signed := func(sig string) map[string]json.RawMessage {
		return map[string]json.RawMessage{
			"audio": json.RawMessage(`"https://datasets-server.huggingface.co/assets/x/audio.wav"`),
			"text":  json.RawMessage(`"a"`),
			"n":     json.RawMessage(`1.50`),
			"z":     json.RawMessage(`{"b": 1, "a": 2}`),
			"sig":   json.RawMessage(`"` + sig + `"`),
		}
	}
	if rowHash(signed("x")) == rowHash(signed("y")) {
		t.Fatal("different content hashed equally")
	}
	page1 := normalizeRows(rowContext{}, normalizeFeatures(decodeRows(rowsFixture).Features), decodeRows(rowsFixture).Rows, nil)
	resigned := strings.ReplaceAll(rowsFixture, "Signature=SIG", "Signature=OTHER")
	page2 := normalizeRows(rowContext{}, normalizeFeatures(decodeRows(resigned).Features), decodeRows(resigned).Rows, nil)
	if page1[0].RowHash != page2[0].RowHash {
		t.Error("row hash changed when only the media signature changed")
	}
}

func TestValidationRejectsUnknownRepoConfigAndSplit(t *testing.T) {
	upstream := &fakeUpstream{}
	service, _ := newTestService(t, upstream, &fakeCatalog{revision: "abc", configs: defaultConfigs()}, nil)
	ctx := context.Background()

	_, err := service.Rows(ctx, "someone", "else", "default", "train", RowWindow{Length: 10})
	if got := proxyError(t, err); got.Status != http.StatusNotFound || got.Code != "dataset_not_found" {
		t.Errorf("unknown repo: %+v", got)
	}
	_, err = service.Rows(ctx, "galsenai", "wolof_tts", "nope", "train", RowWindow{Length: 10})
	if got := proxyError(t, err); got.Status != http.StatusBadRequest || got.Fields["config"] == "" {
		t.Errorf("unknown config: %+v", got)
	}
	_, err = service.Rows(ctx, "galsenai", "wolof_tts", "default", "validation", RowWindow{Length: 10})
	if got := proxyError(t, err); got.Status != http.StatusBadRequest || got.Fields["split"] == "" {
		t.Errorf("unknown split: %+v", got)
	}
	_, err = service.Rows(ctx, "galsenai", "wolof_tts", "", "train", RowWindow{Length: 10})
	if got := proxyError(t, err); got.Status != http.StatusBadRequest {
		t.Errorf("missing config: %+v", got)
	}
	if upstream.callsTo("rows") != 0 {
		t.Error("invalid requests reached Hugging Face")
	}
}

func TestValidationFallsBackToUpstreamSplitsWhenCatalogHasNone(t *testing.T) {
	upstream := &fakeUpstream{splits: hf.SplitsResponse{Splits: []hf.SplitRef{{Config: "wo", Split: "dev"}}}}
	service, _ := newTestService(t, upstream, &fakeCatalog{revision: "abc"}, nil)

	if _, err := service.Rows(context.Background(), "galsenai", "wolof_tts", "wo", "dev", RowWindow{Length: 5}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Rows(context.Background(), "galsenai", "wolof_tts", "wo", "train", RowWindow{Length: 5}); err == nil {
		t.Fatal("split missing upstream was accepted")
	}
}

func TestParseRowWindow(t *testing.T) {
	window, problem := ParseRowWindow(url.Values{})
	if problem != nil || window.Offset != 0 || window.Length != 100 {
		t.Fatalf("defaults = %+v, %v", window, problem)
	}
	for _, raw := range []string{"offset=-1", "offset=abc", "offset=100000001", "length=0", "length=101", "length=x"} {
		values, _ := url.ParseQuery(raw)
		if _, problem := ParseRowWindow(values); problem == nil || problem.Status != http.StatusBadRequest {
			t.Errorf("%s accepted", raw)
		}
	}
}

func TestCachingDeduplicatesAndKeysOnRevision(t *testing.T) {
	upstream := &fakeUpstream{release: make(chan struct{})}
	catalog := &fakeCatalog{revision: "rev1", configs: defaultConfigs()}
	service, clk := newTestService(t, upstream, catalog, nil)
	ctx := context.Background()
	window := RowWindow{Offset: 0, Length: 10}

	// Concurrent identical requests share one upstream call.
	var wg sync.WaitGroup
	var failures atomic.Int32
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := service.Rows(ctx, "galsenai", "wolof_tts", "default", "train", window); err != nil {
				failures.Add(1)
			}
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(upstream.release)
	wg.Wait()
	if failures.Load() != 0 {
		t.Fatal("concurrent requests failed")
	}
	if got := upstream.callsTo("rows"); got != 1 {
		t.Fatalf("concurrent identical requests made %d upstream calls, want 1", got)
	}

	// A repeat is served from cache.
	if _, err := service.Rows(ctx, "galsenai", "wolof_tts", "default", "train", window); err != nil {
		t.Fatal(err)
	}
	if got := upstream.callsTo("rows"); got != 1 {
		t.Fatalf("cached request made %d upstream calls, want 1", got)
	}
	if service.cache.hitRatio() <= 0 {
		t.Error("hit ratio not tracked")
	}

	// A new Hub revision (after the catalog lookup cache expires) misses.
	catalog.revision = "rev2"
	clk.Advance(datasetTTL + time.Second)
	if _, err := service.Rows(ctx, "galsenai", "wolof_tts", "default", "train", window); err != nil {
		t.Fatal(err)
	}
	if got := upstream.callsTo("rows"); got != 2 {
		t.Fatalf("new revision made %d total upstream calls, want 2", got)
	}

	// Entries expire.
	clk.Advance(rowsTTL + time.Second)
	if _, err := service.Rows(ctx, "galsenai", "wolof_tts", "default", "train", window); err != nil {
		t.Fatal(err)
	}
	if got := upstream.callsTo("rows"); got != 3 {
		t.Fatalf("expired entry made %d total upstream calls, want 3", got)
	}
}

func TestErrorsAreNotCachedAndAreNormalized(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	upstream := &fakeUpstream{rows: func(int, int) (hf.RowsResponse, error) {
		if fail.Load() {
			return hf.RowsResponse{}, &hf.Error{Kind: hf.KindRateLimited, StatusCode: 429, RetryAfter: 12 * time.Second}
		}
		return decodeRows(rowsFixture), nil
	}}
	service, _ := newTestService(t, upstream, &fakeCatalog{revision: "abc", configs: defaultConfigs()}, nil)
	ctx := context.Background()

	_, err := service.Rows(ctx, "galsenai", "wolof_tts", "default", "train", RowWindow{Length: 10})
	got := proxyError(t, err)
	if got.Status != http.StatusTooManyRequests || got.RetryAfter != 12*time.Second {
		t.Fatalf("rate limit mapped to %+v", got)
	}
	fail.Store(false)
	if _, err := service.Rows(ctx, "galsenai", "wolof_tts", "default", "train", RowWindow{Length: 10}); err != nil {
		t.Fatalf("error was cached: %v", err)
	}

	mapped := map[hf.ErrorKind]int{
		hf.KindNotFound:        http.StatusNotFound,
		hf.KindServer:          http.StatusServiceUnavailable,
		hf.KindTimeout:         http.StatusServiceUnavailable,
		hf.KindTransport:       http.StatusServiceUnavailable,
		hf.KindDecode:          http.StatusBadGateway,
		hf.KindForbidden:       http.StatusBadGateway,
		hf.KindInvalidArgument: http.StatusUnprocessableEntity,
	}
	for kind, status := range mapped {
		err := service.upstreamError(ctx, "rows", &hf.Error{Kind: kind, StatusCode: 500, Message: "boom"})
		if got := proxyError(t, err); got.Status != status {
			t.Errorf("%s mapped to %d, want %d", kind, got.Status, status)
		}
	}
	unsupported := proxyError(t, service.upstreamError(ctx, "rows", &hf.Error{Kind: hf.KindServer, StatusCode: 501}))
	if unsupported.Code != "preview_unsupported" {
		t.Errorf("501 mapped to %s", unsupported.Code)
	}
}

func TestCircuitBreakerOpensOnOutageAndRecovers(t *testing.T) {
	var outage atomic.Bool
	outage.Store(true)
	upstream := &fakeUpstream{rows: func(offset, _ int) (hf.RowsResponse, error) {
		if outage.Load() {
			return hf.RowsResponse{}, &hf.Error{Kind: hf.KindServer, StatusCode: 503}
		}
		return decodeRows(rowsFixture), nil
	}}
	service, clk := newTestService(t, upstream, &fakeCatalog{revision: "abc", configs: defaultConfigs()}, func(cfg *Config) {
		cfg.BreakerThreshold = 3
		cfg.BreakerCooldown = 20 * time.Second
	})
	ctx := context.Background()
	call := func(offset int) error {
		_, err := service.Rows(ctx, "galsenai", "wolof_tts", "default", "train", RowWindow{Offset: offset, Length: 1})
		return err
	}

	for i := range 3 {
		_ = call(i)
	}
	if got := upstream.callsTo("rows"); got != 3 {
		t.Fatalf("calls before opening = %d", got)
	}
	err := call(10)
	open := proxyError(t, err)
	if open.Status != http.StatusServiceUnavailable || open.RetryAfter <= 0 || open.RetryAfter > 20*time.Second {
		t.Fatalf("open breaker returned %+v", open)
	}
	if got := upstream.callsTo("rows"); got != 3 {
		t.Fatalf("open breaker still called upstream (%d calls)", got)
	}

	clk.Advance(21 * time.Second)
	outage.Store(false)
	if err := call(11); err != nil {
		t.Fatalf("half-open trial failed: %v", err)
	}
	if err := call(12); err != nil {
		t.Fatalf("breaker did not close: %v", err)
	}
}

func TestFilterValidatesAndCanonicalizesClauses(t *testing.T) {
	var gotWhere, gotOrder string
	upstream := &fakeUpstream{filter: func(where, orderby string) (hf.RowsResponse, error) {
		gotWhere, gotOrder = where, orderby
		return decodeRows(rowsFixture), nil
	}}
	service, _ := newTestService(t, upstream, &fakeCatalog{revision: "abc", configs: defaultConfigs()}, nil)
	ctx := context.Background()

	page, err := service.Filter(ctx, "galsenai", "wolof_tts", "default", "train", "text ilike '%nga%'", "label desc", RowWindow{Length: 10})
	if err != nil {
		t.Fatal(err)
	}
	if gotWhere != `"text" ILIKE '%nga%'` || gotOrder != `"label" DESC` {
		t.Errorf("forwarded where=%q orderby=%q", gotWhere, gotOrder)
	}
	if page.Where == nil || *page.Where != gotWhere {
		t.Errorf("response where = %v", page.Where)
	}

	_, err = service.Filter(ctx, "galsenai", "wolof_tts", "default", "train", "audio = 'x'", "", RowWindow{Length: 10})
	if got := proxyError(t, err); got.Status != http.StatusBadRequest || got.Code != "invalid_filter" {
		t.Errorf("media column filter: %+v", got)
	}
	_, err = service.Filter(ctx, "galsenai", "wolof_tts", "default", "train", "text = 'a'; DROP TABLE x", "", RowWindow{Length: 10})
	if got := proxyError(t, err); got.Status != http.StatusBadRequest {
		t.Errorf("injection: %+v", got)
	}
	if upstream.callsTo("filter") != 1 {
		t.Errorf("invalid filters reached Hugging Face (%d calls)", upstream.callsTo("filter"))
	}
}

func TestStatisticsNormalization(t *testing.T) {
	service, _ := newTestService(t, &fakeUpstream{}, &fakeCatalog{revision: "abc", configs: defaultConfigs()}, nil)
	stats, err := service.Statistics(context.Background(), "galsenai", "wolof_tts", "default", "train")
	if err != nil {
		t.Fatal(err)
	}
	duration := stats.Columns["duration"]
	if duration.Type != "float" || duration.Count != 8 || duration.NullCount != 2 || len(duration.Histogram) != 2 || duration.Histogram[0].Bucket != "0.5–5" {
		t.Errorf("duration stats = %+v", duration)
	}
	lang := stats.Columns["lang"]
	if lang.Type != "string" || lang.DistinctCount == nil || *lang.DistinctCount != 2 || lang.Histogram[0].Bucket != "wo" {
		t.Errorf("lang stats = %+v", lang)
	}
}

// recordingTransport serves media requests in tests and records them.
type recordingTransport struct {
	mu       sync.Mutex
	requests []*http.Request
	respond  func(*http.Request) *http.Response
}

func (rt *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.mu.Lock()
	rt.requests = append(rt.requests, req)
	rt.mu.Unlock()
	return rt.respond(req), nil
}

func mediaResponse(status int, body string, header http.Header) *http.Response {
	if header == nil {
		header = http.Header{}
	}
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}
}

func TestMediaStreamsAllowlistedAssetsWithRange(t *testing.T) {
	transport := &recordingTransport{respond: func(*http.Request) *http.Response {
		return mediaResponse(http.StatusPartialContent, "RIFF", http.Header{
			"Content-Type":  {"audio/wav"},
			"Content-Range": {"bytes 0-3/1000"},
		})
	}}
	upstream := &fakeUpstream{}
	service, _ := newTestService(t, upstream, &fakeCatalog{revision: "abc", configs: defaultConfigs()}, func(cfg *Config) {
		cfg.MediaClient = &http.Client{Transport: transport}
	})
	ctx := context.Background()

	// Load a page first: the media endpoint then resolves without refetching.
	if _, err := service.Rows(ctx, "galsenai", "wolof_tts", "default", "train", RowWindow{Length: 25}); err != nil {
		t.Fatal(err)
	}
	stream, err := service.Media(ctx, "galsenai", "wolof_tts", "default", "train", 0, "audio", "bytes=0-3")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(stream.Body)
	_ = stream.Body.Close()
	if stream.Status != http.StatusPartialContent || string(body) != "RIFF" || stream.ContentType != "audio/wav" || stream.ContentRange != "bytes 0-3/1000" {
		t.Errorf("stream = %+v body=%q", stream, body)
	}
	if stream.Filename != "wolof_tts-train-0-audio.wav" {
		t.Errorf("filename = %q", stream.Filename)
	}
	if got := upstream.callsTo("rows"); got != 1 {
		t.Errorf("media lookup refetched rows (%d calls)", got)
	}
	if len(transport.requests) != 1 || transport.requests[0].Header.Get("Range") != "bytes=0-3" || transport.requests[0].URL.Host != "datasets-server.huggingface.co" {
		t.Errorf("media request = %+v", transport.requests)
	}

	// Without a cached page, the single row is fetched.
	if _, err = service.Media(ctx, "galsenai", "wolof_tts", "default", "test", 0, "audio", "bytes=junk"); err != nil {
		t.Fatal(err)
	}
	if got := upstream.callsTo("rows"); got != 2 {
		t.Errorf("uncached media lookup made %d row calls, want 2", got)
	}
	if transport.requests[1].Header.Get("Range") != "" {
		t.Error("malformed Range header was forwarded")
	}

	// Non-media columns and empty cells are rejected.
	_, err = service.Media(ctx, "galsenai", "wolof_tts", "default", "train", 0, "text", "")
	if got := proxyError(t, err); got.Status != http.StatusBadRequest {
		t.Errorf("text column: %+v", got)
	}
	_, err = service.Media(ctx, "galsenai", "wolof_tts", "default", "train", 1, "audio", "")
	if got := proxyError(t, err); got.Status != http.StatusNotFound {
		t.Errorf("null cell: %+v", got)
	}
}

func TestMediaRefusesNonHuggingFaceURLs(t *testing.T) {
	for _, src := range []string{
		"http://169.254.169.254/latest/meta-data/",
		"https://evil.example.com/audio.wav",
		"https://huggingface.co.evil.com/a.wav",
		"https://user:pass@huggingface.co/a.wav",
		"https://huggingface.co:8443/a.wav",
		"http://datasets-server.huggingface.co/a.wav",
		"file:///etc/passwd",
	} {
		fixture := strings.Replace(rowsFixture, "https://datasets-server.huggingface.co/assets/galsenai/wolof_tts/--/abc/--/default/train/0/audio/audio.wav?Expires=1&Signature=SIG", src, 1)
		transport := &recordingTransport{respond: func(*http.Request) *http.Response { return mediaResponse(200, "x", nil) }}
		upstream := &fakeUpstream{rows: func(int, int) (hf.RowsResponse, error) { return decodeRows(fixture), nil }}
		service, _ := newTestService(t, upstream, &fakeCatalog{revision: "abc", configs: defaultConfigs()}, func(cfg *Config) {
			cfg.MediaClient = &http.Client{Transport: transport}
		})
		_, err := service.Media(context.Background(), "galsenai", "wolof_tts", "default", "train", 0, "audio", "")
		if got := proxyError(t, err); got.Code != "media_blocked" {
			t.Errorf("%s: got %+v, want media_blocked", src, got)
		}
		if len(transport.requests) != 0 {
			t.Errorf("%s: an outbound request was made", src)
		}
	}
}

func TestMediaRefreshesExpiredSignedURLOnce(t *testing.T) {
	var signature atomic.Int32
	upstream := &fakeUpstream{rows: func(int, int) (hf.RowsResponse, error) {
		n := signature.Add(1)
		return decodeRows(strings.Replace(rowsFixture, "Signature=SIG", "Signature=S"+strconv.Itoa(int(n)), 1)), nil
	}}
	transport := &recordingTransport{respond: func(req *http.Request) *http.Response {
		if strings.Contains(req.URL.RawQuery, "Signature=S1") {
			return mediaResponse(http.StatusForbidden, "expired", nil)
		}
		return mediaResponse(http.StatusOK, "fresh", http.Header{"Content-Type": {"audio/wav"}})
	}}
	service, _ := newTestService(t, upstream, &fakeCatalog{revision: "abc", configs: defaultConfigs()}, func(cfg *Config) {
		cfg.MediaClient = &http.Client{Transport: transport}
	})

	stream, err := service.Media(context.Background(), "galsenai", "wolof_tts", "default", "train", 0, "audio", "")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(stream.Body)
	_ = stream.Body.Close()
	if string(body) != "fresh" || len(transport.requests) != 2 {
		t.Errorf("body=%q requests=%d", body, len(transport.requests))
	}
}

func TestMediaHostAllowlistAndDialGuard(t *testing.T) {
	allowed := []string{
		"https://huggingface.co/datasets/x/resolve/main/a.wav",
		"https://datasets-server.huggingface.co/assets/a.wav",
		"https://cdn-lfs.hf.co/a.wav",
		"https://cas-bridge.xethub.hf.co/a.wav",
		"https://huggingface.co:443/a.wav",
	}
	for _, raw := range allowed {
		u, _ := url.Parse(raw)
		if !AllowedMediaURL(u) {
			t.Errorf("%s rejected", raw)
		}
	}

	// Even with every URL allowed, the dialer refuses loopback addresses.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("internal"))
	}))
	defer server.Close()
	client := newMediaClient(func(*url.URL) bool { return true })
	resp, err := client.Get(server.URL)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("media client reached a loopback address")
	}
	if !errors.Is(err, errBlockedAddress) {
		t.Errorf("error = %v, want errBlockedAddress", err)
	}

	// Redirects must stay on allowlisted hosts.
	strict := newMediaClient(AllowedMediaURL)
	evil, _ := http.NewRequest(http.MethodGet, "https://evil.example.com/", nil)
	if err := strict.CheckRedirect(evil, []*http.Request{{}}); !errors.Is(err, errBlockedRedirect) {
		t.Errorf("redirect to evil host: %v", err)
	}
	hub, _ := http.NewRequest(http.MethodGet, "https://cdn-lfs.huggingface.co/a.wav", nil)
	if err := strict.CheckRedirect(hub, []*http.Request{{}}); err != nil {
		t.Errorf("redirect to Hub CDN: %v", err)
	}
}

func TestSafeMediaType(t *testing.T) {
	cases := map[[2]string]string{
		{"audio/wav", ""}:                 "audio/wav",
		{"text/html", "audio/mpeg"}:       "audio/mpeg",
		{"image/svg+xml", ""}:             "application/octet-stream",
		{"Image/JPEG; charset=x", ""}:     "image/jpeg",
		{"application/javascript", "x/y"}: "application/octet-stream",
	}
	for input, want := range cases {
		if got := safeMediaType(input[0], input[1]); got != want {
			t.Errorf("safeMediaType(%q, %q) = %q, want %q", input[0], input[1], got, want)
		}
	}
}
