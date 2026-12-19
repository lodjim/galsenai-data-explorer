package hfproxy

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/db"
)

// ErrDatasetNotFound means the repo is not a visible catalog dataset.
var ErrDatasetNotFound = errors.New("hfproxy: dataset not in catalog")

// Dataset is the catalog metadata the proxy validates requests against.
type Dataset struct {
	Namespace string
	Name      string
	// Revision is the Hub commit the catalog last synced; it is part of every
	// cache key so a new commit never serves stale rows.
	Revision string
	Configs  []StoredConfig
}

// Repo returns namespace/name.
func (d Dataset) Repo() string { return d.Namespace + "/" + d.Name }

// StoredConfig is a config recorded by catalog sync.
type StoredConfig struct {
	Name   string
	Splits []StoredSplit
}

// StoredSplit is a split recorded by catalog sync.
type StoredSplit struct {
	Name        string
	NumExamples int64
	NumBytes    *int64
}

// Catalog resolves catalog datasets.
type Catalog interface {
	LookupDataset(ctx context.Context, namespace, name string) (Dataset, error)
}

// Queries is the subset of sqlc queries DBCatalog needs.
type Queries interface {
	GetDatasetByRepo(ctx context.Context, arg db.GetDatasetByRepoParams) (db.Dataset, error)
	ListDatasetConfigs(ctx context.Context, datasetID uuid.UUID) ([]db.DatasetConfig, error)
	ListDatasetSplits(ctx context.Context, datasetID uuid.UUID) ([]db.DatasetSplit, error)
}

// DBCatalog implements Catalog with Postgres.
type DBCatalog struct {
	Queries Queries
}

// LookupDataset loads a visible dataset with its configs and splits.
func (c DBCatalog) LookupDataset(ctx context.Context, namespace, name string) (Dataset, error) {
	row, err := c.Queries.GetDatasetByRepo(ctx, db.GetDatasetByRepoParams{Namespace: namespace, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		return Dataset{}, ErrDatasetNotFound
	}
	if err != nil {
		return Dataset{}, fmt.Errorf("lookup dataset: %w", err)
	}
	configs, err := c.Queries.ListDatasetConfigs(ctx, row.ID)
	if err != nil {
		return Dataset{}, fmt.Errorf("list configs: %w", err)
	}
	splits, err := c.Queries.ListDatasetSplits(ctx, row.ID)
	if err != nil {
		return Dataset{}, fmt.Errorf("list splits: %w", err)
	}
	byConfig := map[uuid.UUID][]StoredSplit{}
	for _, split := range splits {
		stored := StoredSplit{Name: split.Name, NumExamples: split.NumExamples}
		if split.NumBytes.Valid {
			size := split.NumBytes.Int64
			stored.NumBytes = &size
		}
		byConfig[split.ConfigID] = append(byConfig[split.ConfigID], stored)
	}
	dataset := Dataset{Namespace: row.Namespace, Name: row.Name, Revision: row.Revision.String}
	for _, cfg := range configs {
		dataset.Configs = append(dataset.Configs, StoredConfig{Name: cfg.Name, Splits: byConfig[cfg.ID]})
	}
	return dataset, nil
}
