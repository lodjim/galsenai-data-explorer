package catalogsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/db"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/testdb"
)

type syncEnv struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	client  *fixtureClient
	service *Service
	logs    *bytes.Buffer
}

func newSyncEnv(t *testing.T, configure func(*Config)) syncEnv {
	t.Helper()
	pool := testdb.Open(t)
	client := newFixtureClient(t)
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	cfg := Config{
		Pool:        pool,
		Queries:     db.New(pool),
		Client:      client,
		Logger:      logger,
		Interval:    6 * time.Hour,
		BaseContext: context.Background(),
	}
	if configure != nil {
		configure(&cfg)
	}
	service, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	t.Cleanup(func() {
		waitCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = service.Wait(waitCtx)
	})
	return syncEnv{pool: pool, queries: db.New(pool), client: client, service: service, logs: &logs}
}

func runSync(t *testing.T, svc *Service, trigger, target string) Run {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	run, err := svc.Run(ctx, trigger, target)
	if err != nil {
		t.Fatalf("Run(%q, %q) error = %v", trigger, target, err)
	}
	return run
}

func TestFirstRunImportsAllNineDatasets(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)

	run := runSync(t, env.service, TriggerManual, "")
	if run.Status != StatusSucceeded {
		t.Fatalf("status = %q, error_summary = %v", run.Status, run.ErrorSummary)
	}
	wantStats := Stats{Discovered: 9, Added: 9, Updated: 0, Unchanged: 0, Hidden: 0, Failed: 0}
	if run.Stats != wantStats {
		t.Fatalf("stats = %+v, want %+v", run.Stats, wantStats)
	}
	if run.FinishedAt == nil || run.DurationMS == nil || *run.DurationMS < 0 {
		t.Fatalf("finished_at=%v duration_ms=%v, want completed timing", run.FinishedAt, run.DurationMS)
	}
	if run.ErrorSummary != nil {
		t.Fatalf("error_summary = %q, want nil", *run.ErrorSummary)
	}
	if env.client.callCount("galsenai/wolof_tts") != 1 {
		t.Fatalf("detail calls for wolof_tts = %d, want 1", env.client.callCount("galsenai/wolof_tts"))
	}

	ctx := context.Background()
	all, err := env.queries.ListPublicDatasets(ctx, db.ListPublicDatasetsParams{Sort: "downloads", LimitCount: 50})
	if err != nil {
		t.Fatalf("ListPublicDatasets() error = %v", err)
	}
	if len(all) != 9 {
		t.Errorf("visible public datasets = %d, want 9", len(all))
	}
	count, err := env.queries.CountSyncRuns(ctx)
	if err != nil || count != 1 {
		t.Fatalf("CountSyncRuns() = %d, %v; want 1", count, err)
	}

	repo := "galsenai/wolof_tts"
	ns, name, _ := splitRepo(repo)
	got, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: ns, Name: name})
	if err != nil {
		t.Fatalf("GetDatasetByRepo(%s) error = %v", repo, err)
	}
	if got.Hidden || got.Source != "galsenai" {
		t.Fatalf("hidden=%v source=%q, want visible galsenai", got.Hidden, got.Source)
	}
	if got.License != "cc-by-4.0" || got.SizeCategory != "10k_100k" {
		t.Errorf("license=%q size_category=%q", got.License, got.SizeCategory)
	}
	if !got.SizeBytes.Valid || got.SizeBytes.Int64 != 4571561616 {
		t.Errorf("size_bytes = %+v, want 4571561616", got.SizeBytes)
	}
	if got.Downloads <= 0 || got.Likes <= 0 {
		t.Errorf("downloads=%d likes=%d, want fixture values", got.Downloads, got.Likes)
	}
	if !slices.Equal(got.TaskCategories, []string{"text-to-speech"}) ||
		!slices.Equal(got.Languages, []string{"wo"}) ||
		!slices.Equal(got.Modalities, []string{"text", "audio"}) {
		t.Errorf("tasks=%v languages=%v modalities=%v", got.TaskCategories, got.Languages, got.Modalities)
	}
	if !got.Revision.Valid || got.Revision.String == "" || !got.LastModified.Valid {
		t.Errorf("revision=%+v last_modified=%+v, want populated", got.Revision, got.LastModified)
	}
	if !strings.Contains(got.ReadmeMarkdown, "#") || !got.Description.Valid || got.Description.String == "" {
		t.Errorf("readme/description not stored")
	}
	if got.AutoReviewKind != "audio_transcription" || got.ReviewKind != "audio_transcription" {
		t.Errorf("auto_review_kind=%q review_kind=%q", got.AutoReviewKind, got.ReviewKind)
	}
	var cfg reviewConfigJSON
	if err = json.Unmarshal(got.AutoReviewConfig, &cfg); err != nil {
		t.Fatalf("decode auto_review_config: %v", err)
	}
	if cfg.Kind != "audio_transcription" || ptrValue(cfg.AudioColumn) != "audio" || ptrValue(cfg.ResponseColumn) != "text" {
		t.Errorf("review config = %s", got.AutoReviewConfig)
	}

	configs, err := env.queries.ListDatasetConfigs(ctx, got.ID)
	if err != nil || len(configs) != 1 || configs[0].Name != "default" {
		t.Fatalf("configs = %+v, err = %v; want one default config", configs, err)
	}
	splits, err := env.queries.ListDatasetSplits(ctx, got.ID)
	if err != nil || len(splits) != 2 {
		t.Fatalf("splits = %+v, err = %v; want 2 splits", splits, err)
	}
	for _, split := range splits {
		if split.NumExamples <= 0 {
			t.Errorf("split %q num_examples = %d, want > 0", split.Name, split.NumExamples)
		}
	}
	files, err := env.queries.ListDatasetFiles(ctx, got.ID)
	if err != nil || len(files) == 0 {
		t.Fatalf("files = %+v, err = %v; want files", files, err)
	}
	for _, file := range files {
		if file.Path == "README.md" || file.Path == ".gitattributes" {
			t.Errorf("metadata file %q stored in dataset_files", file.Path)
		}
	}

	waxal, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "WaxalNLP"})
	if err != nil {
		t.Fatalf("GetDatasetByRepo(WaxalNLP) error = %v", err)
	}
	if waxal.License != "unknown" || len(waxal.TaskCategories) != 0 || len(waxal.Languages) != 0 {
		t.Errorf("WaxalNLP fallbacks license=%q tasks=%v languages=%v", waxal.License, waxal.TaskCategories, waxal.Languages)
	}
	if waxal.AutoReviewKind != "audio_transcription" {
		t.Errorf("WaxalNLP auto_review_kind = %q", waxal.AutoReviewKind)
	}
	waxalSplits, err := env.queries.ListDatasetSplits(ctx, waxal.ID)
	if err != nil || len(waxalSplits) != 3 {
		t.Errorf("WaxalNLP splits = %d, err = %v; want 3", len(waxalSplits), err)
	}
}

