-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name, role, email_verified, email_verified_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE lower(email) = lower(sqlc.arg(email));

-- name: UpdateUserProfile :one
UPDATE users
SET display_name = $2,
    avatar_url = $3,
    bio = $4,
    hf_username = $5
WHERE id = $1
RETURNING *;

-- name: SetUserRole :one
UPDATE users
SET role = $2
WHERE id = $1
RETURNING *;

-- name: SetUserSuspended :one
UPDATE users
SET suspended_at = CASE WHEN sqlc.arg(suspended)::boolean THEN now() ELSE NULL END,
    suspended_reason = CASE WHEN sqlc.arg(suspended)::boolean THEN sqlc.arg(reason)::text ELSE NULL END
WHERE id = $1
RETURNING *;

-- name: SetUserPasswordResetToken :exec
UPDATE users
SET password_reset_token_hash = $2,
    password_reset_expires_at = $3
WHERE id = $1;

-- name: RotateUserPassword :exec
UPDATE users
SET password_hash = $2,
    password_reset_token_hash = NULL,
    password_reset_expires_at = NULL
WHERE id = $1;

-- name: ListContributorStats :many
SELECT
    u.id,
    u.display_name,
    u.avatar_url,
    coalesce(sum(ce.points) FILTER (WHERE ce.voided_at IS NULL), 0)::bigint AS points,
    (SELECT count(*) FROM review_votes rv
      WHERE rv.user_id = u.id AND rv.voided_at IS NULL)::bigint AS reviews,
    (SELECT count(*) FROM submissions s
      WHERE s.submitter_id = u.id AND s.status = 'approved')::bigint AS approved_submissions
FROM users u
LEFT JOIN contribution_events ce ON ce.user_id = u.id
WHERE u.suspended_at IS NULL
GROUP BY u.id
HAVING coalesce(sum(ce.points) FILTER (WHERE ce.voided_at IS NULL), 0) > 0
ORDER BY points DESC, u.created_at ASC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);
