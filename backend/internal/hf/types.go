// Package hf provides a typed, resilient client for the Hugging Face Hub API,
// raw dataset READMEs, and the Hugging Face datasets-server.
package hf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// GateStatus represents the Hub's gated flag, which may be a boolean or one of
// "auto" / "manual" in API responses. The zero value means not gated.
type GateStatus string

// UnmarshalJSON accepts boolean, string, and null representations.
func (g *GateStatus) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("false")) {
		*g = ""
		return nil
	}
	if bytes.Equal(trimmed, []byte("true")) {
		*g = "true"
		return nil
	}
	var value string
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return fmt.Errorf("hf: gated flag must be bool or string: %w", err)
	}
	if value == "" || strings.EqualFold(value, "false") {
		*g = ""
		return nil
	}
	*g = GateStatus(value)
	return nil
}

// IsGated reports whether access to the repository is restricted.
func (g GateStatus) IsGated() bool {
	return g != ""
}

// StringList decodes Hub card fields that may be either a single string or an
// array of strings.
type StringList []string

// UnmarshalJSON accepts a string, an array of strings, or null.
func (l *StringList) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*l = nil
		return nil
	}
	switch trimmed[0] {
	case '[':
		var values []string
		if err := json.Unmarshal(trimmed, &values); err != nil {
			return fmt.Errorf("hf: string list must contain strings: %w", err)
		}
		*l = values
		return nil
	case '"':
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return fmt.Errorf("hf: string list value: %w", err)
		}
		if value == "" {
			*l = nil
		} else {
			*l = []string{value}
		}
		return nil
	default:
		return fmt.Errorf("hf: expected string or array of strings, got %s", trimmed)
	}
}

// Dataset is the Hub API metadata for a single dataset repository.
type Dataset struct {
	ID           string     `json:"id"`
	Author       string     `json:"author"`
	SHA          string     `json:"sha"`
	Description  string     `json:"description"`
	CreatedAt    time.Time  `json:"createdAt"`
	LastModified time.Time  `json:"lastModified"`
	Private      bool       `json:"private"`
	Gated        GateStatus `json:"gated"`
	Disabled     bool       `json:"disabled"`
	Downloads    int64      `json:"downloads"`
	Likes        int64      `json:"likes"`
	Tags         []string   `json:"tags"`
	CardData     CardData   `json:"cardData"`
	Siblings     []Sibling  `json:"siblings"`
	UsedStorage  int64      `json:"usedStorage"`
}

// Repo returns the repository id, falling back to author/name if needed.
func (d Dataset) Repo() string {
	if d.ID != "" {
		return d.ID
	}
	return ""
}

// Restricted reports whether the repository is private, disabled, or gated and
// therefore should not be shown in the public catalog.
func (d Dataset) Restricted() bool {
	return d.Private || d.Disabled || d.Gated.IsGated()
}

// CardData is the parsed YAML card metadata exposed by the Hub API.
type CardData struct {
	License        string       `json:"license"`
	PrettyName     string       `json:"pretty_name"`
	TaskCategories StringList   `json:"task_categories"`
	Languages      StringList   `json:"language"`
	SizeCategories StringList   `json:"size_categories"`
	Tags           StringList   `json:"tags"`
	Configs        []ConfigData `json:"configs"`
	DatasetInfo    DatasetInfo  `json:"dataset_info"`
}

// ConfigData describes a dataset configuration and its file globs.
type ConfigData struct {
	ConfigName string     `json:"config_name"`
	DataFiles  []DataFile `json:"data_files"`
}

// DataFile maps a split name to a file pattern.
type DataFile struct {
	Split string `json:"split"`
	Path  string `json:"path"`
}

// DatasetInfo is the normalized dataset metadata embedded in a dataset card.
type DatasetInfo struct {
	Features     []Feature   `json:"features"`
	Splits       []SplitInfo `json:"splits"`
	DownloadSize int64       `json:"download_size"`
	DatasetSize  float64     `json:"dataset_size"`
}

// Feature is a column in a dataset schema. DType keeps the original Hub
// representation (a string or a structured object such as audio sampling rate).
type Feature struct {
	Name  string          `json:"name"`
	DType json.RawMessage `json:"dtype"`
}

// TypeName returns the feature kind: a plain string or the object key (for
// example "audio" or "class_label").
func (f Feature) TypeName() string {
	trimmed := bytes.TrimSpace(f.DType)
	if len(trimmed) == 0 {
		return ""
	}
	if trimmed[0] == '"' {
		var name string
		if err := json.Unmarshal(trimmed, &name); err == nil {
			return name
		}
		return ""
	}
	if trimmed[0] == '{' {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &object); err == nil {
			for key := range object {
				return key
			}
		}
	}
	return ""
}

// SplitInfo describes a split declared in card data.
type SplitInfo struct {
	Name        string  `json:"name"`
	NumBytes    float64 `json:"num_bytes"`
	NumExamples int64   `json:"num_examples"`
}

// Sibling is a file stored in a dataset repository.
type Sibling struct {
	RFilename string   `json:"rfilename"`
	BlobID    string   `json:"blobId"`
	Size      int64    `json:"size"`
	LFS       *LFSInfo `json:"lfs,omitempty"`
}

// LFSInfo describes Git LFS metadata for a repository file.
type LFSInfo struct {
	SHA256      string `json:"sha256"`
	Size        int64  `json:"size"`
	PointerSize int    `json:"pointerSize"`
}

// SplitRef identifies one config/split pair on the datasets-server.
type SplitRef struct {
	Dataset string `json:"dataset"`
	Config  string `json:"config"`
	Split   string `json:"split"`
}

