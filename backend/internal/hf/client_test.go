package hf

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/logging"
)

func writeFixture(t *testing.T, w http.ResponseWriter, relative string) {
	t.Helper()
	//nolint:gosec // relative path always comes from the fixed repository testdata tree
	body, err := os.ReadFile(filepath.Join("testdata", relative))
	if err != nil {
		t.Errorf("read fixture %s: %v", relative, err)
		http.Error(w, "fixture missing", http.StatusInternalServerError)
		return
	}
	//nolint:gosec // serves trusted static test fixture bytes to the test client
	_, _ = w.Write(body)
}

func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		switch {
		case r.URL.Path == "/api/datasets":
			query := r.URL.Query()
			if query.Get("author") != "galsenai" || query.Get("full") != "true" {
				t.Errorf("list query = %v, want author=galsenai&full=true", query)
			}
			writeFixture(t, w, "org_datasets.json")
		case strings.HasPrefix(r.URL.Path, "/api/datasets/"):
			parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/datasets/"), "/")
			if len(parts) != 2 || parts[0] != "galsenai" {
				t.Errorf("unexpected detail path %q", r.URL.Path)
				http.NotFound(w, r)
				return
			}
			writeFixture(t, w, filepath.Join("datasets", parts[1], "detail.json"))
		case strings.HasPrefix(r.URL.Path, "/datasets/"):
			parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/datasets/"), "/")
			if len(parts) != 5 || parts[0] != "galsenai" || parts[2] != "raw" || parts[3] != "main" || parts[4] != "README.md" {
				t.Errorf("unexpected README path %q", r.URL.Path)
				http.NotFound(w, r)
				return
			}
			writeFixture(t, w, filepath.Join("datasets", parts[1], "readme.md"))
		case r.URL.Path == "/splits" || r.URL.Path == "/size":
			repo := r.URL.Query().Get("dataset")
			namespace, name, ok := strings.Cut(repo, "/")
			if !ok || namespace != "galsenai" {
				t.Errorf("unexpected dataset query %q", repo)
				http.NotFound(w, r)
				return
			}
			endpoint := strings.TrimPrefix(r.URL.Path, "/")
			writeFixture(t, w, filepath.Join("datasets", name, endpoint+".json"))
		case r.URL.Path == "/first-rows" || r.URL.Path == "/rows" || r.URL.Path == "/filter" || r.URL.Path == "/statistics":
			query := r.URL.Query()
			if query.Get("dataset") != "galsenai/french-wolof-translation" && r.URL.Path != "/statistics" {
				t.Errorf("unexpected server dataset %q", query.Get("dataset"))
			}
			if query.Get("dataset") == "galsenai/wolof-audio-data" && r.URL.Path != "/statistics" {
				t.Errorf("unexpected server dataset %q", query.Get("dataset"))
			}
			if query.Get("config") != "default" || query.Get("split") != "train" {
				t.Errorf("unexpected config/split query: %v", query)
			}
			if r.URL.Path == "/rows" && (query.Get("offset") != "0" || query.Get("length") != "2") {
				t.Errorf("unexpected rows pagination: %v", query)
			}
			if r.URL.Path == "/filter" {
				if query.Get("where") != "\"french\" LIKE '%Senegal%'" {
					t.Errorf("filter where = %q", query.Get("where"))
				}
				if query.Get("offset") != "0" || query.Get("length") != "2" {
					t.Errorf("unexpected filter pagination: %v", query)
				}
			}
			endpoint := strings.TrimPrefix(r.URL.Path, "/")
			writeFixture(t, w, filepath.Join("server", endpoint+".json"))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
		}
	})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func TestFixturesAllNineGalsenAIDatasets(t *testing.T) {
	t.Parallel()
	server := fixtureServer(t)
	client, err := NewClient(Config{HubBaseURL: server.URL, ServerBaseURL: server.URL})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	ctx := context.Background()
	datasets, err := client.ListOrgDatasets(ctx, "galsenai")
	if err != nil {
		t.Fatalf("ListOrgDatasets() error = %v", err)
	}
	if len(datasets) != 9 {
		t.Fatalf("ListOrgDatasets() returned %d datasets, want 9", len(datasets))
	}

	seen := make(map[string]bool, len(datasets))
	for _, listed := range datasets {
		if listed.ID == "" || listed.SHA == "" || listed.LastModified.IsZero() {
			t.Errorf("listed dataset missing core metadata: %+v", listed)
		}
		if seen[listed.ID] {
			t.Errorf("duplicate dataset id %q", listed.ID)
		}
		seen[listed.ID] = true

		detail, detailErr := client.GetDataset(ctx, listed.ID)
		if detailErr != nil {
			t.Errorf("GetDataset(%q) error = %v", listed.ID, detailErr)
			continue
		}
		if detail.ID != listed.ID {
			t.Errorf("GetDataset(%q).ID = %q", listed.ID, detail.ID)
		}
		if len(detail.CardData.DatasetInfo.Features) == 0 {
			t.Errorf("%s parsed zero card features", listed.ID)
		}
		if len(detail.CardData.DatasetInfo.Splits) == 0 {
			t.Errorf("%s parsed zero card splits", listed.ID)
		}
		if len(detail.Siblings) == 0 {
			t.Errorf("%s parsed zero siblings", listed.ID)
		}

		readme, readmeErr := client.GetReadme(ctx, listed.ID)
		if readmeErr != nil {
			t.Errorf("GetReadme(%q) error = %v", listed.ID, readmeErr)
		}
		rawReadme, readErr := os.ReadFile(filepath.Join("testdata", "datasets", strings.TrimPrefix(listed.ID, "galsenai/"), "readme.md"))
		if readErr != nil {
			t.Fatalf("read fixture README: %v", readErr)
		}
		if readme != string(rawReadme) {
			t.Errorf("%s README content mismatch: got %d bytes, want %d", listed.ID, len(readme), len(rawReadme))
		}

		splits, splitsErr := client.GetSplits(ctx, listed.ID)
		if splitsErr != nil {
			t.Errorf("GetSplits(%q) error = %v", listed.ID, splitsErr)
			continue
		}
		if len(splits.Splits) == 0 {
			t.Errorf("%s parsed zero splits", listed.ID)
		}
		if len(splits.Failed) != 0 {
			t.Errorf("%s unexpectedly has failed splits: %+v", listed.ID, splits.Failed)
		}

		size, sizeErr := client.GetSize(ctx, listed.ID)
		if sizeErr != nil {
			t.Errorf("GetSize(%q) error = %v", listed.ID, sizeErr)
			continue
		}
		if size.Size.Dataset.NumRows <= 0 {
			t.Errorf("%s size num_rows = %d, want > 0", listed.ID, size.Size.Dataset.NumRows)
		}
	}

	wantIDs := []string{
		"galsenai/wolof-audio-data",
		"galsenai/waxal_dataset",
		"galsenai/french-wolof-translation",
		"galsenai/wolof_corpus",
		"galsenai/wolof_tts",
		"galsenai/anta_women_tts",
		"galsenai/centralized_wolof_french_translation_data",
		"galsenai/english-wolof-smol-translation",
		"galsenai/WaxalNLP",
	}
	for _, id := range wantIDs {
		if !seen[id] {
			t.Errorf("missing expected dataset %q", id)
		}
	}

	detail, err := client.GetDataset(ctx, "galsenai/wolof-audio-data")
	if err != nil {
		t.Fatalf("GetDataset(wolof-audio-data) error = %v", err)
	}
	if detail.Downloads != 340 || detail.Likes != 7 {
		t.Errorf("downloads/likes = %d/%d, want 340/7", detail.Downloads, detail.Likes)
	}
	if detail.CardData.License != "apache-2.0" {
		t.Errorf("license = %q, want apache-2.0", detail.CardData.License)
	}
	if !strings.HasPrefix(detail.SHA, "c4786b6f") {
		t.Errorf("sha = %q, want prefix c4786b6f", detail.SHA)
	}
	if detail.LastModified.Year() != 2024 || detail.LastModified.Month() != time.December {
		t.Errorf("lastModified = %s", detail.LastModified)
	}
	if detail.Restricted() {
		t.Error("public dataset reported as restricted")
	}
	if len(detail.CardData.TaskCategories) != 1 || detail.CardData.TaskCategories[0] != "automatic-speech-recognition" {
		t.Errorf("task_categories = %v", detail.CardData.TaskCategories)
	}
}

