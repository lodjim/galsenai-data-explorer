-- name: GetPlatformStats :one
SELECT
    (SELECT count(*) FROM datasets WHERE NOT hidden)::bigint AS total_datasets,
    (SELECT coalesce(sum(ds.num_examples), 0)
       FROM dataset_splits ds
       JOIN dataset_configs dc ON dc.id = ds.config_id
       JOIN datasets d ON d.id = dc.dataset_id
      WHERE NOT d.hidden)::bigint AS total_rows,
    (SELECT count(DISTINCT lang_code)
       FROM datasets d, unnest(d.languages) AS lang_code
      WHERE NOT d.hidden)::bigint AS total_languages,
    (SELECT count(*) FROM review_votes WHERE voided_at IS NULL)::bigint AS total_reviews,
    (SELECT count(DISTINCT user_id) FROM review_votes WHERE voided_at IS NULL)::bigint AS total_contributors,
    (SELECT max(last_synced_at) FROM datasets)::timestamptz AS last_sync_at;

-- Public catalog search. Text search matches word prefixes (prefix_query,
-- for example 'wolof:* & tts:*') or a substring (search_like, already
-- escaped and wrapped in %). Array filters match any of the given values; the
-- different filters combine with AND.
-- name: ListPublicDatasets :many
SELECT
    d.id,
    d.namespace,
    d.name,
    d.description,
    d.task_categories,
    d.languages,
    d.modalities,
    d.license,
    d.size_category,
    d.size_bytes,
    d.downloads,
    d.likes,
    d.featured,
    d.source,
    d.review_kind,
    d.last_modified,
    d.updated_at,
    (SELECT coalesce(sum(ds.num_examples), 0)
       FROM dataset_splits ds
       JOIN dataset_configs dc ON dc.id = ds.config_id
      WHERE dc.dataset_id = d.id)::bigint AS split_rows,
    q.status AS quality_status,
    q.reviewed_rows AS quality_reviewed_rows,
    q.total_rows AS quality_total_rows,
    q.coverage AS quality_coverage,
    q.approval_rate AS quality_approval_rate,
    q.wilson_lower_bound AS quality_wilson_lower_bound,
    q.votes_good AS quality_votes_good,
    q.votes_bad AS quality_votes_bad,
    q.votes_unsure AS quality_votes_unsure,
    q.updated_at AS quality_updated_at
FROM datasets d
LEFT JOIN dataset_quality q ON q.dataset_id = d.id
WHERE NOT d.hidden
  AND (
    sqlc.narg(search)::text IS NULL
    OR (sqlc.narg(prefix_query)::text IS NOT NULL AND d.search_vector @@ to_tsquery('simple', sqlc.narg(prefix_query)::text))
    OR (d.namespace || '/' || d.name) ILIKE sqlc.narg(search_like)::text ESCAPE '\'
    OR d.description ILIKE sqlc.narg(search_like)::text ESCAPE '\'
  )
  AND (
    sqlc.narg(languages)::text[] IS NULL
    OR d.languages && sqlc.narg(languages)::text[]
  )
  AND (
    sqlc.narg(task_categories)::text[] IS NULL
    OR d.task_categories && sqlc.narg(task_categories)::text[]
  )
  AND (
    sqlc.narg(modalities)::text[] IS NULL
    OR d.modalities && sqlc.narg(modalities)::text[]
  )
  AND (
    sqlc.narg(licenses)::text[] IS NULL
    OR lower(d.license) = ANY (sqlc.narg(licenses)::text[])
  )
  AND (
    sqlc.narg(size_category)::text IS NULL
    OR d.size_category = sqlc.narg(size_category)
  )
  AND (
    sqlc.narg(source)::text IS NULL
    OR d.source = sqlc.narg(source)
  )
  AND (
    sqlc.narg(featured)::boolean IS NULL
    OR d.featured = sqlc.narg(featured)
  )
ORDER BY
    CASE WHEN sqlc.arg(sort)::text = 'downloads' THEN d.downloads END DESC NULLS LAST,
    CASE WHEN sqlc.arg(sort)::text = 'likes' THEN d.likes END DESC NULLS LAST,
    CASE WHEN sqlc.arg(sort)::text = 'name' THEN lower(d.name) END ASC NULLS LAST,
    CASE WHEN sqlc.arg(sort)::text = 'updated' THEN coalesce(d.last_modified, d.updated_at) END DESC NULLS LAST,
    d.namespace ASC,
    d.name ASC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: CountPublicDatasets :one
SELECT count(*)::bigint
FROM datasets d
WHERE NOT d.hidden
  AND (
    sqlc.narg(search)::text IS NULL
    OR (sqlc.narg(prefix_query)::text IS NOT NULL AND d.search_vector @@ to_tsquery('simple', sqlc.narg(prefix_query)::text))
    OR (d.namespace || '/' || d.name) ILIKE sqlc.narg(search_like)::text ESCAPE '\'
    OR d.description ILIKE sqlc.narg(search_like)::text ESCAPE '\'
  )
  AND (
    sqlc.narg(languages)::text[] IS NULL
    OR d.languages && sqlc.narg(languages)::text[]
  )
  AND (
    sqlc.narg(task_categories)::text[] IS NULL
    OR d.task_categories && sqlc.narg(task_categories)::text[]
  )
  AND (
    sqlc.narg(modalities)::text[] IS NULL
    OR d.modalities && sqlc.narg(modalities)::text[]
  )
  AND (
    sqlc.narg(licenses)::text[] IS NULL
    OR lower(d.license) = ANY (sqlc.narg(licenses)::text[])
  )
  AND (
    sqlc.narg(size_category)::text IS NULL
    OR d.size_category = sqlc.narg(size_category)
  )
  AND (
    sqlc.narg(source)::text IS NULL
    OR d.source = sqlc.narg(source)
  )
  AND (
    sqlc.narg(featured)::boolean IS NULL
    OR d.featured = sqlc.narg(featured)
  );