func TestSecondRunIsIdempotent(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)
	first := runSync(t, env.service, TriggerManual, "")
	if first.Stats.Added != 9 {
		t.Fatalf("first run stats = %+v", first.Stats)
	}

	ctx := context.Background()
	before, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if err != nil {
		t.Fatalf("GetDatasetByRepo before: %v", err)
	}
	beforeConfigs, _ := env.queries.ListDatasetConfigs(ctx, before.ID)
	beforeFiles, _ := env.queries.ListDatasetFiles(ctx, before.ID)

	second := runSync(t, env.service, TriggerManual, "")
	if second.Status != StatusSucceeded {
		t.Fatalf("second status = %q, summary=%v", second.Status, second.ErrorSummary)
	}
	want := Stats{Discovered: 9, Added: 0, Updated: 0, Unchanged: 9, Hidden: 0, Failed: 0}
	if second.Stats != want {
		t.Fatalf("second stats = %+v, want %+v", second.Stats, want)
	}

	after, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if err != nil {
		t.Fatalf("GetDatasetByRepo after: %v", err)
	}
	if !after.UpdatedAt.Time.Equal(before.UpdatedAt.Time) {
		t.Errorf("updated_at changed on unchanged rerun: %v -> %v", before.UpdatedAt.Time, after.UpdatedAt.Time)
	}
	if !after.LastSyncedAt.Time.Equal(before.LastSyncedAt.Time) {
		t.Errorf("last_synced_at changed on unchanged rerun: %v -> %v", before.LastSyncedAt.Time, after.LastSyncedAt.Time)
	}
	afterConfigs, _ := env.queries.ListDatasetConfigs(ctx, after.ID)
	afterFiles, _ := env.queries.ListDatasetFiles(ctx, after.ID)
	if len(afterConfigs) != len(beforeConfigs) || afterConfigs[0].ID != beforeConfigs[0].ID {
		t.Errorf("configs changed on unchanged rerun: %+v -> %+v", beforeConfigs, afterConfigs)
	}
	if len(afterFiles) != len(beforeFiles) || afterFiles[0].ID != beforeFiles[0].ID {
		t.Errorf("files changed on unchanged rerun")
	}

	var datasetCount, configCount, splitCount, fileCount int64
	if err := env.pool.QueryRow(ctx, `SELECT count(*) FROM datasets`).Scan(&datasetCount); err != nil {
		t.Fatalf("count datasets: %v", err)
	}
	if err := env.pool.QueryRow(ctx, `SELECT count(*) FROM dataset_configs`).Scan(&configCount); err != nil {
		t.Fatalf("count configs: %v", err)
	}
	if err := env.pool.QueryRow(ctx, `SELECT count(*) FROM dataset_splits`).Scan(&splitCount); err != nil {
		t.Fatalf("count splits: %v", err)
	}
	if err := env.pool.QueryRow(ctx, `SELECT count(*) FROM dataset_files`).Scan(&fileCount); err != nil {
		t.Fatalf("count files: %v", err)
	}
	if datasetCount != 9 {
		t.Errorf("datasets = %d, want 9", datasetCount)
	}
	third := runSync(t, env.service, TriggerScheduled, "")
	if third.Stats.Unchanged != 9 || third.Stats.Added != 0 || third.Stats.Updated != 0 {
		t.Errorf("third stats = %+v", third.Stats)
	}
	var datasetCountAfter, configCountAfter, splitCountAfter, fileCountAfter int64
	_ = env.pool.QueryRow(ctx, `SELECT count(*) FROM datasets`).Scan(&datasetCountAfter)
	_ = env.pool.QueryRow(ctx, `SELECT count(*) FROM dataset_configs`).Scan(&configCountAfter)
	_ = env.pool.QueryRow(ctx, `SELECT count(*) FROM dataset_splits`).Scan(&splitCountAfter)
	_ = env.pool.QueryRow(ctx, `SELECT count(*) FROM dataset_files`).Scan(&fileCountAfter)
	if datasetCountAfter != datasetCount || configCountAfter != configCount ||
		splitCountAfter != splitCount || fileCountAfter != fileCount {
		t.Errorf("child row counts changed on rerun: datasets %d->%d configs %d->%d splits %d->%d files %d->%d",
			datasetCount, datasetCountAfter, configCount, configCountAfter,
			splitCount, splitCountAfter, fileCount, fileCountAfter)
	}
}

