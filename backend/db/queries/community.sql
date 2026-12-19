-- name: CreateReviewReport :one
INSERT INTO review_reports (
    reporter_id,
    target_type,
    target_dataset_id,
    target_config,
    target_split,
    target_row_idx,
    target_row_revision,
    target_review_id,
    target_user_id,
    reason,
    details
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: ListOpenReviewReports :many
SELECT *
FROM review_reports
WHERE status = 'open'
ORDER BY created_at ASC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: ResolveReviewReport :one
UPDATE review_reports
SET status = $2,
    resolution_note = $3,
    resolved_by = $4,
    resolved_at = now()
WHERE id = $1 AND status = 'open'
RETURNING *;

-- name: AwardContributionEvent :one
INSERT INTO contribution_events (
    user_id,
    event_key,
    reason,
    points,
    review_vote_id,
    submission_id
)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, event_key) DO UPDATE SET
    event_key = contribution_events.event_key
RETURNING *;

-- name: VoidContributionEventsForVote :exec
UPDATE contribution_events
SET voided_at = now(),
    void_reason = $2
WHERE review_vote_id = $1 AND voided_at IS NULL;

-- name: ListUserContributionEvents :many
SELECT *
FROM contribution_events
WHERE user_id = $1 AND voided_at IS NULL
ORDER BY created_at DESC;

-- name: CreateBookmark :execrows
INSERT INTO bookmarks (user_id, dataset_id)
VALUES ($1, $2)
ON CONFLICT (user_id, dataset_id) DO NOTHING;

-- name: DeleteBookmark :execrows
DELETE FROM bookmarks
WHERE user_id = $1 AND dataset_id = $2;

-- name: ListUserBookmarks :many
SELECT b.*
FROM bookmarks b
WHERE b.user_id = $1
ORDER BY b.created_at DESC;

-- name: RecordDownloadEvent :one
INSERT INTO download_events (dataset_id, user_id, config, split, file_path, bytes, ip_hash)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: AppendAuditLog :one
INSERT INTO audit_log (actor_id, action, target_type, target_id, reason, before, after, request_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: ListAuditLog :many
SELECT *
FROM audit_log
WHERE (sqlc.narg(target_type)::text IS NULL OR target_type = sqlc.narg(target_type))
  AND (sqlc.narg(target_id)::text IS NULL OR target_id = sqlc.narg(target_id))
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);
