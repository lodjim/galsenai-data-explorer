package hfproxy

import (
	"encoding/json"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/catalog"
)

// FeatureSchema is the normalized column schema shared with the catalog API.
type FeatureSchema = catalog.FeatureSchema

// SplitInfo is a split with its row count and size.
type SplitInfo struct {
	Split       string `json:"split"`
	NumExamples int64  `json:"num_examples"`
	NumBytes    *int64 `json:"num_bytes"`
}

// ConfigSplits groups the splits of one config.
type ConfigSplits struct {
	Config string      `json:"config"`
	Splits []SplitInfo `json:"splits"`
}

// SplitsResponse is the body of GET .../splits.
type SplitsResponse struct {
	Dataset string         `json:"dataset"`
	Configs []ConfigSplits `json:"configs"`
}

// SizeSplit is the size of one split.
type SizeSplit struct {
	Split    string `json:"split"`
	NumRows  *int64 `json:"num_rows"`
	NumBytes *int64 `json:"num_bytes"`
}

// SizeConfig is the size of one config.
type SizeConfig struct {
	Config string      `json:"config"`
	Splits []SizeSplit `json:"splits"`
}

// SizeResponse is the body of GET .../size.
type SizeResponse struct {
	Dataset    string       `json:"dataset"`
	TotalBytes *int64       `json:"total_bytes"`
	Configs    []SizeConfig `json:"configs"`
}

// RowMedia describes a media cell. URL is a same-origin API path: signed
// Hugging Face asset URLs never reach the browser.
type RowMedia struct {
	Kind        string   `json:"kind"`
	URL         string   `json:"url"`
	ContentType *string  `json:"content_type"`
	DurationMS  *float64 `json:"duration_ms"`
	Width       *int     `json:"width"`
	Height      *int     `json:"height"`
	SizeBytes   *int64   `json:"size_bytes"`
}

// RowData is one normalized row. Media columns are null in Data and described
// in Media instead.
type RowData struct {
	RowIdx         int64                      `json:"row_idx"`
	RowHash        string                     `json:"row_hash"`
	TruncatedCells []string                   `json:"truncated_cells"`
	Data           map[string]json.RawMessage `json:"data"`
	Media          map[string]RowMedia        `json:"media"`
}

// FirstRowsResponse is the body of GET .../first-rows.
type FirstRowsResponse struct {
	Dataset  string          `json:"dataset"`
	Config   string          `json:"config"`
	Split    string          `json:"split"`
	Features []FeatureSchema `json:"features"`
	Rows     []RowData       `json:"rows"`
	Partial  bool            `json:"partial"`
}

// RowsResponse is the body of GET .../rows and GET .../filter.
type RowsResponse struct {
	Dataset   string          `json:"dataset"`
	Config    string          `json:"config"`
	Split     string          `json:"split"`
	Features  []FeatureSchema `json:"features"`
	Rows      []RowData       `json:"rows"`
	Offset    int64           `json:"offset"`
	Length    int             `json:"length"`
	TotalRows *int64          `json:"total_rows"`
	Where     *string         `json:"where"`
	OrderBy   *string         `json:"orderby"`

	// sources maps mediaKey-style "row_idx\x1fcolumn" to the upstream asset,
	// so the media endpoint can resolve cells from a cached page.
	sources map[string]mediaSource
}

// HistogramBucket is one histogram bin or category count.
type HistogramBucket struct {
	Bucket string `json:"bucket"`
	Count  int64  `json:"count"`
}

// ColumnStatistics is the normalized statistics of one column.
type ColumnStatistics struct {
	Type          string            `json:"type"`
	Count         int64             `json:"count"`
	NullCount     int64             `json:"null_count"`
	DistinctCount *int64            `json:"distinct_count"`
	Min           any               `json:"min"`
	Max           any               `json:"max"`
	Mean          *float64          `json:"mean"`
	Std           *float64          `json:"std"`
	Median        *float64          `json:"median"`
	Histogram     []HistogramBucket `json:"histogram"`
}

// StatisticsResponse is the body of GET .../statistics.
type StatisticsResponse struct {
	Dataset string                      `json:"dataset"`
	Config  string                      `json:"config"`
	Split   string                      `json:"split"`
	Columns map[string]ColumnStatistics `json:"columns"`
}