-- name: ListFeaturedDatasets :many
SELECT d.*
FROM datasets d
WHERE d.featured AND NOT d.hidden
ORDER BY d.updated_at DESC
LIMIT sqlc.arg(limit_count);

-- name: GetDatasetByRepo :one
SELECT *
FROM datasets
WHERE namespace = $1 AND name = $2 AND NOT hidden;

-- name: GetDatasetByID :one
SELECT *
FROM datasets
WHERE id = $1;

-- name: UpsertDataset :one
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
    featured,
    hidden,
    source,
    review_kind,
    review_config,
    auto_review_kind,
    auto_review_config,
    readme_markdown,
    readme_html,
    tags,
    revision,
    last_modified,
    catalog_updated_at,
    last_synced_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, now(), now()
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
    source = EXCLUDED.source,
    auto_review_kind = EXCLUDED.auto_review_kind,
    auto_review_config = EXCLUDED.auto_review_config,
    review_kind = CASE WHEN datasets.review_override THEN datasets.review_kind ELSE EXCLUDED.review_kind END,
    review_config = CASE WHEN datasets.review_override THEN datasets.review_config ELSE EXCLUDED.review_config END,
    readme_markdown = EXCLUDED.readme_markdown,
    readme_html = EXCLUDED.readme_html,
    tags = EXCLUDED.tags,
    revision = EXCLUDED.revision,
    last_modified = EXCLUDED.last_modified,
    catalog_updated_at = now(),
    last_synced_at = now()
RETURNING *;

-- name: ListLanguageFacets :many
SELECT
    lang_code::text AS value,
    coalesce(l.name, '')::text AS label,
    count(*)::bigint AS count
FROM datasets d
CROSS JOIN LATERAL unnest(d.languages) AS lang_code
LEFT JOIN languages l ON l.code = lang_code
WHERE NOT d.hidden
GROUP BY lang_code, l.name
ORDER BY count DESC, lang_code ASC;

-- name: ListTaskFacets :many
SELECT task::text AS value, count(*)::bigint AS count
FROM datasets d
CROSS JOIN LATERAL unnest(d.task_categories) AS task
WHERE NOT d.hidden
GROUP BY task
ORDER BY count DESC, task ASC;

-- name: ListModalityFacets :many
SELECT modality::text AS value, count(*)::bigint AS count
FROM datasets d
CROSS JOIN LATERAL unnest(d.modalities) AS modality
WHERE NOT d.hidden
GROUP BY modality
ORDER BY count DESC, modality ASC;

-- name: ListLicenseFacets :many
SELECT lower(license)::text AS value, count(*)::bigint AS count
FROM datasets
WHERE NOT hidden
GROUP BY lower(license)
ORDER BY count DESC, lower(license) ASC;

-- name: ListSizeFacets :many
SELECT size_category AS value, count(*)::bigint AS count
FROM datasets
WHERE NOT hidden
GROUP BY size_category
ORDER BY size_category;

-- name: ListSourceFacets :many
SELECT source AS value, count(*)::bigint AS count
FROM datasets
WHERE NOT hidden
GROUP BY source
ORDER BY count DESC, source ASC;

-- name: ListLanguagesByCodes :many
SELECT code, name
FROM languages
WHERE code = ANY (sqlc.arg(codes)::text[]);

-- name: ListPublicDatasetFiles :many
SELECT path, size_bytes, lfs
FROM dataset_files
WHERE dataset_id = $1
ORDER BY path;

-- name: GetPublicDatasetFile :one
SELECT f.path, f.size_bytes
FROM dataset_files f
JOIN datasets d ON d.id = f.dataset_id
WHERE d.id = $1 AND NOT d.hidden AND f.path = $2;

-- name: ListDatasetConfigs :many
SELECT *
FROM dataset_configs
WHERE dataset_id = $1
ORDER BY name;

-- name: ListDatasetSplits :many
SELECT ds.*
FROM dataset_splits ds
JOIN dataset_configs dc ON dc.id = ds.config_id
WHERE dc.dataset_id = $1
ORDER BY dc.name, ds.name;

-- name: GetDatasetQuality :one
SELECT *
FROM dataset_quality
WHERE dataset_id = $1;

-- name: UpsertDatasetQuality :one
INSERT INTO dataset_quality (
    dataset_id,
    revision,
    reviewed_rows,
    total_rows,
    coverage,
    approval_rate,
    wilson_lower_bound,
    votes_good,
    votes_bad,
    votes_unsure,
    status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (dataset_id) DO UPDATE SET
    revision = EXCLUDED.revision,
    reviewed_rows = EXCLUDED.reviewed_rows,
    total_rows = EXCLUDED.total_rows,
    coverage = EXCLUDED.coverage,
    approval_rate = EXCLUDED.approval_rate,
    wilson_lower_bound = EXCLUDED.wilson_lower_bound,
    votes_good = EXCLUDED.votes_good,
    votes_bad = EXCLUDED.votes_bad,
    votes_unsure = EXCLUDED.votes_unsure,
    status = EXCLUDED.status
RETURNING *;
