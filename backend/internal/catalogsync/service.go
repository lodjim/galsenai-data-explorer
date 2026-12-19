// Package catalogsync synchronizes the GalsenAI Hugging Face catalog into Postgres.
package catalogsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/db"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
)

const (
	// TriggerScheduled marks a sync started by the worker timer.
	TriggerScheduled = "scheduled"
	// TriggerManual marks a sync started by an admin request.
	TriggerManual = "manual"
	// TriggerDatasetResync marks a single-dataset refresh.
	TriggerDatasetResync = "dataset_resync"

	// StatusRunning means the sync run is currently executing.
	StatusRunning = "running"
	// StatusSucceeded means every discovered dataset was processed without errors.
	StatusSucceeded = "succeeded"
	// StatusPartial means some datasets failed while others were synchronized.
	StatusPartial = "partial"
	// StatusFailed means the run failed or no repository completed.
	StatusFailed = "failed"

	advisoryLockKey       int64 = 0x47414c53454e4149
	defaultAuthor               = "galsenai"
	defaultInterval             = 6 * time.Hour
	defaultSyncLimit            = 20
	maxSyncLimit                = 100
	maxErrorSummaryLength       = 4000
)

var (
	// ErrSyncRunning is returned when another catalog sync holds the Postgres advisory lock.
	ErrSyncRunning = errors.New("catalog sync is already running")
	// ErrDatasetNotFound is returned when a targeted resync names a dataset missing from the catalog.
	ErrDatasetNotFound = errors.New("dataset not found")
)

// Stats holds the counters persisted for one sync run.
type Stats struct {
	Discovered int64 `json:"discovered"`
	Added      int64 `json:"added"`
	Updated    int64 `json:"updated"`
	Unchanged  int64 `json:"unchanged"`
	Hidden     int64 `json:"hidden"`
	Failed     int64 `json:"failed"`
}

