-- +goose Up
-- Community dataset proposals and their moderation timeline.

CREATE TABLE submissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    submitter_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    hf_url text NOT NULL CHECK (
        char_length(hf_url) BETWEEN 1 AND 300
        AND hf_url ~ '^https://huggingface\.co/datasets/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/?$'
    ),
    hf_repo text NOT NULL CHECK (
        char_length(hf_repo) BETWEEN 3 AND 193
        AND hf_repo ~ '^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$'
    ),
    title text NOT NULL CHECK (char_length(btrim(title)) BETWEEN 3 AND 120),
    description text NOT NULL CHECK (char_length(btrim(description)) BETWEEN 20 AND 2000),
    languages text[] NOT NULL CHECK (
        cardinality(languages) BETWEEN 1 AND 10
        AND array_position(languages, NULL::text) IS NULL
    ),
    task_categories text[] NOT NULL CHECK (
        cardinality(task_categories) BETWEEN 1 AND 10
        AND task_categories <@ ARRAY[
            'automatic-speech-recognition',
            'text-to-speech',
            'translation',
            'text-generation',
            'text-classification',
            'token-classification',
            'sentence-similarity',
            'summarization',
            'question-answering',
            'other'
        ]::text[]
    ),
    modalities text[] NOT NULL CHECK (
        cardinality(modalities) BETWEEN 1 AND 6
        AND modalities <@ ARRAY['text', 'audio', 'image', 'video', 'tabular', 'multimodal']::text[]
    ),
    license text NOT NULL CHECK (char_length(btrim(license)) BETWEEN 2 AND 64),
    size_category text NOT NULL CHECK (
        size_category IN ('lt_1k', '1k_10k', '10k_100k', '100k_1m', 'gt_1m')
    ),
    contact_email text NOT NULL CHECK (
        char_length(contact_email) BETWEEN 5 AND 254
        AND contact_email ~* '^[^@\s]+@[^@\s]+\.[^@\s]+$'
    ),
    consent boolean NOT NULL DEFAULT false CHECK (consent),
    consent_at timestamptz NOT NULL DEFAULT now(),
    status text NOT NULL DEFAULT 'pending' CHECK (
        status IN ('pending', 'changes_requested', 'approved', 'rejected', 'withdrawn')
    ),
    reviewer_note text CHECK (reviewer_note IS NULL OR char_length(reviewer_note) <= 2000),
    reviewed_by uuid REFERENCES users (id) ON DELETE SET NULL,
    reviewed_at timestamptz,
    published_dataset_id uuid REFERENCES datasets (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT submissions_approved_published_chk CHECK (
        status <> 'approved' OR published_dataset_id IS NOT NULL
    ),
    CONSTRAINT submissions_decision_actor_chk CHECK (
        reviewed_at IS NULL OR reviewed_by IS NOT NULL
    )
);

-- One active proposal per Hugging Face repo. A repo may be resubmitted after
-- a previous proposal was rejected or withdrawn.
CREATE UNIQUE INDEX submissions_active_hf_repo_key
    ON submissions (lower(hf_repo))
    WHERE status IN ('pending', 'changes_requested', 'approved');

CREATE INDEX submissions_submitter_idx ON submissions (submitter_id, created_at DESC);
CREATE INDEX submissions_status_idx ON submissions (status, created_at DESC);
CREATE INDEX submissions_hf_repo_idx ON submissions (lower(hf_repo));
CREATE INDEX submissions_published_dataset_idx ON submissions (published_dataset_id)
    WHERE published_dataset_id IS NOT NULL;

CREATE TRIGGER submissions_set_updated_at
BEFORE UPDATE ON submissions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE submission_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id uuid NOT NULL REFERENCES submissions (id) ON DELETE CASCADE,
    from_status text CHECK (
        from_status IS NULL OR from_status IN (
            'pending', 'changes_requested', 'approved', 'rejected', 'withdrawn'
        )
    ),
    to_status text NOT NULL CHECK (
        to_status IN ('pending', 'changes_requested', 'approved', 'rejected', 'withdrawn')
    ),
    actor_id uuid REFERENCES users (id) ON DELETE SET NULL,
    note text CHECK (note IS NULL OR char_length(note) <= 2000),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX submission_events_submission_idx
    ON submission_events (submission_id, created_at);

-- +goose Down
DROP TABLE IF EXISTS submission_events;
DROP TABLE IF EXISTS submissions;