func TestRemovedAndPrivateDatasetsHiddenNotDeleted(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)
	ctx := context.Background()
	if _, err := env.pool.Exec(ctx, `
		INSERT INTO datasets (namespace, name, description, license, source) VALUES
			('galsenai', 'retired_dataset', 'Retired', 'mit', 'galsenai'),
			('community', 'community_keep', 'Community entry', 'mit', 'community')
	`); err != nil {
		t.Fatalf("seed extra datasets: %v", err)
	}

	first := runSync(t, env.service, TriggerManual, "")
	if first.Status != StatusSucceeded || first.Stats.Added != 9 || first.Stats.Hidden != 1 {
		t.Fatalf("first run = %+v, want 9 added and 1 hidden retired dataset", first)
	}
	var retiredHidden, communityHidden bool
	if err := env.pool.QueryRow(ctx, `SELECT hidden FROM datasets WHERE namespace='galsenai' AND name='retired_dataset'`).Scan(&retiredHidden); err != nil {
		t.Fatalf("read retired hidden: %v", err)
	}
	if err := env.pool.QueryRow(ctx, `SELECT hidden FROM datasets WHERE namespace='community' AND name='community_keep'`).Scan(&communityHidden); err != nil {
		t.Fatalf("read community hidden: %v", err)
	}
	if !retiredHidden || communityHidden {
		t.Errorf("retired hidden=%v community hidden=%v, want true/false", retiredHidden, communityHidden)
	}

	// Removing a repo from the org list hides it without deleting its row.
	set := loadFixtureSet(t)
	env.client.setOrder(removeRepo(set.order, "galsenai/wolof_tts"))
	second := runSync(t, env.service, TriggerManual, "")
	want := Stats{Discovered: 8, Added: 0, Updated: 0, Unchanged: 8, Hidden: 1, Failed: 0}
	if second.Status != StatusSucceeded || second.Stats != want {
		t.Fatalf("removal run = status %q stats %+v, want %+v", second.Status, second.Stats, want)
	}
	row, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if err != nil {
		t.Fatalf("hidden dataset was deleted: %v", err)
	}
	if !row.Hidden {
		t.Error("removed dataset hidden = false, want true")
	}

	// Reappearing repo becomes visible again and is counted as updated.
	env.client.setOrder(set.order)
	third := runSync(t, env.service, TriggerManual, "")
	want = Stats{Discovered: 9, Added: 0, Updated: 1, Unchanged: 8, Hidden: 0, Failed: 0}
	if third.Stats != want {
		t.Fatalf("reappear stats = %+v, want %+v", third.Stats, want)
	}
	row, err = env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if err != nil || row.Hidden {
		t.Fatalf("reappeared dataset hidden=%v err=%v, want visible", row.Hidden, err)
	}

	// Private and gated details hide the dataset.
	env.client.mutateDetail("galsenai/wolof_tts", func(d *hf.Dataset) { d.Private = true })
	privateRun := runSync(t, env.service, TriggerManual, "")
	want = Stats{Discovered: 9, Added: 0, Updated: 0, Unchanged: 8, Hidden: 1, Failed: 0}
	if privateRun.Stats != want {
		t.Fatalf("private stats = %+v, want %+v", privateRun.Stats, want)
	}
	row, _ = env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if !row.Hidden {
		t.Error("private dataset hidden = false, want true")
	}

	env.client.mutateDetail("galsenai/wolof_tts", func(d *hf.Dataset) {
		d.Private = false
		d.Gated = hf.GateStatus("auto")
	})
	gatedRun := runSync(t, env.service, TriggerManual, "")
	if gatedRun.Stats.Hidden != 0 || gatedRun.Stats.Unchanged != 8 || gatedRun.Stats.Failed != 0 || gatedRun.Status != StatusSucceeded {
		t.Fatalf("gated already-hidden run = %+v", gatedRun)
	}

	env.client.mutateDetail("galsenai/wolof_tts", func(d *hf.Dataset) { d.Gated = "" })
	restored := runSync(t, env.service, TriggerManual, "")
	want = Stats{Discovered: 9, Added: 0, Updated: 1, Unchanged: 8, Hidden: 0, Failed: 0}
	if restored.Stats != want {
		t.Fatalf("restored stats = %+v, want %+v", restored.Stats, want)
	}
	row, _ = env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if row.Hidden {
		t.Error("restored dataset hidden = true, want visible")
	}

	// A 404 detail response hides an existing dataset without failing the run.
	env.client.setGetError("galsenai/wolof_tts", upstreamNotFound())
	notFoundRun := runSync(t, env.service, TriggerManual, "")
	want = Stats{Discovered: 9, Added: 0, Updated: 0, Unchanged: 8, Hidden: 1, Failed: 0}
	if notFoundRun.Status != StatusSucceeded || notFoundRun.Stats != want {
		t.Fatalf("404 detail run = status %q stats %+v, want %+v", notFoundRun.Status, notFoundRun.Stats, want)
	}
	row, err = env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if err != nil || !row.Hidden {
		t.Fatalf("404 detail row hidden=%v err=%v, want hidden and retained", row.Hidden, err)
	}

	var total int64
	if err := env.pool.QueryRow(ctx, `SELECT count(*) FROM datasets`).Scan(&total); err != nil {
		t.Fatalf("count datasets: %v", err)
	}
	if total != 11 {
		t.Errorf("datasets total = %d, want 11 (9 imported + 2 preseeded; no deletes)", total)
	}
}

