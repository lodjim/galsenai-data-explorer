-- +goose Up
-- Reporting, contribution ledger, bookmarks, download analytics, audit trail.

CREATE TABLE review_reports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    reporter_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    target_type text NOT NULL CHECK (
        target_type IN ('dataset', 'row', 'review_comment', 'user')
    ),
    target_dataset_id uuid REFERENCES datasets (id) ON DELETE SET NULL,
    target_config text,
    target_split text,
    target_row_idx bigint CHECK (target_row_idx IS NULL OR target_row_idx >= 0),
    target_row_revision text,
    target_review_id uuid REFERENCES review_votes (id) ON DELETE SET NULL,
    target_user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    reason text NOT NULL CHECK (
        reason IN (
            'wrong_transcription',
            'wrong_translation',
            'bad_audio',
            'privacy_pii',
            'offensive',
            'spam',
            'copyright',
            'other'
        )
    ),
    details text CHECK (details IS NULL OR char_length(details) <= 2000),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved', 'dismissed')),
    resolution_note text CHECK (resolution_note IS NULL OR char_length(resolution_note) <= 2000),
    resolved_by uuid REFERENCES users (id) ON DELETE SET NULL,
    resolved_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT review_reports_target_shape_chk CHECK (
        CASE target_type
            WHEN 'dataset' THEN target_dataset_id IS NOT NULL
            WHEN 'row' THEN
                target_dataset_id IS NOT NULL
                AND target_config IS NOT NULL
                AND target_split IS NOT NULL
                AND target_row_idx IS NOT NULL
                AND target_row_revision IS NOT NULL
            WHEN 'review_comment' THEN target_review_id IS NOT NULL
            WHEN 'user' THEN target_user_id IS NOT NULL
        END
    ),
    CONSTRAINT review_reports_resolution_chk CHECK (
        (status = 'open' AND resolved_at IS NULL)
        OR (status IN ('resolved', 'dismissed') AND resolved_at IS NOT NULL)
    )
);

CREATE INDEX review_reports_status_idx ON review_reports (status, created_at DESC);
CREATE INDEX review_reports_reporter_idx ON review_reports (reporter_id, created_at DESC);
CREATE INDEX review_reports_review_idx ON review_reports (target_review_id)
    WHERE target_review_id IS NOT NULL;

CREATE TRIGGER review_reports_set_updated_at
BEFORE UPDATE ON review_reports
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE contribution_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    event_key text NOT NULL CHECK (char_length(btrim(event_key)) BETWEEN 1 AND 200),
    reason text NOT NULL CHECK (
        reason IN ('review', 'first_review', 'submission_approved', 'weekly_streak', 'manual_adjustment')
    ),
    points integer NOT NULL CHECK (points <> 0),
    review_vote_id uuid REFERENCES review_votes (id) ON DELETE SET NULL,
    submission_id uuid REFERENCES submissions (id) ON DELETE SET NULL,
    voided_at timestamptz,
    void_reason text,
    created_at timestamptz NOT NULL DEFAULT now(),

    -- Append-only ledger: retries or recomputes cannot duplicate points.
    CONSTRAINT contribution_events_user_event_key UNIQUE (user_id, event_key),
    CONSTRAINT contribution_events_void_chk CHECK (
        (voided_at IS NULL AND void_reason IS NULL)
        OR (voided_at IS NOT NULL AND char_length(btrim(coalesce(void_reason, ''))) > 0)
    )
);

CREATE INDEX contribution_events_user_idx ON contribution_events (user_id, created_at DESC);
CREATE INDEX contribution_events_active_user_idx
    ON contribution_events (user_id, points) WHERE voided_at IS NULL;
CREATE INDEX contribution_events_review_vote_idx ON contribution_events (review_vote_id)
    WHERE review_vote_id IS NOT NULL;
CREATE INDEX contribution_events_submission_idx ON contribution_events (submission_id)
    WHERE submission_id IS NOT NULL;

CREATE TABLE bookmarks (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    dataset_id uuid NOT NULL REFERENCES datasets (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, dataset_id)
);

CREATE INDEX bookmarks_dataset_idx ON bookmarks (dataset_id);
CREATE INDEX bookmarks_user_recent_idx ON bookmarks (user_id, created_at DESC);

CREATE TABLE download_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    dataset_id uuid NOT NULL REFERENCES datasets (id) ON DELETE CASCADE,
    user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    config text CHECK (config IS NULL OR char_length(btrim(config)) BETWEEN 1 AND 100),
    split text CHECK (split IS NULL OR char_length(btrim(split)) BETWEEN 1 AND 100),
    file_path text CHECK (file_path IS NULL OR char_length(file_path) <= 500),
    bytes bigint CHECK (bytes IS NULL OR bytes >= 0),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX download_events_dataset_recent_idx ON download_events (dataset_id, created_at DESC);
CREATE INDEX download_events_recent_idx ON download_events (created_at DESC);
CREATE INDEX download_events_user_idx ON download_events (user_id, created_at DESC)
    WHERE user_id IS NOT NULL;

CREATE TABLE audit_log (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id uuid REFERENCES users (id) ON DELETE SET NULL,
    action text NOT NULL CHECK (char_length(btrim(action)) BETWEEN 1 AND 120),
    target_type text NOT NULL CHECK (char_length(btrim(target_type)) BETWEEN 1 AND 80),
    target_id text NOT NULL CHECK (char_length(btrim(target_id)) BETWEEN 1 AND 120),
    reason text,
    before jsonb CHECK (before IS NULL OR jsonb_typeof(before) = 'object'),
    after jsonb CHECK (after IS NULL OR jsonb_typeof(after) = 'object'),
    request_id text,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_log_target_idx ON audit_log (target_type, target_id, created_at DESC);
CREATE INDEX audit_log_actor_idx ON audit_log (actor_id, created_at DESC)
    WHERE actor_id IS NOT NULL;
CREATE INDEX audit_log_recent_idx ON audit_log (created_at DESC);
CREATE INDEX audit_log_action_idx ON audit_log (action, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS download_events;
DROP TABLE IF EXISTS bookmarks;
DROP TABLE IF EXISTS contribution_events;
DROP TABLE IF EXISTS review_reports;