func TestFixturesDatasetServerContent(t *testing.T) {
	t.Parallel()
	server := fixtureServer(t)
	client, err := NewClient(Config{HubBaseURL: server.URL, ServerBaseURL: server.URL})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	ctx := context.Background()
	const repo = "galsenai/french-wolof-translation"

	first, err := client.GetFirstRows(ctx, repo, "default", "train")
	if err != nil {
		t.Fatalf("GetFirstRows() error = %v", err)
	}
	if first.Dataset != repo || first.Config != "default" || first.Split != "train" {
		t.Errorf("unexpected first rows identity: %+v", first)
	}
	if len(first.Rows) != 2 || len(first.Features) != 3 || !first.Truncated {
		t.Errorf("unexpected first rows payload: rows=%d features=%d truncated=%v", len(first.Rows), len(first.Features), first.Truncated)
	}

	rows, err := client.GetRows(ctx, repo, "default", "train", 0, 2)
	if err != nil {
		t.Fatalf("GetRows() error = %v", err)
	}
	if rows.NumRowsTotal != 17777 || rows.NumRowsPerPage != 100 || len(rows.Rows) != 2 {
		t.Errorf("unexpected rows payload: %+v", rows)
	}
	var french string
	if unmarshalErr := json.Unmarshal(rows.Rows[0].Row["french"], &french); unmarshalErr != nil || french == "" {
		t.Errorf("row[0].french = %q, err=%v", french, unmarshalErr)
	}

	filtered, err := client.FilterRows(ctx, repo, "default", "train", `"french" LIKE '%Senegal%'`, 0, 2)
	if err != nil {
		t.Fatalf("FilterRows() error = %v", err)
	}
	if filtered.NumRowsTotal != 11 || len(filtered.Rows) != 2 {
		t.Errorf("unexpected filtered rows: total=%d rows=%d", filtered.NumRowsTotal, len(filtered.Rows))
	}

	stats, err := client.GetStatistics(ctx, "galsenai/wolof-audio-data", "default", "train")
	if err != nil {
		t.Fatalf("GetStatistics() error = %v", err)
	}
	if stats.NumExamples != 28807 || len(stats.Statistics) == 0 {
		t.Errorf("unexpected statistics: examples=%d columns=%d", stats.NumExamples, len(stats.Statistics))
	}
	if stats.Statistics[0].ColumnName == "" || len(stats.Statistics[0].ColumnStatistics) == 0 {
		t.Errorf("statistics column not decoded: %+v", stats.Statistics[0])
	}
}