func TestPartialFailuresAreIsolatedLoggedAndCounted(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)
	env.client.setGetError("galsenai/anta_women_tts", upstreamServerError())
	env.client.setReadmeError("galsenai/wolof_tts", upstreamServerError())
	env.client.setSplitsError("galsenai/WaxalNLP", upstreamServerError())

	first := runSync(t, env.service, TriggerManual, "")
	want := Stats{Discovered: 9, Added: 7, Updated: 0, Unchanged: 0, Hidden: 0, Failed: 2}
	if first.Status != StatusPartial || first.Stats != want {
		t.Fatalf("partial run status=%q stats=%+v, want partial %+v", first.Status, first.Stats, want)
	}
	if first.ErrorSummary == nil ||
		!strings.Contains(*first.ErrorSummary, "galsenai/anta_women_tts") ||
		!strings.Contains(*first.ErrorSummary, "galsenai/wolof_tts") {
		t.Fatalf("error_summary = %v, want both repo contexts", first.ErrorSummary)
	}

	ctx := context.Background()
	if _, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "anta_women_tts"}); err == nil {
		t.Error("failed repo anta_women_tts was persisted")
	}
	if _, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"}); err == nil {
		t.Error("failed repo wolof_tts was persisted")
	}
	// Enrichment failure falls back to card metadata and still imports.
	waxal, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "WaxalNLP"})
	if err != nil {
		t.Fatalf("WaxalNLP missing after splits enrichment failure: %v", err)
	}
	splits, err := env.queries.ListDatasetSplits(ctx, waxal.ID)
	if err != nil || len(splits) != 3 {
		t.Errorf("WaxalNLP fallback splits = %d, err = %v; want 3 from cardData", len(splits), err)
	}

	logOutput := env.logs.String()
	if !strings.Contains(logOutput, `"msg":"catalog sync dataset error"`) ||
		!strings.Contains(logOutput, `"repo":"galsenai/anta_women_tts"`) ||
		!strings.Contains(logOutput, `"repo":"galsenai/wolof_tts"`) {
		t.Errorf("logs missing repo-context errors: %s", logOutput)
	}
	if !strings.Contains(logOutput, `"msg":"catalog sync enrichment failed"`) ||
		!strings.Contains(logOutput, `"repo":"galsenai/WaxalNLP"`) {
		t.Errorf("logs missing enrichment warning with repo context: %s", logOutput)
	}

	env.client.setGetError("galsenai/anta_women_tts", nil)
	env.client.setReadmeError("galsenai/wolof_tts", nil)
	second := runSync(t, env.service, TriggerManual, "")
	want = Stats{Discovered: 9, Added: 2, Updated: 0, Unchanged: 7, Hidden: 0, Failed: 0}
	if second.Status != StatusSucceeded || second.Stats != want {
		t.Fatalf("recovery run status=%q stats=%+v, want succeeded %+v", second.Status, second.Stats, want)
	}
	for _, name := range []string{"anta_women_tts", "wolof_tts"} {
		if _, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: name}); err != nil {
			t.Errorf("recovered repo %s not persisted: %v", name, err)
		}
	}
}

