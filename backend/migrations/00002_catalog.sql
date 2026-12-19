-- +goose Up
-- Catalog: synced Hugging Face metadata, configs/splits/files, and the
-- effective community quality aggregate joined by every public read.

CREATE TABLE datasets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    namespace text NOT NULL CHECK (
        char_length(namespace) BETWEEN 1 AND 96
        AND namespace ~ '^[A-Za-z0-9_.-]+$'
    ),
    name text NOT NULL CHECK (
        char_length(name) BETWEEN 1 AND 96
        AND name ~ '^[A-Za-z0-9_.-]+$'
    ),
    description text,
    task_categories text[] NOT NULL DEFAULT '{}'::text[] CHECK (
        task_categories <@ ARRAY[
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
    languages text[] NOT NULL DEFAULT '{}'::text[] CHECK (
        cardinality(languages) <= 20
        AND array_position(languages, NULL::text) IS NULL
    ),
    modalities text[] NOT NULL DEFAULT '{}'::text[] CHECK (
        modalities <@ ARRAY['text', 'audio', 'image', 'video', 'tabular', 'multimodal']::text[]
    ),
    license text NOT NULL CHECK (char_length(btrim(license)) BETWEEN 1 AND 64),
    size_category text NOT NULL DEFAULT 'lt_1k' CHECK (
        size_category IN ('lt_1k', '1k_10k', '10k_100k', '100k_1m', 'gt_1m')
    ),
    size_bytes bigint CHECK (size_bytes IS NULL OR size_bytes >= 0),
    downloads bigint NOT NULL DEFAULT 0 CHECK (downloads >= 0),
    likes bigint NOT NULL DEFAULT 0 CHECK (likes >= 0),
    featured boolean NOT NULL DEFAULT false,
    hidden boolean NOT NULL DEFAULT false,
    source text NOT NULL DEFAULT 'galsenai' CHECK (source IN ('galsenai', 'community')),

    -- Effective review classification (read by the review queue) plus the last
    -- automatic classification from sync. An admin override survives syncs
    -- until it is explicitly cleared.
    review_kind text NOT NULL DEFAULT 'none' CHECK (
        review_kind IN ('audio_transcription', 'translation', 'none')
    ),
    review_config jsonb NOT NULL DEFAULT '{
        "kind": "none",
        "audio_column": null,
        "prompt_column": null,
        "response_column": null,
        "label_column": null
    }'::jsonb CHECK (jsonb_typeof(review_config) = 'object'),
    auto_review_kind text NOT NULL DEFAULT 'none' CHECK (
        auto_review_kind IN ('audio_transcription', 'translation', 'none')
    ),
    auto_review_config jsonb NOT NULL DEFAULT '{
        "kind": "none",
        "audio_column": null,
        "prompt_column": null,
        "response_column": null,
        "label_column": null
    }'::jsonb CHECK (jsonb_typeof(auto_review_config) = 'object'),
    review_override boolean NOT NULL DEFAULT false,

    readme_markdown text NOT NULL DEFAULT '',
    readme_html text NOT NULL DEFAULT '',
    citation text,
    tags text[] NOT NULL DEFAULT '{}'::text[],
    revision text,
    last_modified timestamptz,
    catalog_updated_at timestamptz NOT NULL DEFAULT now(),
    last_synced_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    search_vector tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(namespace || '/' || name, '')), 'A')
        || setweight(to_tsvector('simple', coalesce(description, '')), 'B')
    ) STORED,

    CONSTRAINT datasets_namespace_name_key UNIQUE (namespace, name),
    CONSTRAINT datasets_review_kind_config_chk CHECK (
        review_config ->> 'kind' = review_kind
    ),
    CONSTRAINT datasets_auto_review_kind_config_chk CHECK (
        auto_review_config ->> 'kind' = auto_review_kind
    ),
    CONSTRAINT datasets_review_override_not_none_chk CHECK (
        NOT review_override OR review_kind <> 'none' OR true
    )
);

COMMENT ON COLUMN datasets.review_override IS
    'True when an admin manually classified the dataset; sync updates auto_* columns but leaves effective review_kind/review_config untouched.';

-- Full-text search and fuzzy prefix matching over repo name and description.
CREATE INDEX datasets_search_vector_idx ON datasets USING gin (search_vector);
CREATE INDEX datasets_name_trgm_idx ON datasets USING gin (name gin_trgm_ops);
CREATE INDEX datasets_namespace_trgm_idx ON datasets USING gin (namespace gin_trgm_ops);
CREATE INDEX datasets_description_trgm_idx ON datasets USING gin (description gin_trgm_ops);