func TestConditionalCachingWithETagAndLastModified(t *testing.T) {
	t.Parallel()
	const lastModified = "Wed, 21 Oct 2015 07:28:00 GMT"
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := calls.Add(1)
		switch call {
		case 1:
			w.Header().Set("ETag", `"v1"`)
			w.Header().Set("Last-Modified", lastModified)
			_ = json.NewEncoder(w).Encode(Dataset{ID: "galsenai/cached", Downloads: 1})
		case 2:
			if got := r.Header.Get("If-None-Match"); got != `"v1"` {
				t.Errorf("If-None-Match = %q, want \"v1\"", got)
			}
			if got := r.Header.Get("If-Modified-Since"); got != lastModified {
				t.Errorf("If-Modified-Since = %q, want %q", got, lastModified)
			}
			w.Header().Set("ETag", `"v1"`)
			w.WriteHeader(http.StatusNotModified)
		default:
			if got := r.Header.Get("If-None-Match"); got != `"v1"` {
				t.Errorf("third request If-None-Match = %q, want \"v1\"", got)
			}
			w.Header().Set("ETag", `"v2"`)
			_ = json.NewEncoder(w).Encode(Dataset{ID: "galsenai/cached", Downloads: 2})
		}
	}))
	defer server.Close()

	client, err := NewClient(Config{HubBaseURL: server.URL})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	ctx := context.Background()

	first, err := client.GetDataset(ctx, "galsenai/cached")
	if err != nil {
		t.Fatalf("first GetDataset() error = %v", err)
	}
	if first.Downloads != 1 {
		t.Errorf("first downloads = %d, want 1", first.Downloads)
	}
	second, err := client.GetDataset(ctx, "galsenai/cached")
	if err != nil {
		t.Fatalf("second GetDataset() error = %v", err)
	}
	if second.Downloads != 1 {
		t.Errorf("304 cache hit downloads = %d, want 1", second.Downloads)
	}
	third, err := client.GetDataset(ctx, "galsenai/cached")
	if err != nil {
		t.Fatalf("third GetDataset() error = %v", err)
	}
	if third.Downloads != 2 {
		t.Errorf("refreshed downloads = %d, want 2", third.Downloads)
	}
	if got := calls.Load(); got != 3 {
		t.Errorf("calls = %d, want 3", got)
	}
}

