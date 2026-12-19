// Package catalog serves the public dataset catalog: browse/search, facets,
// platform stats, dataset detail (with a sanitized README), and validated
// download redirects. Responses follow the OpenAPI contract in api/openapi.yaml.
package catalog

import "time"

// Language is a language code with its display name.
type Language struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// QualitySummary is the community quality aggregate shown on cards and detail.
type QualitySummary struct {
	Status           string     `json:"status"`
	ReviewedRows     int64      `json:"reviewed_rows"`
	TotalRows        int64      `json:"total_rows"`
	Coverage         float64    `json:"coverage"`
	ApprovalRate     *float64   `json:"approval_rate"`
	WilsonLowerBound *float64   `json:"wilson_lower_bound"`
	VotesGood        int64      `json:"votes_good"`
	VotesBad         int64      `json:"votes_bad"`
	VotesUnsure      int64      `json:"votes_unsure"`
	UpdatedAt        *time.Time `json:"updated_at"`
}

// DatasetSummary is one catalog entry (DatasetSummary in the contract).
type DatasetSummary struct {
	ID             string         `json:"id"`
	Namespace      string         `json:"namespace"`
	Name           string         `json:"name"`
	Description    *string        `json:"description"`
	TaskCategories []string       `json:"task_categories"`
	Languages      []Language     `json:"languages"`
	Modalities     []string       `json:"modalities"`
	License        string         `json:"license"`
	SizeCategory   string         `json:"size_category"`
	SizeBytes      *int64         `json:"size_bytes"`
	Downloads      int64          `json:"downloads"`
	Likes          int64          `json:"likes"`
	Featured       bool           `json:"featured"`
	Source         string         `json:"source"`
	ReviewKind     string         `json:"review_kind"`
	Quality        QualitySummary `json:"quality"`
	LastModified   *time.Time     `json:"last_modified"`
}

// FeatureSchema describes one column of a config.
type FeatureSchema struct {
	Name        string                   `json:"name"`
	Type        string                   `json:"type"`
	RawType     string                   `json:"raw_type,omitempty"`
	Nullable    bool                     `json:"nullable"`
	Description *string                  `json:"description"`
	Fields      map[string]FeatureSchema `json:"fields"`
	ClassNames  []string                 `json:"class_names"`
}

// Split is a split of a config with its size.
type Split struct {
	Name        string `json:"name"`
	NumExamples int64  `json:"num_examples"`
	NumBytes    *int64 `json:"num_bytes"`
}

// DatasetConfig is a dataset configuration with its splits and features.
type DatasetConfig struct {
	Name     string          `json:"name"`
	Splits   []Split         `json:"splits"`
	Features []FeatureSchema `json:"features"`
}

// File is a repository file exposed through the download redirect.
type File struct {
	Path        string `json:"path"`
	SizeBytes   int64  `json:"size_bytes"`
	LFS         bool   `json:"lfs"`
	DownloadURL string `json:"download_url"`
}

// DatasetDetail is the full dataset payload (DatasetDetail in the contract).
type DatasetDetail struct {
	DatasetSummary
	HFURL          string          `json:"hf_url"`
	ReadmeMarkdown string          `json:"readme_markdown"`
	ReadmeHTML     string          `json:"readme_html"`
	Citation       *string         `json:"citation"`
	Configs        []DatasetConfig `json:"configs"`
	Files          []File          `json:"files"`
	Tags           []string        `json:"tags"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// Page is a page of catalog results (PaginatedDatasets in the contract).
type Page struct {
	Items      []DatasetSummary `json:"items"`
	Page       int              `json:"page"`
	PerPage    int              `json:"per_page"`
	Total      int64            `json:"total"`
	TotalPages int              `json:"total_pages"`
}

// FacetBucket is one filter value with the number of visible datasets.
type FacetBucket struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Count int64  `json:"count"`
}

// Facets lists the available filter values (DatasetFacetsResponse).
type Facets struct {
	Languages  []FacetBucket `json:"languages"`
	Tasks      []FacetBucket `json:"tasks"`
	Modalities []FacetBucket `json:"modalities"`
	Licenses   []FacetBucket `json:"licenses"`
	Sizes      []FacetBucket `json:"sizes"`
	Sources    []FacetBucket `json:"sources"`
}

// Stats are platform totals for the landing page (PlatformStats).
type Stats struct {
	TotalDatasets     int64      `json:"total_datasets"`
	TotalRows         int64      `json:"total_rows"`
	TotalLanguages    int64      `json:"total_languages"`
	TotalReviews      int64      `json:"total_reviews"`
	TotalContributors int64      `json:"total_contributors"`
	LastSyncAt        *time.Time `json:"last_sync_at"`
}
