-- +goose Up
-- Catalog search: the 'simple' parser treats "galsenai/wolof_tts" as one
-- file-path token, so prefix queries such as "wolof:*" never matched repo
-- names. Index the repo id split into words instead.
DROP INDEX IF EXISTS datasets_search_vector_idx;
ALTER TABLE datasets DROP COLUMN search_vector;
ALTER TABLE datasets ADD COLUMN search_vector tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('simple', regexp_replace(namespace || ' ' || name, '[^[:alnum:]]+', ' ', 'g')), 'A')
    || setweight(to_tsvector('simple', coalesce(description, '')), 'B')
) STORED;
CREATE INDEX datasets_search_vector_idx ON datasets USING gin (search_vector);

-- Download events keep only a keyed SHA-256 of the client IP (hex), never the IP.
ALTER TABLE download_events ADD COLUMN ip_hash text CHECK (ip_hash IS NULL OR ip_hash ~ '^[0-9a-f]{64}$');

-- +goose Down
ALTER TABLE download_events DROP COLUMN IF EXISTS ip_hash;

DROP INDEX IF EXISTS datasets_search_vector_idx;
ALTER TABLE datasets DROP COLUMN search_vector;
ALTER TABLE datasets ADD COLUMN search_vector tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('simple', coalesce(namespace || '/' || name, '')), 'A')
    || setweight(to_tsvector('simple', coalesce(description, '')), 'B')
) STORED;
CREATE INDEX datasets_search_vector_idx ON datasets USING gin (search_vector);