func TestTransientDetailErrorKeepsExistingVisibleDataset(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)
	if run := runSync(t, env.service, TriggerManual, ""); run.Stats.Added != 9 {
		t.Fatalf("initial import stats = %+v", run.Stats)
	}
	env.client.setGetError("galsenai/wolof_tts", upstreamServerError())
	run := runSync(t, env.service, TriggerManual, "")
	want := Stats{Discovered: 9, Added: 0, Updated: 0, Unchanged: 8, Hidden: 0, Failed: 1}
	if run.Status != StatusPartial || run.Stats != want {
		t.Fatalf("transient detail failure status=%q stats=%+v, want partial %+v", run.Status, run.Stats, want)
	}
	ctx := context.Background()
	row, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if err != nil || row.Hidden {
		t.Fatalf("transient failure hidden=%v err=%v, want still visible", row.Hidden, err)
	}
}

func TestListFailureFailsRunWithoutHidingCatalog(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)
	env.client.setListError(upstreamServerError())
	run := runSync(t, env.service, TriggerScheduled, "")
	if run.Status != StatusFailed || run.Stats.Failed != 1 || run.Stats.Discovered != 0 {
		t.Fatalf("list failure run = status %q stats %+v, want failed 1", run.Status, run.Stats)
	}
	if run.ErrorSummary == nil || !strings.Contains(*run.ErrorSummary, "list org datasets") {
		t.Errorf("error_summary = %v", run.ErrorSummary)
	}
}