func TestRetryHonorsRetryAfterAndReturnsTypedError(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "2")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"message":"slow down please"}}`))
	}))
	defer server.Close()

	client, err := NewClient(Config{
		HubBaseURL:     server.URL,
		MaxAttempts:    3,
		BaseRetryDelay: time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	var sleeps []time.Duration
	client.sleep = func(ctx context.Context, delay time.Duration) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		sleeps = append(sleeps, delay)
		return nil
	}

	_, err = client.GetDataset(context.Background(), "galsenai/wolof_tts")
	if !IsRateLimited(err) {
		t.Fatalf("error = %v, want typed rate-limited error", err)
	}
	var hfErr *Error
	if !errors.As(err, &hfErr) {
		t.Fatalf("error = %T, want *hf.Error", err)
	}
	if hfErr.Kind != KindRateLimited || hfErr.StatusCode != http.StatusTooManyRequests {
		t.Errorf("error kind/status = %s/%d", hfErr.Kind, hfErr.StatusCode)
	}
	if hfErr.RetryAfter != 2*time.Second || RetryAfterFrom(err) != 2*time.Second {
		t.Errorf("RetryAfter = %s / %s, want 2s", hfErr.RetryAfter, RetryAfterFrom(err))
	}
	if !hfErr.Temporary() || !strings.Contains(hfErr.Message, "slow down please") {
		t.Errorf("unexpected typed error: %+v", hfErr)
	}
	if calls.Load() != 3 {
		t.Errorf("calls = %d, want 3", calls.Load())
	}
	if len(sleeps) != 2 || sleeps[0] != 2*time.Second || sleeps[1] != 2*time.Second {
		t.Errorf("sleeps = %v, want [2s 2s]", sleeps)
	}
}

func TestRetrySucceedsAfterServerErrorsWithBackoff(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		switch calls.Add(1) {
		case 1:
			http.Error(w, "upstream unavailable", http.StatusInternalServerError)
		case 2:
			http.Error(w, "bad gateway", http.StatusBadGateway)
		default:
			_ = json.NewEncoder(w).Encode(Dataset{ID: "galsenai/flaky", Downloads: 5})
		}
	}))
	defer server.Close()

	client, err := NewClient(Config{
		HubBaseURL:     server.URL,
		MaxAttempts:    3,
		BaseRetryDelay: 100 * time.Millisecond,
		MaxRetryDelay:  250 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	client.jitter = func() float64 { return 1 }
	var sleeps []time.Duration
	client.sleep = func(_ context.Context, delay time.Duration) error {
		sleeps = append(sleeps, delay)
		return nil
	}

	dataset, err := client.GetDataset(context.Background(), "galsenai/flaky")
	if err != nil {
		t.Fatalf("GetDataset() error = %v", err)
	}
	if dataset.Downloads != 5 || calls.Load() != 3 {
		t.Errorf("downloads = %d, calls = %d", dataset.Downloads, calls.Load())
	}
	if len(sleeps) != 2 || sleeps[0] != 100*time.Millisecond || sleeps[1] != 200*time.Millisecond {
		t.Errorf("backoff sleeps = %v, want [100ms 200ms]", sleeps)
	}
}

func TestPersistentServerErrorIsTyped(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("maintenance window"))
	}))
	defer server.Close()

	client, err := NewClient(Config{HubBaseURL: server.URL, MaxAttempts: 2, BaseRetryDelay: time.Millisecond})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	client.sleep = func(context.Context, time.Duration) error { return nil }

	_, err = client.GetDataset(context.Background(), "galsenai/wolof_tts")
	var hfErr *Error
	if !errors.As(err, &hfErr) || hfErr.Kind != KindServer || hfErr.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("error = %#v, want typed 503 server error", err)
	}
	if !hfErr.Temporary() || hfErr.Message != "maintenance window" {
		t.Errorf("unexpected typed error: %+v", hfErr)
	}
	if strings.Contains(err.Error(), "token") {
		t.Errorf("error unexpectedly mentions token: %v", err)
	}
}

func TestTimeoutIsTypedAndRetried(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		<-r.Context().Done()
	}))
	defer server.Close()

	client, err := NewClient(Config{
		HubBaseURL:     server.URL,
		Timeout:        25 * time.Millisecond,
		MaxAttempts:    2,
		BaseRetryDelay: time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	client.sleep = func(context.Context, time.Duration) error { return nil }

	start := time.Now()
	_, err = client.GetDataset(context.Background(), "galsenai/wolof_tts")
	if time.Since(start) > 2*time.Second {
		t.Fatalf("timeout retries took too long: %s", time.Since(start))
	}
	if !IsTimeout(err) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want typed timeout wrapping DeadlineExceeded", err)
	}
	var hfErr *Error
	if !errors.As(err, &hfErr) || !hfErr.Timeout() || !hfErr.Temporary() {
		t.Errorf("unexpected typed timeout: %+v", hfErr)
	}
	if got := calls.Load(); got != 2 {
		t.Errorf("calls = %d, want 2", got)
	}
}

func TestNonRetryableStatusMappings(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		status     int
		body       string
		wantKind   ErrorKind
		wantMsg    string
		wantHelper func(error) bool
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, body: `{"error":"bad token"}`, wantKind: KindUnauthorized, wantMsg: "bad token", wantHelper: IsUnauthorized},
		{name: "forbidden", status: http.StatusForbidden, body: `{"error":"private"}`, wantKind: KindForbidden, wantMsg: "private", wantHelper: IsForbidden},
		{name: "not found", status: http.StatusNotFound, body: `{"error":{"message":"repo missing"}}`, wantKind: KindNotFound, wantMsg: "repo missing", wantHelper: IsNotFound},
		{name: "bad request", status: http.StatusBadRequest, body: `{"message":"bad query"}`, wantKind: KindInvalidArgument, wantMsg: "bad query"},
		{name: "unprocessable", status: http.StatusUnprocessableEntity, body: "invalid   syntax", wantKind: KindInvalidArgument, wantMsg: "invalid syntax"},
		{name: "other client", status: http.StatusTeapot, body: "", wantKind: KindClient, wantMsg: "I'm a teapot"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			client, err := NewClient(Config{HubBaseURL: server.URL})
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			_, err = client.GetDataset(context.Background(), "galsenai/wolof_tts")
			var hfErr *Error
			if !errors.As(err, &hfErr) {
				t.Fatalf("error = %v, want *hf.Error", err)
			}
			if hfErr.Kind != tt.wantKind || hfErr.StatusCode != tt.status {
				t.Errorf("kind/status = %s/%d, want %s/%d", hfErr.Kind, hfErr.StatusCode, tt.wantKind, tt.status)
			}
			if hfErr.Message != tt.wantMsg {
				t.Errorf("message = %q, want %q", hfErr.Message, tt.wantMsg)
			}
			if hfErr.Temporary() {
				t.Error("non-retryable error reported Temporary() == true")
			}
			if tt.wantHelper != nil && !tt.wantHelper(err) {
				t.Errorf("helper did not classify %v", err)
			}
			if calls.Load() != 1 {
				t.Errorf("calls = %d, want 1", calls.Load())
			}
		})
	}
}

func TestDecodeErrorIsTyped(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":`))
	}))
	defer server.Close()
	client, err := NewClient(Config{HubBaseURL: server.URL})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	_, err = client.GetDataset(context.Background(), "galsenai/wolof_tts")
	var hfErr *Error
	if !errors.As(err, &hfErr) || hfErr.Kind != KindDecode {
		t.Fatalf("error = %v, want typed decode error", err)
	}
}

