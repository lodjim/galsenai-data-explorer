package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/hfproxy"
)

type fakeProxy struct {
	err        error
	gotWindow  hfproxy.RowWindow
	gotRange   string
	gotWhere   string
	mediaBody  string
	mediaCalls int
}

func (f *fakeProxy) Splits(context.Context, string, string) (hfproxy.SplitsResponse, error) {
	return hfproxy.SplitsResponse{Dataset: "galsenai/wolof_tts", Configs: []hfproxy.ConfigSplits{}}, f.err
}

func (f *fakeProxy) Size(context.Context, string, string) (hfproxy.SizeResponse, error) {
	return hfproxy.SizeResponse{Dataset: "galsenai/wolof_tts", Configs: []hfproxy.SizeConfig{}}, f.err
}

func (f *fakeProxy) FirstRows(context.Context, string, string, string, string) (hfproxy.FirstRowsResponse, error) {
	return hfproxy.FirstRowsResponse{}, f.err
}

func (f *fakeProxy) Rows(_ context.Context, _, _, config, split string, window hfproxy.RowWindow) (hfproxy.RowsResponse, error) {
	f.gotWindow = window
	return hfproxy.RowsResponse{Dataset: "galsenai/wolof_tts", Config: config, Split: split, Offset: int64(window.Offset), Length: window.Length, Rows: []hfproxy.RowData{}, Features: []hfproxy.FeatureSchema{}}, f.err
}

func (f *fakeProxy) Filter(_ context.Context, _, _, _, _, where, _ string, window hfproxy.RowWindow) (hfproxy.RowsResponse, error) {
	f.gotWhere, f.gotWindow = where, window
	return hfproxy.RowsResponse{Rows: []hfproxy.RowData{}}, f.err
}

func (f *fakeProxy) Statistics(context.Context, string, string, string, string) (hfproxy.StatisticsResponse, error) {
	return hfproxy.StatisticsResponse{}, f.err
}

func (f *fakeProxy) Media(_ context.Context, _, _, _, _ string, _ int64, _, rangeHeader string) (*hfproxy.MediaStream, error) {
	f.mediaCalls++
	f.gotRange = rangeHeader
	if f.err != nil {
		return nil, f.err
	}
	return &hfproxy.MediaStream{
		Status:        http.StatusPartialContent,
		ContentType:   "audio/wav",
		ContentLength: "4",
		ContentRange:  "bytes 0-3/100",
		AcceptRanges:  "bytes",
		Filename:      "wolof_tts-train-0-audio.wav",
		Body:          io.NopCloser(strings.NewReader(f.mediaBody)),
	}, nil
}

func proxyRouter(proxy DataProxy) http.Handler {
	opts := Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if proxy != nil {
		opts.Proxy = proxy
	}
	return NewRouter(opts)
}

func serve(handler http.Handler, target string, header http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	for key, values := range header {
		req.Header[key] = values
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) ErrorDetail {
	t.Helper()
	var envelope ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error envelope: %v (%s)", err, rec.Body.String())
	}
	return envelope.Error
}

func TestProxyRowsParsesWindow(t *testing.T) {
	proxy := &fakeProxy{}
	router := proxyRouter(proxy)

	rec := serve(router, "/api/v1/datasets/galsenai/wolof_tts/rows?config=default&split=train&offset=50&length=25", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if proxy.gotWindow != (hfproxy.RowWindow{Offset: 50, Length: 25}) {
		t.Errorf("window = %+v", proxy.gotWindow)
	}
	if rec.Header().Get("Cache-Control") != proxyCacheControl {
		t.Errorf("cache-control = %q", rec.Header().Get("Cache-Control"))
	}

	rec = serve(router, "/api/v1/datasets/galsenai/wolof_tts/rows?config=default&split=train&length=101", nil)
	if rec.Code != http.StatusBadRequest || errorCode(t, rec).Code != "invalid_query" {
		t.Errorf("length=101: %d %s", rec.Code, rec.Body.String())
	}
	rec = serve(router, "/api/v1/datasets/galsenai/..%2F..%2Fetc/rows?config=default&split=train", nil)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad repo segment: %d", rec.Code)
	}
}

