-- name: UpsertReviewVote :one
INSERT INTO review_votes (
    user_id,
    dataset_id,
    config,
    split,
    row_idx,
    revision,
    row_hash,
    verdict,
    issue_tags,
    comment
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (user_id, dataset_id, config, split, row_idx, revision) DO UPDATE SET
    row_hash = EXCLUDED.row_hash,
    verdict = EXCLUDED.verdict,
    issue_tags = EXCLUDED.issue_tags,
    comment = EXCLUDED.comment,
    comment_hidden = false,
    voided_at = NULL,
    void_reason = NULL,
    voided_by = NULL
RETURNING *;

-- name: GetReviewVoteByID :one
SELECT *
FROM review_votes
WHERE id = $1;

-- name: GetUserReviewVote :one
SELECT *
FROM review_votes
WHERE user_id = $1
  AND dataset_id = $2
  AND config = $3
  AND split = $4
  AND row_idx = $5
  AND revision = $6;

-- name: DeleteUserReviewVote :execrows
DELETE FROM review_votes
WHERE id = $1 AND user_id = $2;

-- name: VoidReviewVote :one
UPDATE review_votes
SET voided_at = now(),
    void_reason = $2,
    voided_by = $3
WHERE id = $1 AND voided_at IS NULL
RETURNING *;

-- name: HideReviewComment :one
UPDATE review_votes
SET comment_hidden = $2
WHERE id = $1
RETURNING *;

-- name: ListReviewVotesByDataset :many
SELECT *
FROM review_votes
WHERE dataset_id = $1
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: CountRowVotes :one
SELECT
    count(*) FILTER (WHERE verdict = 'good')::bigint AS good,
    count(*) FILTER (WHERE verdict = 'bad')::bigint AS bad,
    count(*) FILTER (WHERE verdict = 'unsure')::bigint AS unsure
FROM review_votes
WHERE dataset_id = $1
  AND config = $2
  AND split = $3
  AND row_idx = $4
  AND revision = $5
  AND voided_at IS NULL;

-- name: UpsertRowQuality :one
INSERT INTO row_quality (
    dataset_id,
    config,
    split,
    row_idx,
    revision,
    good,
    bad,
    unsure
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (dataset_id, config, split, row_idx, revision) DO UPDATE SET
    good = EXCLUDED.good,
    bad = EXCLUDED.bad,
    unsure = EXCLUDED.unsure
RETURNING *;

-- name: GetRowQuality :one
SELECT *
FROM row_quality
WHERE dataset_id = $1
  AND config = $2
  AND split = $3
  AND row_idx = $4
  AND revision = $5;

-- name: RecomputeRowQualityFromVotes :one
INSERT INTO row_quality (
    dataset_id,
    config,
    split,
    row_idx,
    revision,
    good,
    bad,
    unsure
)
SELECT
    rv.dataset_id,
    rv.config,
    rv.split,
    rv.row_idx,
    rv.revision,
    count(*) FILTER (WHERE rv.verdict = 'good')::bigint,
    count(*) FILTER (WHERE rv.verdict = 'bad')::bigint,
    count(*) FILTER (WHERE rv.verdict = 'unsure')::bigint
FROM review_votes rv
WHERE rv.dataset_id = $1
  AND rv.config = $2
  AND rv.split = $3
  AND rv.row_idx = $4
  AND rv.revision = $5
  AND rv.voided_at IS NULL
GROUP BY rv.dataset_id, rv.config, rv.split, rv.row_idx, rv.revision
HAVING count(*) > 0
ON CONFLICT (dataset_id, config, split, row_idx, revision) DO UPDATE SET
    good = EXCLUDED.good,
    bad = EXCLUDED.bad,
    unsure = EXCLUDED.unsure
RETURNING *;

-- name: DatasetVoteTotals :one
SELECT
    coalesce(count(*) FILTER (WHERE verdict = 'good'), 0)::bigint AS votes_good,
    coalesce(count(*) FILTER (WHERE verdict = 'bad'), 0)::bigint AS votes_bad,
    coalesce(count(*) FILTER (WHERE verdict = 'unsure'), 0)::bigint AS votes_unsure
FROM review_votes
WHERE dataset_id = $1 AND voided_at IS NULL;