func TestTokenSentAndRedactedFromErrorsAndLogs(t *testing.T) {
	t.Parallel()
	const token = "hf_test_secret_token_123456"
	var calls atomic.Int32
	var sawBearer atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer "+token {
			sawBearer.Store(true)
		} else {
			t.Errorf("Authorization header = %q, want bearer token", r.Header.Get("Authorization"))
		}
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = fmt.Fprintf(w, `{"error":"token %s is throttled"}`, token)
			return
		}
		_ = json.NewEncoder(w).Encode(Dataset{ID: "galsenai/wolof_tts"})
	}))
	defer server.Close()

	var buf bytes.Buffer
	logger := logging.New(&buf, slog.LevelDebug, "hf_token", token)
	client, err := NewClient(Config{
		HubBaseURL:     server.URL,
		Token:          token,
		Logger:         logger,
		BaseRetryDelay: time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	client.sleep = func(context.Context, time.Duration) error { return nil }

	if _, callErr := client.GetDataset(context.Background(), "galsenai/wolof_tts"); callErr != nil {
		t.Fatalf("GetDataset() error = %v", callErr)
	}
	if !sawBearer.Load() {
		t.Fatal("token was not sent as a bearer header")
	}
	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2", calls.Load())
	}
	if strings.Contains(buf.String(), token) {
		t.Errorf("logs leaked token: %s", buf.String())
	}
	if !strings.Contains(buf.String(), redactedTokenReplacement) {
		t.Errorf("logs missing redaction marker: %s", buf.String())
	}

	// A terminal upstream error that echoes the token must also be redacted.
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprintf(w, `{"error":"bad token %s"}`, token)
	}))
	defer failing.Close()
	loggingClient, err := NewClient(Config{HubBaseURL: failing.URL, Token: token, MaxAttempts: 1})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	_, err = loggingClient.GetDataset(context.Background(), "galsenai/wolof_tts")
	if err == nil {
		t.Fatal("GetDataset() error = nil, want unauthorized error")
	}
	if strings.Contains(err.Error(), token) {
		t.Errorf("error leaked token: %v", err)
	}
	if !strings.Contains(err.Error(), redactedTokenReplacement) || !IsUnauthorized(err) {
		t.Errorf("unexpected redacted error: %v", err)
	}
}