func TestManualReviewOverrideAndFeaturedSurviveUpdates(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)
	if run := runSync(t, env.service, TriggerManual, ""); run.Stats.Added != 9 {
		t.Fatalf("initial stats = %+v", run.Stats)
	}
	ctx := context.Background()
	if _, err := env.pool.Exec(ctx, `
		UPDATE datasets
		SET featured = true,
		    review_override = true,
		    review_kind = 'translation',
		    review_config = '{"kind":"translation","audio_column":null,"prompt_column":"wo","response_column":"fr","label_column":null}'::jsonb,
		    hidden = true
		WHERE namespace = 'galsenai' AND name = 'wolof_tts'
	`); err != nil {
		t.Fatalf("set override: %v", err)
	}
	before, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if err != nil {
		t.Fatalf("read before: %v", err)
	}
	beforeConfigs, _ := env.queries.ListDatasetConfigs(ctx, before.ID)
	otherBefore, _ := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "anta_women_tts"})
	otherConfigsBefore, _ := env.queries.ListDatasetConfigs(ctx, otherBefore.ID)

	env.client.mutateDetail("galsenai/wolof_tts", func(d *hf.Dataset) {
		d.Description = "Updated description from Hub"
		d.Downloads += 100
		d.SHA = "fedcba9876543210fedcba9876543210fedcba98"
		d.Siblings = append(d.Siblings, hf.Sibling{RFilename: "data/extra.parquet", Size: 42})
	})
	env.client.mutateSize("galsenai/wolof_tts", func(size *hf.SizeResponse) {
		if len(size.Size.Splits) > 0 {
			size.Size.Splits[0].NumRows++
		}
	})
	env.client.setReadme("galsenai/wolof_tts", "# Updated README\n")

	run := runSync(t, env.service, TriggerManual, "")
	want := Stats{Discovered: 9, Added: 0, Updated: 1, Unchanged: 8, Hidden: 0, Failed: 0}
	if run.Status != StatusSucceeded || run.Stats != want {
		t.Fatalf("update run status=%q stats=%+v, want succeeded %+v", run.Status, run.Stats, want)
	}
	after, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if err != nil {
		t.Fatalf("read after: %v", err)
	}
	if !after.Description.Valid || after.Description.String != "Updated description from Hub" || after.Downloads != before.Downloads+100 {
		t.Errorf("description/downloads not updated: %+v %d", after.Description, after.Downloads)
	}
	if after.ReadmeMarkdown != "# Updated README\n" || after.Revision.String != "fedcba9876543210fedcba9876543210fedcba98" {
		t.Errorf("readme/revision not updated")
	}
	if !after.Featured || !after.ReviewOverride {
		t.Errorf("featured=%v review_override=%v, want preserved", after.Featured, after.ReviewOverride)
	}
	if after.Hidden {
		t.Error("hidden = true after reappearing update, want false")
	}
	if after.ReviewKind != "translation" || !jsonEqual(after.ReviewConfig,
		[]byte(`{"kind":"translation","audio_column":null,"prompt_column":"wo","response_column":"fr","label_column":null}`)) {
		t.Errorf("manual override changed: kind=%q config=%s", after.ReviewKind, after.ReviewConfig)
	}
	if after.AutoReviewKind != "audio_transcription" || !strings.Contains(string(after.AutoReviewConfig), "audio_transcription") {
		t.Errorf("auto review not refreshed: kind=%q config=%s", after.AutoReviewKind, after.AutoReviewConfig)
	}
	afterConfigs, _ := env.queries.ListDatasetConfigs(ctx, after.ID)
	if len(afterConfigs) != len(beforeConfigs) || afterConfigs[0].ID == beforeConfigs[0].ID {
		t.Errorf("changed dataset configs not replaced: before=%+v after=%+v", beforeConfigs, afterConfigs)
	}
	files, _ := env.queries.ListDatasetFiles(ctx, after.ID)
	foundExtra := false
	for _, file := range files {
		if file.Path == "data/extra.parquet" && file.SizeBytes == 42 {
			foundExtra = true
		}
	}
	if !foundExtra {
		t.Errorf("new sibling not persisted in files: %+v", files)
	}
	otherAfter, _ := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "anta_women_tts"})
	otherConfigsAfter, _ := env.queries.ListDatasetConfigs(ctx, otherAfter.ID)
	if len(otherConfigsAfter) != 1 || otherConfigsAfter[0].ID != otherConfigsBefore[0].ID {
		t.Errorf("unchanged dataset children were rewritten")
	}
}

func TestTargetedDatasetResync(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)
	runSync(t, env.service, TriggerManual, "")
	ctx := context.Background()

	env.client.mutateDetail("galsenai/anta_women_tts", func(d *hf.Dataset) { d.Downloads += 7 })
	env.client.setOrder(removeRepo(loadFixtureSet(t).order, "galsenai/wolof_tts"))

	run := runSync(t, env.service, TriggerDatasetResync, "galsenai/anta_women_tts")
	want := Stats{Discovered: 1, Added: 0, Updated: 1, Unchanged: 0, Hidden: 0, Failed: 0}
	if run.Status != StatusSucceeded || run.Stats != want || run.Trigger != TriggerDatasetResync {
		t.Fatalf("resync run = %+v, want updated 1", run)
	}
	var targetRepo string
	if err := env.pool.QueryRow(ctx, `SELECT target_repo FROM sync_runs WHERE id = $1`, run.ID).Scan(&targetRepo); err != nil {
		t.Fatalf("read target_repo: %v", err)
	}
	if targetRepo != "galsenai/anta_women_tts" {
		t.Errorf("target_repo = %q", targetRepo)
	}
	// Resync must not hide other repos removed from the org list.
	removed, err := env.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: "galsenai", Name: "wolof_tts"})
	if err != nil || removed.Hidden {
		t.Errorf("resync hid unrelated dataset: hidden=%v err=%v", removed.Hidden, err)
	}

	if _, err := env.service.Run(ctx, TriggerDatasetResync, "galsenai/missing"); !errors.Is(err, ErrDatasetNotFound) {
		t.Errorf("missing resync error = %v, want ErrDatasetNotFound", err)
	}
	if _, err := env.service.Run(ctx, TriggerDatasetResync, "bad repo/name"); err == nil {
		t.Error("invalid resync target error = nil, want validation error")
	}
}

