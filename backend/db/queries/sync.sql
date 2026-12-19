-- name: CreateSyncRun :one
INSERT INTO sync_runs (trigger, target_repo)
VALUES ($1, $2)
RETURNING *;

-- name: AbandonRunningSyncRuns :execrows
UPDATE sync_runs
SET status = 'failed',
    finished_at = now(),
    duration_ms = GREATEST(0, (EXTRACT(EPOCH FROM (now() - started_at)) * 1000)::bigint),
    error_summary = COALESCE(error_summary, 'abandoned before completion')
WHERE status = 'running';

-- name: CompleteSyncRun :one
UPDATE sync_runs
SET status = $2,
    finished_at = now(),
    duration_ms = GREATEST(0, (EXTRACT(EPOCH FROM (now() - started_at)) * 1000)::bigint),
    discovered = $3,
    added = $4,
    updated = $5,
    unchanged = $6,
    hidden = $7,
    failed = $8,
    error_summary = $9
WHERE id = $1
RETURNING *;

-- name: GetSyncRunByID :one
SELECT *
FROM sync_runs
WHERE id = $1;

-- name: GetRunningSyncRun :one
SELECT *
FROM sync_runs
WHERE status = 'running'
ORDER BY started_at DESC, id DESC
LIMIT 1;

-- name: GetLatestFinishedSyncRun :one
SELECT *
FROM sync_runs
WHERE status <> 'running'
ORDER BY started_at DESC, id DESC
LIMIT 1;

-- name: GetLatestScheduledSyncRun :one
SELECT *
FROM sync_runs
WHERE trigger = 'scheduled'
ORDER BY started_at DESC, id DESC
LIMIT 1;

-- name: ListSyncRuns :many
SELECT *
FROM sync_runs
ORDER BY started_at DESC, id DESC
LIMIT sqlc.arg(limit_count)::int OFFSET sqlc.arg(offset_count)::bigint;

-- name: CountSyncRuns :one
SELECT count(*)::bigint
FROM sync_runs;

-- name: GetDatasetForSync :one
SELECT *
FROM datasets
WHERE namespace = $1 AND name = $2;

-- name: UpsertSyncedDataset :one
INSERT INTO datasets (
    namespace,
    name,
    description,
    task_categories,
    languages,
    modalities,
    license,
    size_category,
    size_bytes,
    downloads,
    likes,
    hidden,
    source,
    review_kind,
    review_config,
    auto_review_kind,
    auto_review_config,
    readme_markdown,
    tags,
    revision,
    last_modified,
    catalog_updated_at,
    last_synced_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, false, $12,
    $13, $14, $15, $16, $17, $18, $19, $20, now(), now()
)
ON CONFLICT (namespace, name) DO UPDATE SET
    description = EXCLUDED.description,
    task_categories = EXCLUDED.task_categories,
    languages = EXCLUDED.languages,
    modalities = EXCLUDED.modalities,
    license = EXCLUDED.license,
    size_category = EXCLUDED.size_category,
    size_bytes = EXCLUDED.size_bytes,
    downloads = EXCLUDED.downloads,
    likes = EXCLUDED.likes,
    hidden = false,
    source = EXCLUDED.source,
    auto_review_kind = EXCLUDED.auto_review_kind,
    auto_review_config = EXCLUDED.auto_review_config,
    review_kind = CASE
        WHEN datasets.review_override THEN datasets.review_kind
        ELSE EXCLUDED.review_kind
    END,
    review_config = CASE
        WHEN datasets.review_override THEN datasets.review_config
        ELSE EXCLUDED.review_config
    END,
    readme_markdown = EXCLUDED.readme_markdown,
    tags = EXCLUDED.tags,
    revision = EXCLUDED.revision,
    last_modified = EXCLUDED.last_modified,
    catalog_updated_at = now(),
    last_synced_at = now()
RETURNING *;

-- name: HideDatasetForSync :execrows
UPDATE datasets
SET hidden = true
WHERE namespace = $1 AND name = $2 AND NOT hidden;

-- name: HideMissingGalsenaiDatasets :execrows
UPDATE datasets
SET hidden = true
WHERE source = 'galsenai'
  AND NOT hidden
  AND NOT ((namespace || '/' || name) = ANY(sqlc.arg(seen_repos)::text[]));

-- name: ListDatasetFiles :many
SELECT *
FROM dataset_files
WHERE dataset_id = $1
ORDER BY path;

-- name: DeleteDatasetConfigs :exec
DELETE FROM dataset_configs
WHERE dataset_id = $1;

-- name: DeleteDatasetFiles :exec
DELETE FROM dataset_files
WHERE dataset_id = $1;

-- name: InsertDatasetConfig :one
INSERT INTO dataset_configs (dataset_id, name, features)
VALUES ($1, $2, $3)
RETURNING *;

-- name: InsertDatasetSplit :one
INSERT INTO dataset_splits (config_id, name, num_examples, num_bytes)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: InsertDatasetFile :one
INSERT INTO dataset_files (dataset_id, path, size_bytes, lfs)
VALUES ($1, $2, $3, $4)
RETURNING *;