func TestTokenNotSentWhenAbsent(t *testing.T) {
	t.Parallel()
	var sawAuthorization atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			sawAuthorization.Store(true)
		}
		_ = json.NewEncoder(w).Encode(Dataset{ID: "galsenai/wolof_tts"})
	}))
	defer server.Close()
	client, err := NewClient(Config{HubBaseURL: server.URL})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if _, callErr := client.GetDataset(context.Background(), "galsenai/wolof_tts"); callErr != nil {
		t.Fatalf("GetDataset() error = %v", callErr)
	}
	if sawAuthorization.Load() {
		t.Error("Authorization header sent without configured token")
	}
}

func TestInputValidation(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		calls.Add(1)
	}))
	defer server.Close()
	client, err := NewClient(Config{HubBaseURL: server.URL, ServerBaseURL: server.URL})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	ctx := context.Background()

	tests := []struct {
		name string
		call func() error
	}{
		{name: "list invalid author", call: func() error { _, err := client.ListOrgDatasets(ctx, "bad/name"); return err }},
		{name: "detail invalid repo", call: func() error { _, err := client.GetDataset(ctx, "missing-namespace"); return err }},
		{name: "readme invalid repo", call: func() error { _, err := client.GetReadme(ctx, "bad repo"); return err }},
		{name: "splits invalid repo", call: func() error { _, err := client.GetSplits(ctx, ""); return err }},
		{name: "size invalid repo", call: func() error { _, err := client.GetSize(ctx, "a/b/c"); return err }},
		{name: "first rows empty config", call: func() error {
			_, err := client.GetFirstRows(ctx, "galsenai/wolof_tts", "", "train")
			return err
		}},
		{name: "rows negative offset", call: func() error {
			_, err := client.GetRows(ctx, "galsenai/wolof_tts", "default", "train", -1, 10)
			return err
		}},
		{name: "rows zero length", call: func() error {
			_, err := client.GetRows(ctx, "galsenai/wolof_tts", "default", "train", 0, 0)
			return err
		}},
		{name: "rows excessive length", call: func() error {
			_, err := client.GetRows(ctx, "galsenai/wolof_tts", "default", "train", 0, 101)
			return err
		}},
		{name: "filter empty where", call: func() error {
			_, err := client.FilterRows(ctx, "galsenai/wolof_tts", "default", "train", "  ", 0, 10)
			return err
		}},
		{name: "statistics invalid split", call: func() error {
			_, err := client.GetStatistics(ctx, "galsenai/wolof_tts", "default", "bad\nsplit")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			var hfErr *Error
			if !errors.As(err, &hfErr) || hfErr.Kind != KindInvalidArgument {
				t.Errorf("error = %v, want typed invalid argument error", err)
			}
		})
	}
	if calls.Load() != 0 {
		t.Errorf("invalid inputs made %d HTTP requests, want 0", calls.Load())
	}
}

