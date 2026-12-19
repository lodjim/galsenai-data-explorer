package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/catalog"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/db"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/testdb"
)

const catalogReadme = "---\nlicense: cc-by-4.0\n---\n# Wolof TTS\n\n<script>alert('x')</script>\n\n![chart](assets/chart.png)\n\n## Citation\n\n```bibtex\n@misc{galsenai2026,\n  title={Wolof TTS}\n}\n```\n"

func seedCatalog(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v\n%s", err, sql)
		}
	}
	exec(`INSERT INTO languages (code, name) VALUES ('wo', 'Wolof') ON CONFLICT DO NOTHING`)
	exec(`INSERT INTO datasets (namespace, name, description, task_categories, languages, modalities, license,
	        size_category, size_bytes, downloads, likes, featured, hidden, source, review_kind, review_config,
	        readme_markdown, tags, revision, last_modified)
	      VALUES
	      ('galsenai', 'wolof_tts', 'Wolof text-to-speech recordings', '{text-to-speech}', '{wo}', '{audio}', 'cc-by-4.0',
	        '10k_100k', 4750458731, 500, 10, true, false, 'galsenai', 'audio_transcription',
	        '{"kind":"audio_transcription","audio_column":"audio","prompt_column":null,"response_column":"text","label_column":null}',
	        $1, '{tts}', 'abc123', '2026-03-01T00:00:00Z'),
	      ('galsenai', 'french-wolof-translation', 'Parallel French and Wolof sentences', '{translation}', '{fr,wo}', '{text}', 'MIT',
	        '10k_100k', 3973962, 900, 5, false, false, 'galsenai', 'none',
	        '{"kind":"none","audio_column":null,"prompt_column":null,"response_column":null,"label_column":null}',
	        '', '{}', 'def456', '2026-01-01T00:00:00Z'),
	      ('community', 'wolof_corpus', 'Monolingual Wolof corpus', '{text-generation}', '{wo}', '{text}', 'cc0-1.0',
	        '100k_1m', NULL, 20, 30, false, false, 'community', 'none',
	        '{"kind":"none","audio_column":null,"prompt_column":null,"response_column":null,"label_column":null}',
	        '', '{}', NULL, '2026-05-01T00:00:00Z'),
	      ('galsenai', 'hidden_one', 'Removed from the Hub', '{other}', '{wo}', '{text}', 'mit',
	        'lt_1k', NULL, 1, 1, false, true, 'galsenai', 'none',
	        '{"kind":"none","audio_column":null,"prompt_column":null,"response_column":null,"label_column":null}',
	        '', '{}', NULL, '2026-06-01T00:00:00Z')`, catalogReadme)
	exec(`INSERT INTO dataset_configs (dataset_id, name, features)
	      SELECT id, 'default', $1::jsonb FROM datasets WHERE name = 'wolof_tts'`,
		`[{"name":"audio","dtype":{"audio":{"sampling_rate":16000}}},{"name":"text","dtype":"string"}]`)
	exec(`INSERT INTO dataset_splits (config_id, name, num_examples, num_bytes)
	      SELECT c.id, s.name, s.n, s.b FROM dataset_configs c JOIN datasets d ON d.id = c.dataset_id,
	        (VALUES ('test', 4001::bigint, 475541653::bigint), ('train', 36009::bigint, 4274917077::bigint)) AS s(name, n, b)
	      WHERE d.name = 'wolof_tts'`)
	exec(`INSERT INTO dataset_configs (dataset_id, name, features)
	      SELECT id, 'default', '[{"name":"french","dtype":"string"},{"name":"wolof","dtype":"string"}]'::jsonb FROM datasets WHERE name = 'hidden_one'`)
	exec(`INSERT INTO dataset_splits (config_id, name, num_examples)
	      SELECT c.id, 'train', 999 FROM dataset_configs c JOIN datasets d ON d.id = c.dataset_id WHERE d.name = 'hidden_one'`)
	exec(`INSERT INTO dataset_files (dataset_id, path, size_bytes, lfs)
	      SELECT id, f.path, f.size, f.lfs FROM datasets,
	        (VALUES ('README.md', 1200::bigint, false), ('data/train-00000-of-00001.parquet', 4274917077::bigint, true)) AS f(path, size, lfs)
	      WHERE name = 'wolof_tts'`)
	exec(`INSERT INTO dataset_quality (dataset_id, reviewed_rows, total_rows, coverage, approval_rate, wilson_lower_bound,
	        votes_good, votes_bad, votes_unsure, status)
	      SELECT id, 30, 40010, 0.00075, 0.9, 0.75, 27, 3, 2, 'verified' FROM datasets WHERE name = 'wolof_tts'`)
}

