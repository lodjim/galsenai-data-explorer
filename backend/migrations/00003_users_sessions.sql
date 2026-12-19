-- +goose Up
-- Accounts and opaque server-side sessions. Passwords and tokens are only
-- ever stored as hashes; see ADR-0002 for the session lifecycle.

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL CHECK (
        char_length(email) BETWEEN 5 AND 254
        AND email ~* '^[^@\s]+@[^@\s]+\.[^@\s]+$'
    ),
    password_hash text NOT NULL CHECK (char_length(password_hash) BETWEEN 20 AND 255),
    display_name text NOT NULL CHECK (char_length(btrim(display_name)) BETWEEN 1 AND 80),
    avatar_url text CHECK (avatar_url IS NULL OR char_length(avatar_url) <= 500),
    bio text CHECK (bio IS NULL OR char_length(bio) <= 500),
    hf_username text CHECK (hf_username IS NULL OR char_length(hf_username) BETWEEN 1 AND 100),
    role text NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'moderator', 'admin')),
    email_verified boolean NOT NULL DEFAULT false,
    email_verified_at timestamptz,

    -- Single active verification / reset token per user, stored hashed.
    email_verification_token_hash text,
    email_verification_expires_at timestamptz,
    password_reset_token_hash text,
    password_reset_expires_at timestamptz,

    suspended_at timestamptz,
    suspended_reason text,
    last_login_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT users_email_verified_chk CHECK (
        (email_verified AND email_verified_at IS NOT NULL) OR NOT email_verified
    ),
    CONSTRAINT users_suspension_reason_chk CHECK (
        suspended_at IS NULL OR (suspended_reason IS NOT NULL AND char_length(btrim(suspended_reason)) > 0)
    )
);

-- Case-insensitive unique email address.
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));
CREATE INDEX users_role_idx ON users (role);
CREATE INDEX users_hf_username_idx ON users (lower(hf_username)) WHERE hf_username IS NOT NULL;

CREATE TRIGGER users_set_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- SHA-256 of the opaque token / per-session CSRF token, hex encoded.
    token_hash text NOT NULL UNIQUE CHECK (token_hash ~ '^[0-9a-f]{64}$'),
    csrf_token_hash text NOT NULL CHECK (csrf_token_hash ~ '^[0-9a-f]{64}$'),
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    revoked_reason text,
    ip_address inet,
    user_agent text CHECK (user_agent IS NULL OR char_length(user_agent) <= 500),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT sessions_expiry_chk CHECK (expires_at > created_at),
    CONSTRAINT sessions_revocation_chk CHECK (
        revoked_at IS NULL OR (revoked_reason IS NOT NULL AND char_length(btrim(revoked_reason)) > 0)
    )
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_active_token_idx ON sessions (token_hash) WHERE revoked_at IS NULL;
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at) WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