func TestProxyErrorsUseEnvelopeAndRetryAfter(t *testing.T) {
	cases := []struct {
		err        error
		status     int
		code       string
		retryAfter string
	}{
		{&hfproxy.Error{Status: 429, Code: "upstream_rate_limited", Message: "slow down", RetryAfter: 12500 * time.Millisecond}, 429, "upstream_rate_limited", "13"},
		{&hfproxy.Error{Status: 503, Code: "upstream_unavailable", Message: "down", RetryAfter: 30 * time.Second}, 503, "upstream_unavailable", "30"},
		{&hfproxy.Error{Status: 404, Code: "dataset_not_found", Message: "missing"}, 404, "dataset_not_found", ""},
		{&hfproxy.Error{Status: 400, Code: "invalid_filter", Message: "bad", Fields: map[string]string{"where": "bad"}}, 400, "invalid_filter", ""},
		{io.ErrUnexpectedEOF, 500, "internal_error", ""},
	}
	for _, tc := range cases {
		router := proxyRouter(&fakeProxy{err: tc.err})
		rec := serve(router, "/api/v1/datasets/galsenai/wolof_tts/filter?config=default&split=train&where=x", nil)
		if rec.Code != tc.status || errorCode(t, rec).Code != tc.code {
			t.Errorf("%v: got %d %s", tc.err, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Retry-After"); got != tc.retryAfter {
			t.Errorf("%v: Retry-After = %q, want %q", tc.err, got, tc.retryAfter)
		}
		if strings.Contains(rec.Body.String(), "goroutine") || strings.Contains(rec.Body.String(), "unexpected EOF") {
			t.Errorf("internal details leaked: %s", rec.Body.String())
		}
	}
}

func TestProxyMediaStreamsWithSafeHeaders(t *testing.T) {
	proxy := &fakeProxy{mediaBody: "RIFF"}
	router := proxyRouter(proxy)

	rec := serve(router, "/api/v1/datasets/galsenai/wolof_tts/media?config=default&split=train&row_idx=0&column=audio&download=1", http.Header{"Range": {"bytes=0-3"}})
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "RIFF" {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
	for key, want := range map[string]string{
		"Content-Type":           "audio/wav",
		"Content-Range":          "bytes 0-3/100",
		"Accept-Ranges":          "bytes",
		"X-Content-Type-Options": "nosniff",
		"Content-Disposition":    `attachment; filename=wolof_tts-train-0-audio.wav`,
	} {
		if got := rec.Header().Get(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	if proxy.gotRange != "bytes=0-3" {
		t.Errorf("range forwarded as %q", proxy.gotRange)
	}

	rec = serve(router, "/api/v1/datasets/galsenai/wolof_tts/media?config=default&split=train&row_idx=-1&column=audio", nil)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("negative row_idx: %d", rec.Code)
	}
	// A caller cannot smuggle a URL: there is no parameter that takes one.
	rec = serve(router, "/api/v1/datasets/galsenai/wolof_tts/media?config=default&split=train&row_idx=0&column=audio&url=http://169.254.169.254/", nil)
	if rec.Code != http.StatusPartialContent || proxy.mediaCalls != 2 {
		t.Errorf("unexpected handling of extra url parameter: %d", rec.Code)
	}
}

func TestProxyRoutesWithoutServiceReturn503(t *testing.T) {
	router := proxyRouter(nil)
	for _, path := range []string{"splits", "size", "first-rows?config=a&split=b", "rows?config=a&split=b", "statistics?config=a&split=b", "media?config=a&split=b&row_idx=0&column=c"} {
		rec := serve(router, "/api/v1/datasets/galsenai/wolof_tts/"+path, nil)
		if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") == "" {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
}