func TestAdvisoryLockPreventsConcurrentSyncs(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)
	entered, release := env.client.blockOn("galsenai/wolof_tts")
	defer release()

	ctx := context.Background()
	started, err := env.service.Start(ctx, TriggerManual, "")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if started.Status != StatusRunning || started.FinishedAt != nil {
		t.Fatalf("started run = %+v, want running", started)
	}
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("background sync never reached blocked dataset")
	}

	if _, err = env.service.Start(ctx, TriggerManual, ""); !errors.Is(err, ErrSyncRunning) {
		t.Errorf("second Start error = %v, want ErrSyncRunning", err)
	}
	if _, err = env.service.Run(ctx, TriggerScheduled, ""); !errors.Is(err, ErrSyncRunning) {
		t.Errorf("concurrent Run error = %v, want ErrSyncRunning", err)
	}

	status, err := env.service.Status(ctx)
	if err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if !status.Running || status.CurrentRun == nil || status.CurrentRun.ID != started.ID {
		t.Errorf("running status = %+v, want current run %s", status, started.ID)
	}
	if status.LastRun != nil {
		t.Errorf("last_run = %+v while first run still running, want nil", status.LastRun)
	}

	release()
	waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err = env.service.Wait(waitCtx); err != nil {
		t.Fatalf("Wait() error = %v", err)
	}
	status, err = env.service.Status(ctx)
	if err != nil {
		t.Fatalf("Status() after completion error = %v", err)
	}
	if status.Running || status.CurrentRun != nil || status.LastRun == nil {
		t.Fatalf("completed status = %+v", status)
	}
	if status.LastRun.ID != started.ID || status.LastRun.Status != StatusSucceeded {
		t.Errorf("last_run = %+v, want succeeded run %s", status.LastRun, started.ID)
	}
	runs, total, err := env.service.ListRuns(ctx, 10, 0)
	if err != nil || total != 1 || len(runs) != 1 {
		t.Fatalf("ListRuns = %d rows (total %d), err = %v; want only one run", len(runs), total, err)
	}
	want := Stats{Discovered: 9, Added: 9, Updated: 0, Unchanged: 0, Hidden: 0, Failed: 0}
	if runs[0].Stats != want {
		t.Errorf("background run stats = %+v, want %+v", runs[0].Stats, want)
	}
}

func TestStatusListRunsAndSchedulePrediction(t *testing.T) {
	t.Parallel()
	var nowValue time.Time
	env := newSyncEnv(t, func(cfg *Config) {
		cfg.Now = func() time.Time { return nowValue }
	})
	ctx := context.Background()

	empty, err := env.service.Status(ctx)
	if err != nil {
		t.Fatalf("empty Status() error = %v", err)
	}
	if empty.Running || empty.CurrentRun != nil || empty.LastRun != nil || empty.NextScheduledAt != nil {
		t.Fatalf("empty status = %+v, want all nil/false", empty)
	}
	runs, total, err := env.service.ListRuns(ctx, 0, 0)
	if err != nil || total != 0 || len(runs) != 0 {
		t.Fatalf("empty ListRuns = %v total %d err %v, want empty slice", runs, total, err)
	}

	nowValue = time.Now()
	scheduled := runSync(t, env.service, TriggerScheduled, "")
	status, err := env.service.Status(ctx)
	if err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if status.LastRun == nil || status.LastRun.ID != scheduled.ID {
		t.Fatalf("last_run = %+v, want %s", status.LastRun, scheduled.ID)
	}
	if status.NextScheduledAt == nil || !status.NextScheduledAt.Equal(scheduled.StartedAt.Add(6*time.Hour)) {
		t.Errorf("next_scheduled_at = %v, want %v", status.NextScheduledAt, scheduled.StartedAt.Add(6*time.Hour))
	}

	manual := runSync(t, env.service, TriggerManual, "")
	runs, total, err = env.service.ListRuns(ctx, 1, 0)
	if err != nil || total != 2 || len(runs) != 1 || runs[0].ID != manual.ID {
		t.Fatalf("ListRuns(1,0) = %+v total %d err %v, want newest manual run", runs, total, err)
	}
	runs, total, err = env.service.ListRuns(ctx, 1, 1)
	if err != nil || total != 2 || len(runs) != 1 || runs[0].ID != scheduled.ID {
		t.Fatalf("ListRuns(1,1) = %+v total %d err %v, want scheduled run", runs, total, err)
	}
	if _, _, err := env.service.ListRuns(ctx, 101, 0); err == nil {
		t.Error("ListRuns(101,0) error = nil, want limit validation error")
	}
	if _, _, err := env.service.ListRuns(ctx, 10, -1); err == nil {
		t.Error("ListRuns(10,-1) error = nil, want offset validation error")
	}

	// Manual run does not move the next scheduled time.
	status, _ = env.service.Status(ctx)
	if status.NextScheduledAt == nil || !status.NextScheduledAt.Equal(scheduled.StartedAt.Add(6*time.Hour)) {
		t.Errorf("manual run changed next_scheduled_at: %v", status.NextScheduledAt)
	}
	nowValue = scheduled.StartedAt.Add(7 * time.Hour)
	status, _ = env.service.Status(ctx)
	if status.NextScheduledAt != nil {
		t.Errorf("overdue next_scheduled_at = %v, want nil", status.NextScheduledAt)
	}
}