func newCatalogTestRouter(t *testing.T, pool *pgxpool.Pool) http.Handler {
	t.Helper()
	service, err := catalog.New(catalog.Config{Queries: db.New(pool), IPHashKey: strings.Repeat("k", 32)})
	if err != nil {
		t.Fatalf("catalog.New: %v", err)
	}
	return NewRouter(Options{
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		Catalog: service,
	})
}

func getJSON(t *testing.T, handler http.Handler, target string, wantStatus int, out any) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.RemoteAddr = "192.0.2.10:4321"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("GET %s = %d, want %d: %s", target, rec.Code, wantStatus, rec.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("decode %s: %v\n%s", target, err, rec.Body.String())
		}
	}
	return rec
}

func repoIDs(page catalog.Page) []string {
	ids := make([]string, 0, len(page.Items))
	for _, item := range page.Items {
		ids = append(ids, item.ID)
	}
	return ids
}

func TestCatalogListSearchFiltersAndPagination(t *testing.T) {
	pool := testdb.Open(t)
	seedCatalog(t, pool)
	router := newCatalogTestRouter(t, pool)

	cases := []struct {
		query string
		want  []string
	}{
		{"", []string{"community/wolof_corpus", "galsenai/wolof_tts", "galsenai/french-wolof-translation"}},
		{"sort=downloads", []string{"galsenai/french-wolof-translation", "galsenai/wolof_tts", "community/wolof_corpus"}},
		{"sort=likes", []string{"community/wolof_corpus", "galsenai/wolof_tts", "galsenai/french-wolof-translation"}},
		{"sort=name", []string{"galsenai/french-wolof-translation", "community/wolof_corpus", "galsenai/wolof_tts"}},
		// Prefix search over repo-name words and description; hidden datasets never match.
		{"q=wolof+tts", []string{"galsenai/wolof_tts"}},
		{"q=transl", []string{"galsenai/french-wolof-translation"}},
		{"q=RECORDINGS", []string{"galsenai/wolof_tts"}},
		{"q=hidden", []string{}},
		{"q=%25", []string{}},
		{"language=wo&modality=text", []string{"community/wolof_corpus", "galsenai/french-wolof-translation"}},
		{"language=wo&modality=text&source=community", []string{"community/wolof_corpus"}},
		{"language=fr&task=translation", []string{"galsenai/french-wolof-translation"}},
		{"task=translation&task=text-to-speech&sort=name", []string{"galsenai/french-wolof-translation", "galsenai/wolof_tts"}},
		{"license=mit", []string{"galsenai/french-wolof-translation"}},
		{"license=CC-BY-4.0,cc0-1.0&sort=name", []string{"community/wolof_corpus", "galsenai/wolof_tts"}},
		{"size=100k_1m", []string{"community/wolof_corpus"}},
		{"featured=true", []string{"galsenai/wolof_tts"}},
		{"featured=false&q=wolof&sort=name", []string{"galsenai/french-wolof-translation", "community/wolof_corpus"}},
		{"q=wolof&language=fr&modality=audio", []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			var page catalog.Page
			getJSON(t, router, "/api/v1/datasets?"+tc.query, http.StatusOK, &page)
			if got := repoIDs(page); strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("ids = %v, want %v", got, tc.want)
			}
			if page.Total != int64(len(tc.want)) {
				t.Fatalf("total = %d, want %d", page.Total, len(tc.want))
			}
		})
	}

	var page catalog.Page
	rec := getJSON(t, router, "/api/v1/datasets?per_page=2&page=2", http.StatusOK, &page)
	if page.Page != 2 || page.PerPage != 2 || page.Total != 3 || page.TotalPages != 2 || len(page.Items) != 1 {
		t.Fatalf("page 2 = %+v", page)
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "max-age=") {
		t.Fatalf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	getJSON(t, router, "/api/v1/datasets?per_page=2&page=9", http.StatusOK, &page)
	if page.Total != 3 || page.TotalPages != 2 || len(page.Items) != 0 {
		t.Fatalf("page past the end = %+v", page)
	}

	getJSON(t, router, "/api/v1/datasets?sort=name", http.StatusOK, &page)
	byID := map[string]catalog.DatasetSummary{}
	for _, item := range page.Items {
		byID[item.ID] = item
	}
	translation := byID["galsenai/french-wolof-translation"]
	if fmt.Sprint(translation.Languages) != "[{fr French} {wo Wolof}]" {
		t.Errorf("languages = %v", translation.Languages)
	}
	if translation.Quality.Status != "unrated" || translation.Quality.ApprovalRate != nil {
		t.Errorf("default quality = %+v", translation.Quality)
	}
	tts := byID["galsenai/wolof_tts"]
	if tts.Quality.Status != "verified" || tts.Quality.WilsonLowerBound == nil || *tts.Quality.WilsonLowerBound != 0.75 {
		t.Errorf("tts quality = %+v", tts.Quality)
	}
	if tts.SizeBytes == nil || tts.LastModified == nil || !tts.Featured || tts.ReviewKind != "audio_transcription" {
		t.Errorf("tts summary = %+v", tts)
	}
}

