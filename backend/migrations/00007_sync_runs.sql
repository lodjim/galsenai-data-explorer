-- +goose Up
-- Persisted catalog sync runs and their stats for admin visibility.

CREATE TABLE sync_runs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    trigger text NOT NULL CHECK (
        trigger IN ('scheduled', 'manual', 'dataset_resync')
    ),
    status text NOT NULL DEFAULT 'running' CHECK (
        status IN ('running', 'succeeded', 'partial', 'failed')
    ),
    started_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    duration_ms bigint CHECK (duration_ms IS NULL OR duration_ms >= 0),
    discovered bigint NOT NULL DEFAULT 0 CHECK (discovered >= 0),
    added bigint NOT NULL DEFAULT 0 CHECK (added >= 0),
    updated bigint NOT NULL DEFAULT 0 CHECK (updated >= 0),
    unchanged bigint NOT NULL DEFAULT 0 CHECK (unchanged >= 0),
    hidden bigint NOT NULL DEFAULT 0 CHECK (hidden >= 0),
    failed bigint NOT NULL DEFAULT 0 CHECK (failed >= 0),
    error_summary text,
    target_repo text NOT NULL DEFAULT '' CHECK (char_length(target_repo) <= 193),
    created_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT sync_runs_finished_chk CHECK (
        (status = 'running' AND finished_at IS NULL AND duration_ms IS NULL)
        OR (status <> 'running' AND finished_at IS NOT NULL AND duration_ms IS NOT NULL)
    ),
    CONSTRAINT sync_runs_target_chk CHECK (
        (trigger = 'dataset_resync' AND target_repo <> '')
        OR (trigger <> 'dataset_resync' AND target_repo = '')
    )
);

CREATE INDEX sync_runs_started_at_idx ON sync_runs (started_at DESC, id DESC);
CREATE INDEX sync_runs_status_running_idx
    ON sync_runs (started_at DESC)
    WHERE status = 'running';
CREATE UNIQUE INDEX sync_runs_single_running_idx
    ON sync_runs ((true))
    WHERE status = 'running';
CREATE INDEX sync_runs_scheduled_idx
    ON sync_runs (started_at DESC)
    WHERE trigger = 'scheduled';

-- +goose Down
DROP TABLE IF EXISTS sync_runs;