func TestStaleRunningRunIsAbandonedOnNextRun(t *testing.T) {
	t.Parallel()
	env := newSyncEnv(t, nil)
	ctx := context.Background()
	stale, err := env.queries.CreateSyncRun(ctx, db.CreateSyncRunParams{Trigger: TriggerScheduled})
	if err != nil {
		t.Fatalf("create stale run: %v", err)
	}
	if _, err = env.pool.Exec(ctx, `UPDATE sync_runs SET started_at = now() - interval '10 minutes' WHERE id = $1`, stale.ID); err != nil {
		t.Fatalf("age stale run: %v", err)
	}
	run := runSync(t, env.service, TriggerManual, "")
	if run.ID == stale.ID.String() || run.Status != StatusSucceeded {
		t.Fatalf("new run = %+v", run)
	}
	old, err := env.queries.GetSyncRunByID(ctx, stale.ID)
	if err != nil {
		t.Fatalf("get stale run: %v", err)
	}
	if old.Status != StatusFailed || !old.ErrorSummary.Valid || !strings.Contains(old.ErrorSummary.String, "abandoned") {
		t.Errorf("stale run = status %q summary %+v, want failed/abandoned", old.Status, old.ErrorSummary)
	}
}

type fakeRunner struct {
	calls chan struct{}
	run   Run
	err   error
}

func (f *fakeRunner) Run(_ context.Context, trigger, _ string) (Run, error) {
	if f.calls != nil {
		select {
		case f.calls <- struct{}{}:
		default:
		}
	}
	run := f.run
	if run.Trigger == "" {
		run.Trigger = trigger
	}
	return run, f.err
}

func TestScheduleRunsOnStartAndStopsOnCancel(t *testing.T) {
	t.Parallel()
	calls := make(chan struct{}, 4)
	runner := &fakeRunner{calls: calls, run: Run{ID: "run-1", Status: StatusSucceeded, Stats: Stats{Discovered: 1}}}
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- Schedule(ctx, runner, time.Hour, true, logger)
	}()
	select {
	case <-calls:
	case <-time.After(time.Second):
		t.Fatal("runOnStart schedule did not run immediately")
	}
	cancel()
	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Schedule() error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Schedule did not stop after cancellation")
	}
	if !strings.Contains(logs.String(), `"msg":"catalog sync run finished"`) {
		t.Errorf("schedule logs missing completion line: %s", logs.String())
	}
}

func TestScheduleWaitsForInterval(t *testing.T) {
	t.Parallel()
	calls := make(chan struct{}, 4)
	runner := &fakeRunner{calls: calls}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- Schedule(ctx, runner, 15*time.Millisecond, false, nil)
	}()
	select {
	case <-calls:
	case <-time.After(2 * time.Second):
		t.Fatal("interval schedule did not fire")
	}
	cancel()
	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Schedule() error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("schedule did not stop")
	}
}

func TestScheduleValidatesArguments(t *testing.T) {
	t.Parallel()
	if err := Schedule(context.Background(), nil, time.Hour, true, nil); err == nil {
		t.Error("Schedule(nil runner) error = nil")
	}
	if err := Schedule(context.Background(), &fakeRunner{}, 0, true, nil); err == nil {
		t.Error("Schedule(zero interval) error = nil")
	}
}

func TestRunValidationRejectsBadInputs(t *testing.T) {
	t.Parallel()
	service := &Service{}
	ctx := context.Background()
	if _, err := service.Run(ctx, "bogus", ""); err == nil {
		t.Error("Run(bogus trigger) error = nil")
	}
	if _, err := service.Run(ctx, TriggerManual, "galsenai/wolof_tts"); err == nil {
		t.Error("Run(manual with target) error = nil")
	}
	if _, err := service.Run(ctx, TriggerDatasetResync, ""); err == nil {
		t.Error("Run(dataset_resync without target) error = nil")
	}
}

func removeRepo(order []string, repo string) []string {
	out := make([]string, 0, len(order))
	for _, item := range order {
		if item != repo {
			out = append(out, item)
		}
	}
	return out
}