func TestConfigValidation(t *testing.T) {
	t.Parallel()
	const token = "hf_should_not_appear" //nolint:gosec // synthetic test value, not a credential
	tests := []struct {
		name string
		cfg  Config
	}{
		{name: "bad hub scheme", cfg: Config{HubBaseURL: "ftp://huggingface.co", Token: token}},
		{name: "hub userinfo", cfg: Config{HubBaseURL: "https://user:pass@huggingface.co", Token: token}}, //nolint:gosec // synthetic invalid URL for validation test
		{name: "hub query", cfg: Config{HubBaseURL: "https://huggingface.co?x=1", Token: token}},
		{name: "hub fragment", cfg: Config{HubBaseURL: "https://huggingface.co#frag", Token: token}},
		{name: "bad server url", cfg: Config{ServerBaseURL: "not a url", Token: token}},
		{name: "negative timeout", cfg: Config{Timeout: -time.Second}},
		{name: "negative base delay", cfg: Config{BaseRetryDelay: -time.Millisecond}},
		{name: "negative max delay", cfg: Config{MaxRetryDelay: -time.Millisecond}},
		{name: "zero max retry after", cfg: Config{MaxRetryAfter: -time.Second}},
		{name: "too many attempts", cfg: Config{MaxAttempts: 11}},
		{name: "negative attempts", cfg: Config{MaxAttempts: -1}},
		{name: "base delay above max", cfg: Config{BaseRetryDelay: time.Second, MaxRetryDelay: 500 * time.Millisecond}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewClient(tt.cfg)
			if err == nil {
				t.Fatal("NewClient() error = nil, want validation error")
			}
			if strings.Contains(err.Error(), token) || strings.Contains(err.Error(), "pass") {
				t.Errorf("config error leaked credential: %v", err)
			}
		})
	}
}

func TestParseRetryAfter(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, time.December, 19, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		raw  string
		want time.Duration
	}{
		{raw: "", want: 0},
		{raw: "3", want: 3 * time.Second},
		{raw: "0", want: 0},
		{raw: "-2", want: 0},
		{raw: "nonsense", want: 0},
		{raw: now.Add(45 * time.Second).Format(http.TimeFormat), want: 45 * time.Second},
		{raw: now.Add(-time.Minute).Format(http.TimeFormat), want: 0},
	}
	for _, tt := range tests {
		if got := parseRetryAfter(tt.raw, now); got != tt.want {
			t.Errorf("parseRetryAfter(%q) = %s, want %s", tt.raw, got, tt.want)
		}
	}
}

func TestWithQueryEscapesDataset(t *testing.T) {
	t.Parallel()
	base, err := url.Parse("https://example.test/base")
	if err != nil {
		t.Fatalf("parse base URL: %v", err)
	}
	client := &HTTPClient{serverURL: base}
	values := url.Values{}
	values.Set("dataset", "galsenai/wolof_tts")
	got := client.serverEndpoint("splits", values)
	want := "https://example.test/base/splits?dataset=galsenai%2Fwolof_tts"
	if got != want {
		t.Errorf("serverEndpoint() = %q, want %q", got, want)
	}
}