-- Multi-select filters.
CREATE INDEX datasets_languages_idx ON datasets USING gin (languages);
CREATE INDEX datasets_task_categories_idx ON datasets USING gin (task_categories);
CREATE INDEX datasets_modalities_idx ON datasets USING gin (modalities);
CREATE INDEX datasets_license_idx ON datasets (license);
CREATE INDEX datasets_size_category_idx ON datasets (size_category);
CREATE INDEX datasets_source_idx ON datasets (source);

-- Public listing and sort paths only ever read visible rows.
CREATE INDEX datasets_visible_updated_idx ON datasets (updated_at DESC) WHERE NOT hidden;
CREATE INDEX datasets_visible_downloads_idx ON datasets (downloads DESC) WHERE NOT hidden;
CREATE INDEX datasets_visible_likes_idx ON datasets (likes DESC) WHERE NOT hidden;
CREATE INDEX datasets_visible_name_idx ON datasets (namespace, name) WHERE NOT hidden;
CREATE INDEX datasets_featured_updated_idx ON datasets (updated_at DESC) WHERE featured AND NOT hidden;

CREATE TRIGGER datasets_set_updated_at
BEFORE UPDATE ON datasets
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE dataset_configs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    dataset_id uuid NOT NULL REFERENCES datasets (id) ON DELETE CASCADE,
    name text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 100),
    features jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(features) = 'array'),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT dataset_configs_dataset_name_key UNIQUE (dataset_id, name)
);

CREATE INDEX dataset_configs_dataset_id_idx ON dataset_configs (dataset_id);

CREATE TRIGGER dataset_configs_set_updated_at
BEFORE UPDATE ON dataset_configs
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE dataset_splits (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    config_id uuid NOT NULL REFERENCES dataset_configs (id) ON DELETE CASCADE,
    name text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 100),
    num_examples bigint NOT NULL DEFAULT 0 CHECK (num_examples >= 0),
    num_bytes bigint CHECK (num_bytes IS NULL OR num_bytes >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT dataset_splits_config_name_key UNIQUE (config_id, name)
);

CREATE INDEX dataset_splits_config_id_idx ON dataset_splits (config_id);

CREATE TRIGGER dataset_splits_set_updated_at
BEFORE UPDATE ON dataset_splits
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE dataset_files (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    dataset_id uuid NOT NULL REFERENCES datasets (id) ON DELETE CASCADE,
    path text NOT NULL CHECK (char_length(btrim(path)) BETWEEN 1 AND 500),
    size_bytes bigint NOT NULL DEFAULT 0 CHECK (size_bytes >= 0),
    lfs boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT dataset_files_dataset_path_key UNIQUE (dataset_id, path)
);

CREATE INDEX dataset_files_dataset_id_idx ON dataset_files (dataset_id);

CREATE TRIGGER dataset_files_set_updated_at
BEFORE UPDATE ON dataset_files
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE dataset_quality (
    dataset_id uuid PRIMARY KEY REFERENCES datasets (id) ON DELETE CASCADE,
    revision text,
    reviewed_rows bigint NOT NULL DEFAULT 0 CHECK (reviewed_rows >= 0),
    total_rows bigint NOT NULL DEFAULT 0 CHECK (total_rows >= 0),
    coverage double precision NOT NULL DEFAULT 0 CHECK (coverage >= 0 AND coverage <= 1),
    approval_rate double precision CHECK (
        approval_rate IS NULL OR (approval_rate >= 0 AND approval_rate <= 1)
    ),
    wilson_lower_bound double precision CHECK (
        wilson_lower_bound IS NULL OR (wilson_lower_bound >= 0 AND wilson_lower_bound <= 1)
    ),
    votes_good bigint NOT NULL DEFAULT 0 CHECK (votes_good >= 0),
    votes_bad bigint NOT NULL DEFAULT 0 CHECK (votes_bad >= 0),
    votes_unsure bigint NOT NULL DEFAULT 0 CHECK (votes_unsure >= 0),
    status text NOT NULL DEFAULT 'unrated' CHECK (
        status IN ('verified', 'needs_review', 'disputed', 'unrated')
    ),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT dataset_quality_reviewed_within_total_chk CHECK (reviewed_rows <= total_rows),
    CONSTRAINT dataset_quality_wilson_requires_decided_chk CHECK (
        wilson_lower_bound IS NULL OR votes_good + votes_bad > 0
    )
);

CREATE INDEX dataset_quality_status_idx ON dataset_quality (status);
CREATE INDEX dataset_quality_score_idx ON dataset_quality (wilson_lower_bound DESC NULLS LAST);

CREATE TRIGGER dataset_quality_set_updated_at
BEFORE UPDATE ON dataset_quality
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE IF EXISTS dataset_quality;
DROP TABLE IF EXISTS dataset_files;
DROP TABLE IF EXISTS dataset_splits;
DROP TABLE IF EXISTS dataset_configs;
DROP TABLE IF EXISTS datasets;