func TestCatalogListRejectsInvalidQuery(t *testing.T) {
	pool := testdb.Open(t)
	router := newCatalogTestRouter(t, pool)

	var envelope struct {
		Error struct {
			Code      string `json:"code"`
			RequestID string `json:"request_id"`
			Details   struct {
				Fields map[string]string `json:"fields"`
			} `json:"details"`
		} `json:"error"`
	}
	getJSON(t, router, "/api/v1/datasets?per_page=500&sort=random&language=wolof", http.StatusBadRequest, &envelope)
	if envelope.Error.Code != "invalid_query" || envelope.Error.RequestID == "" {
		t.Fatalf("envelope = %+v", envelope)
	}
	for _, field := range []string{"per_page", "sort", "language"} {
		if envelope.Error.Details.Fields[field] == "" {
			t.Errorf("missing field error for %s: %v", field, envelope.Error.Details.Fields)
		}
	}
}

func TestCatalogDetail(t *testing.T) {
	pool := testdb.Open(t)
	seedCatalog(t, pool)
	router := newCatalogTestRouter(t, pool)

	var detail catalog.DatasetDetail
	getJSON(t, router, "/api/v1/datasets/galsenai/wolof_tts", http.StatusOK, &detail)
	if detail.ID != "galsenai/wolof_tts" || detail.HFURL != "https://huggingface.co/datasets/galsenai/wolof_tts" {
		t.Fatalf("detail ids = %q %q", detail.ID, detail.HFURL)
	}
	if len(detail.Configs) != 1 || detail.Configs[0].Name != "default" {
		t.Fatalf("configs = %+v", detail.Configs)
	}
	cfg := detail.Configs[0]
	if len(cfg.Splits) != 2 || cfg.Splits[0].Name != "train" || cfg.Splits[0].NumExamples != 36009 || cfg.Splits[1].Name != "test" {
		t.Errorf("splits = %+v", cfg.Splits)
	}
	if len(cfg.Features) != 2 || cfg.Features[0].Type != "audio" || cfg.Features[1].Type != "string" {
		t.Errorf("features = %+v", cfg.Features)
	}
	if len(detail.Files) != 2 || detail.Files[1].DownloadURL != "/api/v1/datasets/galsenai/wolof_tts/download?file=data%2Ftrain-00000-of-00001.parquet" || !detail.Files[1].LFS {
		t.Errorf("files = %+v", detail.Files)
	}
	if strings.Contains(detail.ReadmeHTML, "<script") || !strings.Contains(detail.ReadmeHTML, `<h1 id="wolof-tts">Wolof TTS</h1>`) ||
		!strings.Contains(detail.ReadmeHTML, "https://huggingface.co/datasets/galsenai/wolof_tts/resolve/main/assets/chart.png") {
		t.Errorf("readme_html = %s", detail.ReadmeHTML)
	}
	if detail.ReadmeMarkdown != catalogReadme {
		t.Errorf("readme_markdown was modified")
	}
	if detail.Citation == nil || !strings.HasPrefix(*detail.Citation, "@misc{galsenai2026,") {
		t.Errorf("citation = %v", detail.Citation)
	}
	if detail.Quality.Status != "verified" || detail.CreatedAt.IsZero() || detail.UpdatedAt.IsZero() || len(detail.Tags) != 1 {
		t.Errorf("detail = %+v", detail)
	}

	var empty catalog.DatasetDetail
	getJSON(t, router, "/api/v1/datasets/community/wolof_corpus", http.StatusOK, &empty)
	if empty.Configs == nil || empty.Files == nil || empty.ReadmeHTML != "" || empty.Citation != nil || empty.Quality.TotalRows != 0 {
		t.Errorf("dataset without metadata = %+v", empty)
	}

	for _, target := range []string{"/api/v1/datasets/galsenai/hidden_one", "/api/v1/datasets/galsenai/does-not-exist"} {
		var envelope ErrorEnvelope
		getJSON(t, router, target, http.StatusNotFound, &envelope)
		if envelope.Error.Code != "dataset_not_found" || envelope.Error.RequestID == "" {
			t.Errorf("%s envelope = %+v", target, envelope)
		}
	}
	getJSON(t, router, "/api/v1/datasets/galsenai/"+url.PathEscape("bad name!"), http.StatusBadRequest, nil)
}

