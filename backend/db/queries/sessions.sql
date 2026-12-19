-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, csrf_token_hash, expires_at, ip_address, user_agent)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetActiveSessionByTokenHash :one
SELECT
    s.id,
    s.user_id,
    s.csrf_token_hash,
    s.expires_at,
    s.last_seen_at,
    u.email,
    u.display_name,
    u.avatar_url,
    u.bio,
    u.hf_username,
    u.role,
    u.email_verified,
    u.suspended_at
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
  AND s.revoked_at IS NULL
  AND s.expires_at > now();

-- name: TouchSession :exec
UPDATE sessions
SET last_seen_at = now()
WHERE id = $1;

-- name: RotateSessionToken :one
UPDATE sessions
SET token_hash = $2,
    expires_at = $3
WHERE id = $1 AND revoked_at IS NULL
RETURNING *;

-- name: RevokeSession :exec
UPDATE sessions
SET revoked_at = now(),
    revoked_reason = $2
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeSessionByTokenHash :exec
UPDATE sessions
SET revoked_at = now(),
    revoked_reason = $2
WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: RevokeAllUserSessions :exec
UPDATE sessions
SET revoked_at = now(),
    revoked_reason = $2
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions
WHERE expires_at < now() OR revoked_at IS NOT NULL;