// FailedSplit is an upstream split-processing error from the datasets-server.
type FailedSplit struct {
	Dataset string `json:"dataset"`
	Config  string `json:"config"`
	Split   string `json:"split"`
	Error   string `json:"error"`
}

// SplitsResponse is returned by GET /splits.
type SplitsResponse struct {
	Splits  []SplitRef    `json:"splits"`
	Pending []SplitRef    `json:"pending"`
	Failed  []FailedSplit `json:"failed"`
}

// SizeResponse is returned by GET /size.
type SizeResponse struct {
	Size    SizeDetails       `json:"size"`
	Pending []json.RawMessage `json:"pending"`
	Failed  []json.RawMessage `json:"failed"`
	Partial bool              `json:"partial"`
}

// SizeDetails groups total, per-config, and per-split size information.
type SizeDetails struct {
	Dataset SizeDataset  `json:"dataset"`
	Configs []SizeConfig `json:"configs"`
	Splits  []SizeSplit  `json:"splits"`
}

// SizeDataset is the repository-wide size summary.
type SizeDataset struct {
	Dataset               string `json:"dataset"`
	NumBytesOriginalFiles int64  `json:"num_bytes_original_files"`
	NumBytesParquetFiles  int64  `json:"num_bytes_parquet_files"`
	NumBytesMemory        int64  `json:"num_bytes_memory"`
	NumRows               int64  `json:"num_rows"`
	EstimatedNumRows      *int64 `json:"estimated_num_rows"`
}

// SizeConfig is the per-config size summary.
type SizeConfig struct {
	Dataset               string `json:"dataset"`
	Config                string `json:"config"`
	NumBytesOriginalFiles int64  `json:"num_bytes_original_files"`
	NumBytesParquetFiles  int64  `json:"num_bytes_parquet_files"`
	NumBytesMemory        int64  `json:"num_bytes_memory"`
	NumRows               int64  `json:"num_rows"`
	NumColumns            int    `json:"num_columns"`
	EstimatedNumRows      *int64 `json:"estimated_num_rows"`
}

// SizeSplit is the per-split size summary.
type SizeSplit struct {
	Dataset              string `json:"dataset"`
	Config               string `json:"config"`
	Split                string `json:"split"`
	NumBytesParquetFiles int64  `json:"num_bytes_parquet_files"`
	NumBytesMemory       int64  `json:"num_bytes_memory"`
	NumRows              int64  `json:"num_rows"`
	NumColumns           int    `json:"num_columns"`
	EstimatedNumRows     *int64 `json:"estimated_num_rows"`
}

// FeatureType is the datasets-server feature type object. Raw keeps the full
// upstream object (class names, nested features, struct fields) because the
// typed fields only cover the common scalar and media cases.
type FeatureType struct {
	Type         string          `json:"_type"`
	DType        json.RawMessage `json:"dtype,omitempty"`
	SamplingRate int             `json:"sampling_rate,omitempty"`
	Raw          json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the typed fields and keeps the raw object.
func (f *FeatureType) UnmarshalJSON(data []byte) error {
	type plain FeatureType
	var decoded plain
	trimmed := bytes.TrimSpace(data)
	// Legacy list features are encoded as a one-element array; struct features
	// as an object without _type. Neither decodes into the typed fields.
	if len(trimmed) > 0 && trimmed[0] == '{' {
		if err := json.Unmarshal(trimmed, &decoded); err != nil {
			return fmt.Errorf("hf: feature type: %w", err)
		}
	}
	*f = FeatureType(decoded)
	f.Raw = append(json.RawMessage(nil), trimmed...)
	return nil
}

// MarshalJSON re-emits the raw upstream object when present.
func (f FeatureType) MarshalJSON() ([]byte, error) {
	if len(f.Raw) > 0 {
		return f.Raw, nil
	}
	type plain FeatureType
	return json.Marshal(plain(f))
}

// RowFeature is a feature entry in rows and first-rows responses.
type RowFeature struct {
	FeatureIdx int         `json:"feature_idx"`
	Name       string      `json:"name"`
	Type       FeatureType `json:"type"`
}

// Row is one dataset row with raw JSON cells keyed by column name.
type Row struct {
	RowIdx         int64                      `json:"row_idx"`
	Row            map[string]json.RawMessage `json:"row"`
	TruncatedCells []string                   `json:"truncated_cells"`
}

// FirstRowsResponse is returned by GET /first-rows.
type FirstRowsResponse struct {
	Dataset   string       `json:"dataset"`
	Config    string       `json:"config"`
	Split     string       `json:"split"`
	Features  []RowFeature `json:"features"`
	Rows      []Row        `json:"rows"`
	Truncated bool         `json:"truncated"`
}

// RowsResponse is returned by GET /rows and GET /filter.
type RowsResponse struct {
	Features       []RowFeature `json:"features"`
	Rows           []Row        `json:"rows"`
	NumRowsTotal   int64        `json:"num_rows_total"`
	NumRowsPerPage int          `json:"num_rows_per_page"`
	Partial        bool         `json:"partial"`
}

// StatisticsResponse is returned by GET /statistics.
type StatisticsResponse struct {
	NumExamples int64              `json:"num_examples"`
	Statistics  []ColumnStatistics `json:"statistics"`
	Partial     bool               `json:"partial"`
}

// ColumnStatistics keeps the upstream per-column stats object intact.
type ColumnStatistics struct {
	ColumnName       string          `json:"column_name"`
	ColumnType       string          `json:"column_type"`
	ColumnStatistics json.RawMessage `json:"column_statistics"`
}