func TestCatalogFacetsAndStats(t *testing.T) {
	pool := testdb.Open(t)
	seedCatalog(t, pool)
	router := newCatalogTestRouter(t, pool)

	var facets catalog.Facets
	getJSON(t, router, "/api/v1/datasets/facets", http.StatusOK, &facets)
	if fmt.Sprint(facets.Languages) != "[{wo Wolof 3} {fr French 1}]" {
		t.Errorf("languages = %v", facets.Languages)
	}
	if fmt.Sprint(facets.Licenses) != "[{cc-by-4.0 CC BY 4.0 1} {cc0-1.0 CC0 1.0 1} {mit MIT 1}]" {
		t.Errorf("licenses = %v", facets.Licenses)
	}
	if fmt.Sprint(facets.Sizes) != "[{10k_100k 10K–100K rows 2} {100k_1m 100K–1M rows 1}]" {
		t.Errorf("sizes = %v", facets.Sizes)
	}
	if fmt.Sprint(facets.Modalities) != "[{text Text 2} {audio Audio 1}]" || len(facets.Tasks) != 3 || len(facets.Sources) != 2 {
		t.Errorf("facets = %+v", facets)
	}

	var stats catalog.Stats
	getJSON(t, router, "/api/v1/stats", http.StatusOK, &stats)
	if stats.TotalDatasets != 3 || stats.TotalRows != 40010 || stats.TotalLanguages != 2 || stats.TotalReviews != 0 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestCatalogDownloadRedirectsAndRecordsEvent(t *testing.T) {
	pool := testdb.Open(t)
	seedCatalog(t, pool)
	router := newCatalogTestRouter(t, pool)

	do := func(target string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.RemoteAddr = "192.0.2.10:4321"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	rec := do("/api/v1/datasets/galsenai/wolof_tts/download?file=data%2Ftrain-00000-of-00001.parquet")
	if rec.Code != http.StatusFound {
		t.Fatalf("download = %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "https://huggingface.co/datasets/galsenai/wolof_tts/resolve/main/data/train-00000-of-00001.parquet?download=true" {
		t.Fatalf("Location = %q", got)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}

	var (
		path, ipHash string
		bytes        int64
	)
	if err := pool.QueryRow(context.Background(), `SELECT file_path, bytes, ip_hash FROM download_events`).Scan(&path, &bytes, &ipHash); err != nil {
		t.Fatalf("read download event: %v", err)
	}
	if path != "data/train-00000-of-00001.parquet" || bytes != 4274917077 || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(ipHash) || strings.Contains(ipHash, "192.0.2.10") {
		t.Fatalf("event = %q %d %q", path, bytes, ipHash)
	}

	for _, target := range []string{
		"/api/v1/datasets/galsenai/wolof_tts/download",
		"/api/v1/datasets/galsenai/wolof_tts/download?file=",
		"/api/v1/datasets/galsenai/wolof_tts/download?file=missing.parquet",
		"/api/v1/datasets/galsenai/wolof_tts/download?file=..%2F..%2Fetc%2Fpasswd",
		"/api/v1/datasets/galsenai/wolof_tts/download?file=https%3A%2F%2Fevil.example%2Fx",
	} {
		rec := do(target)
		if rec.Code != http.StatusBadRequest || rec.Header().Get("Location") != "" || !strings.Contains(rec.Body.String(), `"invalid_file"`) {
			t.Errorf("%s = %d Location=%q %s", target, rec.Code, rec.Header().Get("Location"), rec.Body.String())
		}
	}
	if rec := do("/api/v1/datasets/galsenai/hidden_one/download?file=README.md"); rec.Code != http.StatusNotFound {
		t.Errorf("hidden dataset download = %d", rec.Code)
	}

	var events int
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM download_events`).Scan(&events)
	if events != 1 {
		t.Errorf("download events = %d, want 1 (rejected requests must not be recorded)", events)
	}
}

func TestCatalogRoutesUnavailableWithoutService(t *testing.T) {
	router := NewRouter(Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	for _, target := range []string{"/api/v1/datasets", "/api/v1/datasets/facets", "/api/v1/stats", "/api/v1/datasets/galsenai/wolof_tts"} {
		var envelope ErrorEnvelope
		rec := getJSON(t, router, target, http.StatusServiceUnavailable, &envelope)
		if envelope.Error.Code != "catalog_unavailable" || rec.Header().Get("Retry-After") == "" {
			t.Errorf("%s = %+v", target, envelope)
		}
	}
}

// TestCatalogListLatencyOn1000Datasets checks the GAL-10 budget (p95 < 200ms)
// for typical list requests against a 1,000-dataset catalog.
func TestCatalogListLatencyOn1000Datasets(t *testing.T) {
	if testing.Short() {
		t.Skip("latency test skipped in -short mode")
	}
	pool := testdb.Open(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO languages (code, name) VALUES ('wo', 'Wolof'), ('fr', 'French') ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO datasets (namespace, name, description, task_categories, languages, modalities, license,
		  size_category, downloads, likes, featured, source, last_modified)
		SELECT 'ns' || (i % 20), 'dataset_' || i,
		  'Synthetic dataset number ' || i || CASE WHEN i % 3 = 0 THEN ' with wolof speech' ELSE ' with french text' END,
		  CASE WHEN i % 2 = 0 THEN '{automatic-speech-recognition}'::text[] ELSE '{translation}'::text[] END,
		  CASE WHEN i % 3 = 0 THEN '{wo}'::text[] ELSE '{fr,wo}'::text[] END,
		  CASE WHEN i % 2 = 0 THEN '{audio}'::text[] ELSE '{text}'::text[] END,
		  (ARRAY['mit','cc-by-4.0','apache-2.0'])[1 + i % 3],
		  (ARRAY['lt_1k','1k_10k','10k_100k','100k_1m','gt_1m'])[1 + i % 5],
		  i * 7 % 1000, i % 50, i % 25 = 0, CASE WHEN i % 4 = 0 THEN 'community' ELSE 'galsenai' END,
		  now() - (i || ' hours')::interval
		FROM generate_series(1, 1000) AS i`); err != nil {
		t.Fatalf("seed 1000 datasets: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO dataset_configs (dataset_id, name) SELECT id, 'default' FROM datasets;
		INSERT INTO dataset_splits (config_id, name, num_examples) SELECT id, 'train', 1000 FROM dataset_configs;
		ANALYZE`); err != nil {
		t.Fatalf("seed splits: %v", err)
	}
	router := newCatalogTestRouter(t, pool)

	queries := []string{
		"", "sort=downloads", "sort=name&page=10", "q=wolof", "q=synthetic+dataset+5",
		"language=wo&modality=audio&task=automatic-speech-recognition", "license=mit&size=gt_1m&source=community",
		"featured=true&sort=likes", "q=french&language=fr&per_page=100",
	}
	// Warm up connections and plans.
	for _, q := range queries {
		getJSON(t, router, "/api/v1/datasets?"+q, http.StatusOK, nil)
	}
	var durations []time.Duration
	for round := 0; round < 10; round++ {
		for _, q := range queries {
			start := time.Now()
			getJSON(t, router, "/api/v1/datasets?"+q, http.StatusOK, nil)
			durations = append(durations, time.Since(start))
		}
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	p95 := durations[len(durations)*95/100]
	t.Logf("list p50=%s p95=%s max=%s over %d requests", durations[len(durations)/2], p95, durations[len(durations)-1], len(durations))
	if p95 > 200*time.Millisecond {
		t.Fatalf("p95 = %s, want < 200ms", p95)
	}
}
