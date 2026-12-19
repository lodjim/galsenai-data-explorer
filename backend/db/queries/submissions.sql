-- name: CreateSubmission :one
INSERT INTO submissions (
    submitter_id,
    hf_url,
    hf_repo,
    title,
    description,
    languages,
    task_categories,
    modalities,
    license,
    size_category,
    contact_email
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: GetSubmissionByID :one
SELECT *
FROM submissions
WHERE id = $1;

-- name: ListSubmissions :many
SELECT *
FROM submissions
WHERE (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(submitter_id)::uuid IS NULL OR submitter_id = sqlc.narg(submitter_id))
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: CountSubmissions :one
SELECT count(*)::bigint
FROM submissions
WHERE (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(submitter_id)::uuid IS NULL OR submitter_id = sqlc.narg(submitter_id));

-- name: UpdateSubmissionStatus :one
UPDATE submissions
SET status = $2,
    reviewer_note = coalesce($3, reviewer_note),
    reviewed_by = $4,
    reviewed_at = now(),
    published_dataset_id = coalesce($5, published_dataset_id)
WHERE id = $1
RETURNING *;

-- name: AddSubmissionEvent :one
INSERT INTO submission_events (submission_id, from_status, to_status, actor_id, note)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListSubmissionEvents :many
SELECT *
FROM submission_events
WHERE submission_id = $1
ORDER BY created_at ASC;