// Run is the API representation of a persisted sync run.
type Run struct {
	ID           string     `json:"id"`
	Trigger      string     `json:"trigger"`
	Status       string     `json:"status"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	DurationMS   *int64     `json:"duration_ms"`
	Stats        Stats      `json:"stats"`
	ErrorSummary *string    `json:"error_summary"`
}

// Status is the admin sync status payload.
type Status struct {
	Running         bool       `json:"running"`
	CurrentRun      *Run       `json:"current_run"`
	LastRun         *Run       `json:"last_run"`
	NextScheduledAt *time.Time `json:"next_scheduled_at"`
}

// Config configures a sync Service.
type Config struct {
	Pool        *pgxpool.Pool
	Queries     *db.Queries
	Client      hf.Client
	Logger      *slog.Logger
	Interval    time.Duration
	Author      string
	Now         func() time.Time
	BaseContext context.Context
}

// Service runs catalog syncs and exposes their persisted state.
type Service struct {
	pool      *pgxpool.Pool
	queries   *db.Queries
	client    hf.Client
	logger    *slog.Logger
	interval  time.Duration
	author    string
	now       func() time.Time
	baseCtx   context.Context
	waitGroup sync.WaitGroup
}

var _ Runner = (*Service)(nil)

// New validates cfg and creates a sync service.
func New(cfg Config) (*Service, error) {
	if cfg.Pool == nil {
		return nil, errors.New("catalogsync: postgres pool is required")
	}
	if cfg.Client == nil {
		return nil, errors.New("catalogsync: hugging face client is required")
	}
	queries := cfg.Queries
	if queries == nil {
		queries = db.New(cfg.Pool)
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	interval := cfg.Interval
	if interval == 0 {
		interval = defaultInterval
	}
	if interval < 0 {
		return nil, errors.New("catalogsync: interval must be positive")
	}
	author := strings.TrimSpace(cfg.Author)
	if author == "" {
		author = defaultAuthor
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	baseCtx := cfg.BaseContext
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	return &Service{
		pool:     cfg.Pool,
		queries:  queries,
		client:   cfg.Client,
		logger:   logger,
		interval: interval,
		author:   author,
		now:      now,
		baseCtx:  baseCtx,
	}, nil
}

// Run executes a sync synchronously and returns the finalized run.
func (s *Service) Run(ctx context.Context, trigger, targetRepo string) (Run, error) {
	if err := validateRunInput(trigger, targetRepo); err != nil {
		return Run{}, err
	}
	if targetRepo != "" {
		if err := s.ensureDatasetExists(ctx, targetRepo); err != nil {
			return Run{}, err
		}
	}
	conn, err := s.acquireLock(ctx)
	if err != nil {
		return Run{}, err
	}
	defer s.releaseLock(conn)

	runRow, err := s.beginRun(ctx, trigger, targetRepo)
	if err != nil {
		return Run{}, err
	}
	return s.executeAndComplete(ctx, runRow)
}

// Start acquires the advisory lock and runs a sync in the background. It
// returns the running run row immediately so HTTP handlers can answer 202.
func (s *Service) Start(ctx context.Context, trigger, targetRepo string) (Run, error) {
	if err := validateRunInput(trigger, targetRepo); err != nil {
		return Run{}, err
	}
	if targetRepo != "" {
		if err := s.ensureDatasetExists(ctx, targetRepo); err != nil {
			return Run{}, err
		}
	}
	conn, err := s.acquireLock(ctx)
	if err != nil {
		return Run{}, err
	}
	runRow, err := s.beginRun(ctx, trigger, targetRepo)
	if err != nil {
		s.releaseLock(conn)
		return Run{}, err
	}
	run := runFromDB(runRow)
	s.waitGroup.Add(1)
	go func() {
		defer s.waitGroup.Done()
		defer s.releaseLock(conn)
		if _, runErr := s.executeAndComplete(s.baseCtx, runRow); runErr != nil {
			s.logger.Error("catalog sync run failed to finalize", "run_id", run.ID, "error", runErr)
		}
	}()
	return run, nil
}

// Wait blocks until asynchronous syncs finish or ctx expires.
func (s *Service) Wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		s.waitGroup.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Status returns current and recent sync state.
func (s *Service) Status(ctx context.Context) (Status, error) {
	var status Status
	running, err := s.queries.GetRunningSyncRun(ctx)
	if err == nil {
		run := runFromDB(running)
		status.Running = true
		status.CurrentRun = &run
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Status{}, fmt.Errorf("get running sync run: %w", err)
	}

	last, err := s.queries.GetLatestFinishedSyncRun(ctx)
	if err == nil {
		run := runFromDB(last)
		status.LastRun = &run
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Status{}, fmt.Errorf("get latest sync run: %w", err)
	}

	scheduled, err := s.queries.GetLatestScheduledSyncRun(ctx)
	if err == nil && scheduled.StartedAt.Valid {
		next := scheduled.StartedAt.Time.UTC().Add(s.interval)
		if next.After(s.now()) {
			status.NextScheduledAt = &next
		}
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Status{}, fmt.Errorf("get latest scheduled sync run: %w", err)
	}
	return status, nil
}

// ListRuns returns sync runs newest first along with the total count.
func (s *Service) ListRuns(ctx context.Context, limit int32, offset int64) ([]Run, int64, error) {
	if limit == 0 {
		limit = defaultSyncLimit
	}
	if limit < 1 || limit > maxSyncLimit {
		return nil, 0, fmt.Errorf("limit must be between 1 and %d", maxSyncLimit)
	}
	if offset < 0 {
		return nil, 0, errors.New("offset must be zero or greater")
	}
	rows, err := s.queries.ListSyncRuns(ctx, db.ListSyncRunsParams{LimitCount: limit, OffsetCount: offset})
	if err != nil {
		return nil, 0, fmt.Errorf("list sync runs: %w", err)
	}
	total, err := s.queries.CountSyncRuns(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count sync runs: %w", err)
	}
	runs := make([]Run, 0, len(rows))
	for _, row := range rows {
		runs = append(runs, runFromDB(row))
	}
	return runs, total, nil
}

func validateRunInput(trigger, targetRepo string) error {
	switch trigger {
	case TriggerScheduled, TriggerManual, TriggerDatasetResync:
	default:
		return fmt.Errorf("invalid sync trigger %q", trigger)
	}
	if trigger == TriggerDatasetResync {
		if _, _, err := splitRepo(targetRepo); err != nil {
			return err
		}
	} else if targetRepo != "" {
		return errors.New("target repository is only valid for dataset resync")
	}
	return nil
}

func (s *Service) ensureDatasetExists(ctx context.Context, repo string) error {
	namespace, name, err := splitRepo(repo)
	if err != nil {
		return ErrDatasetNotFound
	}
	_, err = s.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: namespace, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrDatasetNotFound
	}
	if err != nil {
		return fmt.Errorf("look up dataset for resync: %w", err)
	}
	return nil
}

func (s *Service) acquireLock(ctx context.Context) (*pgxpool.Conn, error) {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire advisory lock connection: %w", err)
	}
	var locked bool
	if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", advisoryLockKey).Scan(&locked); err != nil {
		conn.Release()
		return nil, fmt.Errorf("acquire catalog sync advisory lock: %w", err)
	}
	if !locked {
		conn.Release()
		return nil, ErrSyncRunning
	}
	return conn, nil
}

func (s *Service) releaseLock(conn *pgxpool.Conn) {
	if conn == nil {
		return
	}
	defer conn.Release()
	unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var unlocked bool
	if err := conn.QueryRow(unlockCtx, "SELECT pg_advisory_unlock($1)", advisoryLockKey).Scan(&unlocked); err != nil {
		s.logger.Error("release catalog sync advisory lock", "error", err)
		return
	}
	if !unlocked {
		s.logger.Warn("catalog sync advisory lock was not held at release")
	}
}

func (s *Service) beginRun(ctx context.Context, trigger, targetRepo string) (db.SyncRun, error) {
	if _, err := s.queries.AbandonRunningSyncRuns(ctx); err != nil {
		return db.SyncRun{}, fmt.Errorf("abandon stale sync runs: %w", err)
	}
	row, err := s.queries.CreateSyncRun(ctx, db.CreateSyncRunParams{Trigger: trigger, TargetRepo: targetRepo})
	if err != nil {
		return db.SyncRun{}, fmt.Errorf("create sync run: %w", err)
	}
	return row, nil
}

func (s *Service) executeAndComplete(ctx context.Context, runRow db.SyncRun) (Run, error) {
	outcome := s.syncCatalog(ctx, runRow.TargetRepo)
	status := finalStatus(outcome.stats, outcome.fatal)
	summary := summarizeErrors(outcome.errs)
	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	completed, err := s.queries.CompleteSyncRun(finishCtx, db.CompleteSyncRunParams{
		ID:           runRow.ID,
		Status:       status,
		Discovered:   outcome.stats.Discovered,
		Added:        outcome.stats.Added,
		Updated:      outcome.stats.Updated,
		Unchanged:    outcome.stats.Unchanged,
		Hidden:       outcome.stats.Hidden,
		Failed:       outcome.stats.Failed,
		ErrorSummary: pgtype.Text{String: summary, Valid: summary != ""},
	})
	if err != nil {
		return Run{}, fmt.Errorf("complete sync run: %w", err)
	}
	run := runFromDB(completed)
	s.logger.InfoContext(finishCtx, "catalog sync run completed",
		"run_id", run.ID,
		"trigger", run.Trigger,
		"status", run.Status,
		"discovered", run.Stats.Discovered,
		"added", run.Stats.Added,
		"updated", run.Stats.Updated,
		"unchanged", run.Stats.Unchanged,
		"hidden", run.Stats.Hidden,
		"failed", run.Stats.Failed,
	)
	return run, nil
}

type syncOutcome struct {
	stats Stats
	errs  []string
	fatal bool
}

func (s *Service) syncCatalog(ctx context.Context, targetRepo string) syncOutcome {
	var outcome syncOutcome
	if targetRepo != "" {
		outcome.stats.Discovered = 1
		s.syncRepo(ctx, targetRepo, false, &outcome)
		return outcome
	}

	listed, err := s.client.ListOrgDatasets(ctx, s.author)
	if err != nil {
		outcome.fatal = true
		outcome.stats.Failed++
		s.recordError(ctx, &outcome, "", "list org datasets", err)
		return outcome
	}
	outcome.stats.Discovered = int64(len(listed))

	type candidate struct {
		repo string
	}
	candidates := make([]candidate, 0, len(listed))
	seen := make([]string, 0, len(listed))
	for _, item := range listed {
		namespace, name, splitErr := splitRepo(item.ID)
		if splitErr != nil {
			outcome.stats.Failed++
			if item.ID != "" {
				s.recordError(ctx, &outcome, item.ID, "parse repository id", splitErr)
			} else {
				s.recordError(ctx, &outcome, "<empty>", "parse repository id", splitErr)
			}
			continue
		}
		repo := namespace + "/" + name
		if namespace != s.author {
			outcome.stats.Failed++
			s.recordError(ctx, &outcome, repo, "validate namespace", fmt.Errorf("unexpected namespace %q", namespace))
			continue
		}
		seen = append(seen, repo)
		candidates = append(candidates, candidate{repo: repo})
	}

	for _, candidate := range candidates {
		if ctx.Err() != nil {
			outcome.fatal = true
			s.recordError(ctx, &outcome, "", "sync catalog", ctx.Err())
			break
		}
		s.syncRepo(ctx, candidate.repo, true, &outcome)
	}

	if !outcome.fatal && ctx.Err() == nil {
		if seen == nil {
			seen = []string{}
		}
		hidden, hideErr := s.queries.HideMissingGalsenaiDatasets(ctx, seen)
		if hideErr != nil {
			outcome.fatal = true
			s.recordError(ctx, &outcome, "", "hide removed datasets", hideErr)
		} else {
			outcome.stats.Hidden += hidden
		}
	}
	return outcome
}

func (s *Service) syncRepo(ctx context.Context, repo string, requireAuthor bool, outcome *syncOutcome) {
	namespace, name, err := splitRepo(repo)
	if err != nil {
		outcome.stats.Failed++
		s.recordError(ctx, outcome, repo, "parse repository id", err)
		return
	}
	if requireAuthor && namespace != s.author {
		outcome.stats.Failed++
		s.recordError(ctx, outcome, repo, "validate namespace", fmt.Errorf("unexpected namespace %q", namespace))
		return
	}

	detail, err := s.client.GetDataset(ctx, repo)
	if err != nil {
		if isUnavailableUpstream(err) {
			s.hideOne(ctx, repo, namespace, name, outcome)
			return
		}
		outcome.stats.Failed++
		s.recordError(ctx, outcome, repo, "fetch metadata", err)
		return
	}
	if detail.Restricted() {
		s.hideOne(ctx, repo, namespace, name, outcome)
		return
	}

	readme, err := s.client.GetReadme(ctx, repo)
	if err != nil && !hf.IsNotFound(err) {
		outcome.stats.Failed++
		s.recordError(ctx, outcome, repo, "fetch README", err)
		return
	}

	splits, splitsErr := s.client.GetSplits(ctx, repo)
	if splitsErr != nil && !hf.IsNotFound(splitsErr) {
		s.logWarn(ctx, repo, "fetch splits", splitsErr)
	}
	size, sizeErr := s.client.GetSize(ctx, repo)
	if sizeErr != nil && !hf.IsNotFound(sizeErr) {
		s.logWarn(ctx, repo, "fetch size", sizeErr)
	}
	if len(splits.Failed) > 0 || len(splits.Pending) > 0 {
		s.logger.WarnContext(ctx, "catalog sync datasets-server has pending or failed splits",
			"repo", repo,
			"pending", len(splits.Pending),
			"failed", len(splits.Failed),
		)
	}

	desired, err := buildDesired(repo, detail, readme, splits, size, splitsErr == nil || hf.IsNotFound(splitsErr), sizeErr == nil || hf.IsNotFound(sizeErr))
	if err != nil {
		outcome.stats.Failed++
		s.recordError(ctx, outcome, repo, "normalize metadata", err)
		return
	}

	existing, exists, err := s.getExisting(ctx, desired.Namespace, desired.Name)
	if err != nil {
		outcome.stats.Failed++
		s.recordError(ctx, outcome, repo, "read existing dataset", err)
		return
	}
	if exists && existing.Source == "community" {
		desired.Source = "community"
	}

	var (
		existingConfigs []db.DatasetConfig
		existingSplits  []db.DatasetSplit
		existingFiles   []db.DatasetFile
	)
	if exists {
		existingConfigs, err = s.queries.ListDatasetConfigs(ctx, existing.ID)
		if err != nil {
			outcome.stats.Failed++
			s.recordError(ctx, outcome, repo, "read existing configs", err)
			return
		}
		existingSplits, err = s.queries.ListDatasetSplits(ctx, existing.ID)
		if err != nil {
			outcome.stats.Failed++
			s.recordError(ctx, outcome, repo, "read existing splits", err)
			return
		}
		existingFiles, err = s.queries.ListDatasetFiles(ctx, existing.ID)
		if err != nil {
			outcome.stats.Failed++
			s.recordError(ctx, outcome, repo, "read existing files", err)
			return
		}
	}

	datasetChanged := !exists || !datasetEqual(existing, desired)
	configsChanged := !exists || !configsEqual(existingConfigs, existingSplits, desired.Configs)
	filesChanged := !exists || !filesEqual(existingFiles, desired.Files)

	if !datasetChanged && !configsChanged && !filesChanged {
		outcome.stats.Unchanged++
		return
	}

	if err := s.persistDataset(ctx, desired, configsChanged || !exists, filesChanged || !exists); err != nil {
		outcome.stats.Failed++
		s.recordError(ctx, outcome, repo, "persist dataset", err)
		return
	}
	if exists {
		outcome.stats.Updated++
	} else {
		outcome.stats.Added++
	}
}

func (s *Service) getExisting(ctx context.Context, namespace, name string) (db.Dataset, bool, error) {
	existing, err := s.queries.GetDatasetForSync(ctx, db.GetDatasetForSyncParams{Namespace: namespace, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Dataset{}, false, nil
	}
	if err != nil {
		return db.Dataset{}, false, err
	}
	return existing, true, nil
}

func (s *Service) persistDataset(ctx context.Context, desired desiredDataset, replaceConfigs, replaceFiles bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	qtx := s.queries.WithTx(tx)
	dataset, err := qtx.UpsertSyncedDataset(ctx, db.UpsertSyncedDatasetParams{
		Namespace:        desired.Namespace,
		Name:             desired.Name,
		Description:      desired.Description,
		TaskCategories:   desired.TaskCategories,
		Languages:        desired.Languages,
		Modalities:       desired.Modalities,
		License:          desired.License,
		SizeCategory:     desired.SizeCategory,
		SizeBytes:        desired.SizeBytes,
		Downloads:        desired.Downloads,
		Likes:            desired.Likes,
		Source:           desired.Source,
		ReviewKind:       desired.ReviewKind,
		ReviewConfig:     desired.ReviewConfig,
		AutoReviewKind:   desired.AutoReviewKind,
		AutoReviewConfig: desired.AutoReviewConfig,
		ReadmeMarkdown:   desired.ReadmeMarkdown,
		Tags:             desired.Tags,
		Revision:         desired.Revision,
		LastModified:     desired.LastModified,
	})
	if err != nil {
		return fmt.Errorf("upsert dataset: %w", err)
	}
	if replaceConfigs {
		if err := replaceDatasetConfigs(ctx, qtx, dataset.ID, desired.Configs); err != nil {
			return err
		}
	}
	if replaceFiles {
		if err := replaceDatasetFiles(ctx, qtx, dataset.ID, desired.Files); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit dataset: %w", err)
	}
	return nil
}

func replaceDatasetConfigs(ctx context.Context, q *db.Queries, datasetID uuid.UUID, configs []desiredConfig) error {
	if err := q.DeleteDatasetConfigs(ctx, datasetID); err != nil {
		return fmt.Errorf("delete dataset configs: %w", err)
	}
	for _, cfg := range configs {
		row, err := q.InsertDatasetConfig(ctx, db.InsertDatasetConfigParams{
			DatasetID: datasetID,
			Name:      cfg.Name,
			Features:  cfg.Features,
		})
		if err != nil {
			return fmt.Errorf("insert dataset config %q: %w", cfg.Name, err)
		}
		for _, split := range cfg.Splits {
			if _, err := q.InsertDatasetSplit(ctx, db.InsertDatasetSplitParams{
				ConfigID:    row.ID,
				Name:        split.Name,
				NumExamples: split.NumExamples,
				NumBytes:    split.NumBytes,
			}); err != nil {
				return fmt.Errorf("insert dataset split %q/%q: %w", cfg.Name, split.Name, err)
			}
		}
	}
	return nil
}

func replaceDatasetFiles(ctx context.Context, q *db.Queries, datasetID uuid.UUID, files []desiredFile) error {
	if err := q.DeleteDatasetFiles(ctx, datasetID); err != nil {
		return fmt.Errorf("delete dataset files: %w", err)
	}
	for _, file := range files {
		if _, err := q.InsertDatasetFile(ctx, db.InsertDatasetFileParams{
			DatasetID: datasetID,
			Path:      file.Path,
			SizeBytes: file.SizeBytes,
			Lfs:       file.Lfs,
		}); err != nil {
			return fmt.Errorf("insert dataset file %q: %w", file.Path, err)
		}
	}
	return nil
}

func (s *Service) hideOne(ctx context.Context, repo, namespace, name string, outcome *syncOutcome) {
	hidden, err := s.queries.HideDatasetForSync(ctx, db.HideDatasetForSyncParams{Namespace: namespace, Name: name})
	if err != nil {
		outcome.stats.Failed++
		s.recordError(ctx, outcome, repo, "hide dataset", err)
		return
	}
	outcome.stats.Hidden += hidden
	if hidden > 0 {
		s.logger.InfoContext(ctx, "catalog sync hid unavailable dataset", "repo", repo)
	}
}

func (s *Service) recordError(ctx context.Context, outcome *syncOutcome, repo, action string, err error) {
	message := fmt.Sprintf("%s: %s: %v", repo, action, err)
	if repo == "" {
		message = fmt.Sprintf("%s: %v", action, err)
	}
	outcome.errs = append(outcome.errs, message)
	if repo != "" {
		s.logger.ErrorContext(ctx, "catalog sync dataset error", "repo", repo, "action", action, "error", err)
		return
	}
	s.logger.ErrorContext(ctx, "catalog sync error", "action", action, "error", err)
}

func (s *Service) logWarn(ctx context.Context, repo, action string, err error) {
	s.logger.WarnContext(ctx, "catalog sync enrichment failed", "repo", repo, "action", action, "error", err)
}

func isUnavailableUpstream(err error) bool {
	return hf.IsNotFound(err) || hf.IsForbidden(err)
}

func finalStatus(stats Stats, fatal bool) string {
	if fatal {
		return StatusFailed
	}
	if stats.Failed == 0 {
		return StatusSucceeded
	}
	if stats.Added+stats.Updated+stats.Unchanged+stats.Hidden > 0 {
		return StatusPartial
	}
	return StatusFailed
}

func summarizeErrors(errs []string) string {
	if len(errs) == 0 {
		return ""
	}
	parts := make([]string, 0, len(errs))
	total := 0
	for _, entry := range errs {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if len(entry) > 300 {
			entry = entry[:300] + "..."
		}
		if total+len(entry)+2 > maxErrorSummaryLength {
			parts = append(parts, "error summary truncated")
			break
		}
		parts = append(parts, entry)
		total += len(entry) + 2
	}
	return strings.Join(parts, "; ")
}

func runFromDB(row db.SyncRun) Run {
	run := Run{
		ID:      row.ID.String(),
		Trigger: row.Trigger,
		Status:  row.Status,
		Stats: Stats{
			Discovered: row.Discovered,
			Added:      row.Added,
			Updated:    row.Updated,
			Unchanged:  row.Unchanged,
			Hidden:     row.Hidden,
			Failed:     row.Failed,
		},
	}
	if row.StartedAt.Valid {
		run.StartedAt = row.StartedAt.Time.UTC()
	}
	if row.FinishedAt.Valid {
		finished := row.FinishedAt.Time.UTC()
		run.FinishedAt = &finished
	}
	if row.DurationMs.Valid {
		duration := row.DurationMs.Int64
		run.DurationMS = &duration
	}
	if row.ErrorSummary.Valid && row.ErrorSummary.String != "" {
		summary := row.ErrorSummary.String
		run.ErrorSummary = &summary
	}
	return run
}

func datasetEqual(existing db.Dataset, desired desiredDataset) bool {
	if existing.Namespace != desired.Namespace ||
		existing.Name != desired.Name ||
		!textEqual(existing.Description, desired.Description) ||
		!slices.Equal(existing.TaskCategories, desired.TaskCategories) ||
		!slices.Equal(existing.Languages, desired.Languages) ||
		!slices.Equal(existing.Modalities, desired.Modalities) ||
		existing.License != desired.License ||
		existing.SizeCategory != desired.SizeCategory ||
		!int8Equal(existing.SizeBytes, desired.SizeBytes) ||
		existing.Downloads != desired.Downloads ||
		existing.Likes != desired.Likes ||
		existing.Hidden ||
		existing.Source != desired.Source ||
		existing.ReadmeMarkdown != desired.ReadmeMarkdown ||
		!slices.Equal(existing.Tags, desired.Tags) ||
		!textEqual(existing.Revision, desired.Revision) ||
		!timestamptzEqual(existing.LastModified, desired.LastModified) {
		return false
	}
	if existing.AutoReviewKind != desired.AutoReviewKind ||
		!jsonEqual(existing.AutoReviewConfig, desired.AutoReviewConfig) {
		return false
	}
	if !existing.ReviewOverride {
		if existing.ReviewKind != desired.ReviewKind || !jsonEqual(existing.ReviewConfig, desired.ReviewConfig) {
			return false
		}
	}
	return true
}

func configsEqual(existingConfigs []db.DatasetConfig, existingSplits []db.DatasetSplit, desired []desiredConfig) bool {
	if len(existingConfigs) != len(desired) {
		return false
	}
	splitsByConfig := make(map[string][]db.DatasetSplit, len(existingConfigs))
	configIDToName := make(map[string]string, len(existingConfigs))
	for _, cfg := range existingConfigs {
		key := cfg.ID.String()
		configIDToName[key] = cfg.Name
		splitsByConfig[key] = nil
	}
	for _, split := range existingSplits {
		key := split.ConfigID.String()
		splitsByConfig[key] = append(splitsByConfig[key], split)
	}
	byName := make(map[string]db.DatasetConfig, len(existingConfigs))
	for _, cfg := range existingConfigs {
		byName[cfg.Name] = cfg
	}
	for _, want := range desired {
		got, ok := byName[want.Name]
		if !ok || !jsonEqual(got.Features, want.Features) {
			return false
		}
		gotSplits := splitsByConfig[got.ID.String()]
		if len(gotSplits) != len(want.Splits) {
			return false
		}
		wantSplits := make(map[string]desiredSplit, len(want.Splits))
		for _, split := range want.Splits {
			wantSplits[split.Name] = split
		}
		for _, split := range gotSplits {
			target, ok := wantSplits[split.Name]
			if !ok || split.NumExamples != target.NumExamples || !int8Equal(split.NumBytes, target.NumBytes) {
				return false
			}
		}
	}
	return true
}

func filesEqual(existing []db.DatasetFile, desired []desiredFile) bool {
	if len(existing) != len(desired) {
		return false
	}
	byPath := make(map[string]db.DatasetFile, len(existing))
	for _, file := range existing {
		byPath[file.Path] = file
	}
	for _, want := range desired {
		got, ok := byPath[want.Path]
		if !ok || got.SizeBytes != want.SizeBytes || got.Lfs != want.Lfs {
			return false
		}
	}
	return true
}

func textEqual(a, b pgtype.Text) bool {
	if a.Valid != b.Valid {
		return false
	}
	return !a.Valid || a.String == b.String
}

func int8Equal(a, b pgtype.Int8) bool {
	if a.Valid != b.Valid {
		return false
	}
	return !a.Valid || a.Int64 == b.Int64
}

func timestamptzEqual(a, b pgtype.Timestamptz) bool {
	if a.Valid != b.Valid {
		return false
	}
	return !a.Valid || a.Time.Equal(b.Time)
}

func jsonEqual(a, b []byte) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	var left, right any
	if err := json.Unmarshal(a, &left); err != nil {
		return false
	}
	if err := json.Unmarshal(b, &right); err != nil {
		return false
	}
	return reflect.DeepEqual(left, right)
}
