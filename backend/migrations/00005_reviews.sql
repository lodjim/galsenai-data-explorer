-- +goose Up
-- Row-level community review votes and their materialized aggregates.
-- Rules and quality precedence are documented in ADR-0004.

CREATE TABLE review_votes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    dataset_id uuid NOT NULL REFERENCES datasets (id) ON DELETE CASCADE,
    config text NOT NULL CHECK (char_length(btrim(config)) BETWEEN 1 AND 100),
    split text NOT NULL CHECK (char_length(btrim(split)) BETWEEN 1 AND 100),
    row_idx bigint NOT NULL CHECK (row_idx >= 0),
    revision text NOT NULL CHECK (char_length(revision) BETWEEN 7 AND 64),
    row_hash text NOT NULL CHECK (char_length(row_hash) BETWEEN 16 AND 128),
    verdict text NOT NULL CHECK (verdict IN ('good', 'bad', 'unsure')),
    issue_tags text[] NOT NULL DEFAULT '{}'::text[] CHECK (
        cardinality(issue_tags) <= 8
        AND array_position(issue_tags, NULL::text) IS NULL
        AND issue_tags <@ ARRAY[
            'bad_audio',
            'wrong_transcription',
            'wrong_translation',
            'wrong_language',
            'cut_off',
            'noise',
            'spelling',
            'pii',
            'other'
        ]::text[]
    ),
    comment text CHECK (comment IS NULL OR char_length(comment) <= 1000),
    comment_hidden boolean NOT NULL DEFAULT false,
    voided_at timestamptz,
    void_reason text,
    voided_by uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    -- One vote per user per row revision; repeat votes upsert this row.
    CONSTRAINT review_votes_user_row_revision_key
        UNIQUE (user_id, dataset_id, config, split, row_idx, revision),
    CONSTRAINT review_votes_bad_requires_tag_chk CHECK (
        verdict <> 'bad' OR cardinality(issue_tags) >= 1
    ),
    CONSTRAINT review_votes_void_chk CHECK (
        (voided_at IS NULL AND void_reason IS NULL)
        OR (voided_at IS NOT NULL AND void_reason IS NOT NULL AND char_length(btrim(void_reason)) > 0)
    )
);

CREATE INDEX review_votes_row_revision_idx
    ON review_votes (dataset_id, config, split, row_idx, revision)
    WHERE voided_at IS NULL;
CREATE INDEX review_votes_dataset_recent_idx
    ON review_votes (dataset_id, created_at DESC);
CREATE INDEX review_votes_user_recent_idx
    ON review_votes (user_id, created_at DESC);
CREATE INDEX review_votes_issue_tags_idx ON review_votes USING gin (issue_tags);

CREATE TRIGGER review_votes_set_updated_at
BEFORE UPDATE ON review_votes
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE row_quality (
    dataset_id uuid NOT NULL REFERENCES datasets (id) ON DELETE CASCADE,
    config text NOT NULL,
    split text NOT NULL,
    row_idx bigint NOT NULL CHECK (row_idx >= 0),
    revision text NOT NULL,
    good bigint NOT NULL DEFAULT 0 CHECK (good >= 0),
    bad bigint NOT NULL DEFAULT 0 CHECK (bad >= 0),
    unsure bigint NOT NULL DEFAULT 0 CHECK (unsure >= 0),
    vote_count bigint GENERATED ALWAYS AS (good + bad + unsure) STORED,
    approval_rate double precision GENERATED ALWAYS AS (
        CASE
            WHEN good + bad > 0 THEN good::double precision / (good + bad)
            ELSE NULL
        END
    ) STORED,
    -- Same precedence as dataset_quality: verified, then disputed, then
    -- needs_review, otherwise unrated.
    status text GENERATED ALWAYS AS (
        CASE
            WHEN good + bad + unsure >= 3
                AND good + bad > 0
                AND good::double precision / (good + bad) >= 0.80 THEN 'verified'
            WHEN good + bad + unsure >= 4
                AND good + bad > 0
                AND good::double precision / (good + bad) BETWEEN 0.40 AND 0.60 THEN 'disputed'
            WHEN good + bad + unsure >= 3
                AND good + bad > 0
                AND good::double precision / (good + bad) < 0.50 THEN 'needs_review'
            ELSE 'unrated'
        END
    ) STORED,
    updated_at timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (dataset_id, config, split, row_idx, revision)
);

CREATE INDEX row_quality_dataset_idx ON row_quality (dataset_id);
CREATE INDEX row_quality_status_idx ON row_quality (status);

CREATE TRIGGER row_quality_set_updated_at
BEFORE UPDATE ON row_quality
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE IF EXISTS row_quality;
DROP TABLE IF EXISTS review_votes;
