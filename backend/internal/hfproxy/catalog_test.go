package hfproxy

import (
	"context"
	"errors"
	"testing"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/db"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/testdb"
)

func TestDBCatalogLookup(t *testing.T) {
	pool := testdb.Open(t)
	ctx := context.Background()
	for _, sql := range []string{
		`INSERT INTO datasets (namespace, name, license, source, review_kind, revision, hidden) VALUES
		   ('galsenai', 'wolof_tts', 'mit', 'galsenai', 'none', 'abc123', false),
		   ('galsenai', 'gone', 'mit', 'galsenai', 'none', NULL, true)`,
		`INSERT INTO dataset_configs (dataset_id, name, features)
		   SELECT id, 'default', '[]'::jsonb FROM datasets WHERE name = 'wolof_tts'`,
		`INSERT INTO dataset_splits (config_id, name, num_examples, num_bytes)
		   SELECT c.id, s.name, s.n, s.b FROM dataset_configs c,
		     (VALUES ('train', 36009::bigint, 42::bigint), ('test', 4001::bigint, NULL::bigint)) AS s(name, n, b)`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	catalog := DBCatalog{Queries: db.New(pool)}

	ds, err := catalog.LookupDataset(ctx, "galsenai", "wolof_tts")
	if err != nil {
		t.Fatal(err)
	}
	if ds.Repo() != "galsenai/wolof_tts" || ds.Revision != "abc123" || len(ds.Configs) != 1 || len(ds.Configs[0].Splits) != 2 {
		t.Fatalf("dataset = %+v", ds)
	}
	splits := map[string]StoredSplit{}
	for _, split := range ds.Configs[0].Splits {
		splits[split.Name] = split
	}
	if splits["train"].NumExamples != 36009 || splits["train"].NumBytes == nil || *splits["train"].NumBytes != 42 || splits["test"].NumBytes != nil {
		t.Errorf("splits = %+v", splits)
	}

	for _, name := range []string{"gone", "missing"} {
		if _, err := catalog.LookupDataset(ctx, "galsenai", name); !errors.Is(err, ErrDatasetNotFound) {
			t.Errorf("%s: err = %v, want ErrDatasetNotFound", name, err)
		}
	}
}
