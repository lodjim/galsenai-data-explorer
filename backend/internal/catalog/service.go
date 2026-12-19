package catalog

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/db"
)

var (
	// ErrNotFound means the dataset does not exist or is hidden.
	ErrNotFound = errors.New("dataset not found")
	// ErrInvalidFile means a download path is malformed or not stored for the dataset.
	ErrInvalidFile = errors.New("invalid dataset file")
)

const (
	maxFilePathLength = 500
	readmeCacheSize   = 256
)

// Config configures the catalog service.
type Config struct {
	Queries db.Querier
	Logger  *slog.Logger
	// IPHashKey keys the HMAC used to store download IPs. When empty a random
	// per-process key is used, so hashes are not comparable across restarts.
	IPHashKey string
}

// Service implements the public catalog read paths.
type Service struct {
	queries db.Querier
	logger  *slog.Logger
	ipKey   []byte

	readmeMu    sync.Mutex
	readmeCache map[string]renderedReadme
}

type renderedReadme struct {
	html     string
	citation string
}

// New creates a catalog service.
func New(cfg Config) (*Service, error) {
	if cfg.Queries == nil {
		return nil, errors.New("catalog: queries are required")
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	key := []byte(cfg.IPHashKey)
	if len(key) == 0 {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, fmt.Errorf("catalog: generate ip hash key: %w", err)
		}
	}
	return &Service{
		queries:     cfg.Queries,
		logger:      logger,
		ipKey:       key,
		readmeCache: map[string]renderedReadme{},
	}, nil
}

// List returns one page of visible datasets matching the query.
func (s *Service) List(ctx context.Context, q ListQuery) (Page, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage < 1 || q.PerPage > MaxPerPage {
		q.PerPage = DefaultPerPage
	}
	if q.Sort == "" {
		q.Sort = "updated"
	}

	filters := filterParams(q)
	total, err := s.queries.CountPublicDatasets(ctx, filters)
	if err != nil {
		return Page{}, fmt.Errorf("count datasets: %w", err)
	}

	page := Page{Items: []DatasetSummary{}, Page: q.Page, PerPage: q.PerPage, Total: total}
	page.TotalPages = int((total + int64(q.PerPage) - 1) / int64(q.PerPage))
	offset := int64(q.Page-1) * int64(q.PerPage)
	if total == 0 || offset >= total {
		return page, nil
	}

	rows, err := s.queries.ListPublicDatasets(ctx, db.ListPublicDatasetsParams{
		Search:         filters.Search,
		PrefixQuery:    filters.PrefixQuery,
		SearchLike:     filters.SearchLike,
		Languages:      filters.Languages,
		TaskCategories: filters.TaskCategories,
		Modalities:     filters.Modalities,
		Licenses:       filters.Licenses,
		SizeCategory:   filters.SizeCategory,
		Source:         filters.Source,
		Featured:       filters.Featured,
		Sort:           q.Sort,
		OffsetCount:    int32(offset),    //nolint:gosec // bounded by maxPage * MaxPerPage
		LimitCount:     int32(q.PerPage), //nolint:gosec // 1..MaxPerPage
	})
	if err != nil {
		return Page{}, fmt.Errorf("list datasets: %w", err)
	}

	codes := []string{}
	for _, row := range rows {
		codes = append(codes, row.Languages...)
	}
	names, err := s.languageNames(ctx, codes)
	if err != nil {
		return Page{}, err
	}
	for _, row := range rows {
		page.Items = append(page.Items, summaryFromRow(row, names))
	}
	return page, nil
}

func filterParams(q ListQuery) db.CountPublicDatasetsParams {
	params := db.CountPublicDatasetsParams{
		Languages:      q.Languages,
		TaskCategories: q.Tasks,
		Modalities:     q.Modalities,
		Licenses:       q.Licenses,
		SizeCategory:   optionalText(q.Size),
		Source:         optionalText(q.Source),
	}
	if q.Featured != nil {
		params.Featured = pgtype.Bool{Bool: *q.Featured, Valid: true}
	}
	if q.Q != "" {
		params.Search = optionalText(q.Q)
		params.SearchLike = optionalText(likePattern(q.Q))
		params.PrefixQuery = optionalText(prefixTSQuery(q.Q))
	}
	return params
}

// Facets returns filter values with counts over visible datasets.
func (s *Service) Facets(ctx context.Context) (Facets, error) {
	facets := Facets{
		Languages: []FacetBucket{}, Tasks: []FacetBucket{}, Modalities: []FacetBucket{},
		Licenses: []FacetBucket{}, Sizes: []FacetBucket{}, Sources: []FacetBucket{},
	}

	languages, err := s.queries.ListLanguageFacets(ctx)
	if err != nil {
		return Facets{}, fmt.Errorf("language facets: %w", err)
	}
	for _, row := range languages {
		facets.Languages = append(facets.Languages, FacetBucket{Value: row.Value, Label: languageName(row.Value, row.Label), Count: row.Count})
	}

	tasks, err := s.queries.ListTaskFacets(ctx)
	if err != nil {
		return Facets{}, fmt.Errorf("task facets: %w", err)
	}
	for _, row := range tasks {
		facets.Tasks = append(facets.Tasks, FacetBucket{Value: row.Value, Label: labelFor(taskLabels, row.Value), Count: row.Count})
	}

	modalityRows, err := s.queries.ListModalityFacets(ctx)
	if err != nil {
		return Facets{}, fmt.Errorf("modality facets: %w", err)
	}
	for _, row := range modalityRows {
		facets.Modalities = append(facets.Modalities, FacetBucket{Value: row.Value, Label: labelFor(modalityLabels, row.Value), Count: row.Count})
	}

	licenses, err := s.queries.ListLicenseFacets(ctx)
	if err != nil {
		return Facets{}, fmt.Errorf("license facets: %w", err)
	}
	for _, row := range licenses {
		facets.Licenses = append(facets.Licenses, FacetBucket{Value: row.Value, Label: licenseLabel(row.Value), Count: row.Count})
	}

	sizes, err := s.queries.ListSizeFacets(ctx)
	if err != nil {
		return Facets{}, fmt.Errorf("size facets: %w", err)
	}
	// Order size buckets from smallest to largest, not alphabetically.
	for _, size := range sizeCategories {
		for _, row := range sizes {
			if row.Value == size {
				facets.Sizes = append(facets.Sizes, FacetBucket{Value: row.Value, Label: labelFor(sizeLabels, row.Value), Count: row.Count})
			}
		}
	}

	sourceRows, err := s.queries.ListSourceFacets(ctx)
	if err != nil {
		return Facets{}, fmt.Errorf("source facets: %w", err)
	}
	for _, row := range sourceRows {
		facets.Sources = append(facets.Sources, FacetBucket{Value: row.Value, Label: labelFor(sourceLabels, row.Value), Count: row.Count})
	}
	return facets, nil
}

// Stats returns platform totals.
func (s *Service) Stats(ctx context.Context) (Stats, error) {
	row, err := s.queries.GetPlatformStats(ctx)
	if err != nil {
		return Stats{}, fmt.Errorf("platform stats: %w", err)
	}
	return Stats{
		TotalDatasets:     row.TotalDatasets,
		TotalRows:         row.TotalRows,
		TotalLanguages:    row.TotalLanguages,
		TotalReviews:      row.TotalReviews,
		TotalContributors: row.TotalContributors,
		LastSyncAt:        timePtr(row.LastSyncAt),
	}, nil
}

// Detail returns the full metadata of a visible dataset.
func (s *Service) Detail(ctx context.Context, namespace, name string) (DatasetDetail, error) {
	dataset, err := s.queries.GetDatasetByRepo(ctx, db.GetDatasetByRepoParams{Namespace: namespace, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		return DatasetDetail{}, ErrNotFound
	}
	if err != nil {
		return DatasetDetail{}, fmt.Errorf("get dataset: %w", err)
	}

	configs, err := s.configs(ctx, dataset.ID)
	if err != nil {
		return DatasetDetail{}, err
	}
	fileRows, err := s.queries.ListPublicDatasetFiles(ctx, dataset.ID)
	if err != nil {
		return DatasetDetail{}, fmt.Errorf("list files: %w", err)
	}
	quality, err := s.queries.GetDatasetQuality(ctx, dataset.ID)
	hasQuality := true
	if errors.Is(err, pgx.ErrNoRows) {
		hasQuality = false
	} else if err != nil {
		return DatasetDetail{}, fmt.Errorf("get quality: %w", err)
	}
	names, err := s.languageNames(ctx, dataset.Languages)
	if err != nil {
		return DatasetDetail{}, err
	}

	var splitRows int64
	for _, cfg := range configs {
		for _, split := range cfg.Splits {
			splitRows += split.NumExamples
		}
	}

	summary := DatasetSummary{
		ID:             dataset.Namespace + "/" + dataset.Name,
		Namespace:      dataset.Namespace,
		Name:           dataset.Name,
		Description:    textPtr(dataset.Description),
		TaskCategories: nonNil(dataset.TaskCategories),
		Languages:      languagesFor(dataset.Languages, names),
		Modalities:     nonNil(dataset.Modalities),
		License:        dataset.License,
		SizeCategory:   dataset.SizeCategory,
		SizeBytes:      int8Ptr(dataset.SizeBytes),
		Downloads:      dataset.Downloads,
		Likes:          dataset.Likes,
		Featured:       dataset.Featured,
		Source:         dataset.Source,
		ReviewKind:     dataset.ReviewKind,
		Quality:        defaultQuality(splitRows),
		LastModified:   timePtr(dataset.LastModified),
	}
	if hasQuality {
		summary.Quality = QualitySummary{
			Status:           quality.Status,
			ReviewedRows:     quality.ReviewedRows,
			TotalRows:        quality.TotalRows,
			Coverage:         quality.Coverage,
			ApprovalRate:     float8Ptr(quality.ApprovalRate),
			WilsonLowerBound: float8Ptr(quality.WilsonLowerBound),
			VotesGood:        quality.VotesGood,
			VotesBad:         quality.VotesBad,
			VotesUnsure:      quality.VotesUnsure,
			UpdatedAt:        timePtr(quality.UpdatedAt),
		}
	}

	readme := s.renderReadme(dataset)
	citation := textPtr(dataset.Citation)
	if citation == nil && readme.citation != "" {
		citation = &readme.citation
	}

	files := make([]File, 0, len(fileRows))
	for _, file := range fileRows {
		files = append(files, File{
			Path:        file.Path,
			SizeBytes:   file.SizeBytes,
			LFS:         file.Lfs,
			DownloadURL: DownloadPath(dataset.Namespace, dataset.Name, file.Path),
		})
	}

	detail := DatasetDetail{
		DatasetSummary: summary,
		HFURL:          HubDatasetURL(dataset.Namespace, dataset.Name),
		ReadmeMarkdown: dataset.ReadmeMarkdown,
		ReadmeHTML:     readme.html,
		Citation:       citation,
		Configs:        configs,
		Files:          files,
		Tags:           nonNil(dataset.Tags),
	}
	if dataset.CreatedAt.Valid {
		detail.CreatedAt = dataset.CreatedAt.Time.UTC()
	}
	if dataset.UpdatedAt.Valid {
		detail.UpdatedAt = dataset.UpdatedAt.Time.UTC()
	}
	return detail, nil
}

func (s *Service) configs(ctx context.Context, datasetID uuid.UUID) ([]DatasetConfig, error) {
	configRows, err := s.queries.ListDatasetConfigs(ctx, datasetID)
	if err != nil {
		return nil, fmt.Errorf("list configs: %w", err)
	}
	splitRows, err := s.queries.ListDatasetSplits(ctx, datasetID)
	if err != nil {
		return nil, fmt.Errorf("list splits: %w", err)
	}
	splitsByConfig := map[uuid.UUID][]Split{}
	for _, split := range splitRows {
		splitsByConfig[split.ConfigID] = append(splitsByConfig[split.ConfigID], Split{
			Name:        split.Name,
			NumExamples: split.NumExamples,
			NumBytes:    int8Ptr(split.NumBytes),
		})
	}
	configs := make([]DatasetConfig, 0, len(configRows))
	for _, cfg := range configRows {
		splits := splitsByConfig[cfg.ID]
		if splits == nil {
			splits = []Split{}
		}
		sortSplits(splits)
		configs = append(configs, DatasetConfig{Name: cfg.Name, Splits: splits, Features: parseFeatures(cfg.Features)})
	}
	return configs, nil
}

// sortSplits orders the conventional splits first (train, validation, test).
func sortSplits(splits []Split) {
	rank := func(name string) int {
		switch strings.ToLower(name) {
		case "train":
			return 0
		case "validation", "valid", "dev":
			return 1
		case "test":
			return 2
		default:
			return 3
		}
	}
	for i := 1; i < len(splits); i++ {
		for j := i; j > 0; j-- {
			a, b := splits[j-1], splits[j]
			if rank(a.Name) < rank(b.Name) || (rank(a.Name) == rank(b.Name) && a.Name <= b.Name) {
				break
			}
			splits[j-1], splits[j] = b, a
		}
	}
}

func (s *Service) renderReadme(dataset db.Dataset) renderedReadme {
	key := dataset.ID.String() + "|" + dataset.Revision.String + "|" + dataset.UpdatedAt.Time.Format(time.RFC3339Nano)
	s.readmeMu.Lock()
	cached, ok := s.readmeCache[key]
	s.readmeMu.Unlock()
	if ok {
		return cached
	}
	rendered := renderedReadme{
		html:     RenderReadme(dataset.ReadmeMarkdown, dataset.Namespace, dataset.Name),
		citation: ExtractCitation(dataset.ReadmeMarkdown),
	}
	s.readmeMu.Lock()
	if len(s.readmeCache) >= readmeCacheSize {
		s.readmeCache = map[string]renderedReadme{}
	}
	s.readmeCache[key] = rendered
	s.readmeMu.Unlock()
	return rendered
}

// Download validates that file is stored for the dataset, records a download
// event, and returns the Hugging Face URL to redirect to. The redirect target
// is built only from stored metadata, so it cannot be an open redirect.
func (s *Service) Download(ctx context.Context, namespace, name, file, clientIP string) (string, error) {
	if !validFilePath(file) {
		return "", ErrInvalidFile
	}
	dataset, err := s.queries.GetDatasetByRepo(ctx, db.GetDatasetByRepoParams{Namespace: namespace, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get dataset: %w", err)
	}
	stored, err := s.queries.GetPublicDatasetFile(ctx, db.GetPublicDatasetFileParams{ID: dataset.ID, Path: file})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidFile
	}
	if err != nil {
		return "", fmt.Errorf("get dataset file: %w", err)
	}

	event := db.RecordDownloadEventParams{
		DatasetID: dataset.ID,
		FilePath:  pgtype.Text{String: stored.Path, Valid: true},
		Bytes:     pgtype.Int8{Int64: stored.SizeBytes, Valid: true},
	}
	if clientIP != "" {
		event.IpHash = pgtype.Text{String: s.hashIP(clientIP), Valid: true}
	}
	// A failed event must not block the download.
	if _, err := s.queries.RecordDownloadEvent(ctx, event); err != nil {
		s.logger.WarnContext(ctx, "record download event failed",
			"dataset", dataset.Namespace+"/"+dataset.Name, "file", stored.Path, "error", err)
	}
	return HubFileURL(dataset.Namespace, dataset.Name, stored.Path), nil
}

func (s *Service) hashIP(ip string) string {
	mac := hmac.New(sha256.New, s.ipKey)
	_, _ = mac.Write([]byte(ip))
	return hex.EncodeToString(mac.Sum(nil))
}

func validFilePath(path string) bool {
	if path == "" || len(path) > maxFilePathLength || !utf8.ValidString(path) {
		return false
	}
	if strings.HasPrefix(path, "/") || strings.Contains(path, `\`) || strings.ContainsFunc(path, unicode.IsControl) {
		return false
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

// HubDatasetURL is the public Hugging Face page of a dataset.
func HubDatasetURL(namespace, name string) string {
	return HubBaseURL + "/datasets/" + url.PathEscape(namespace) + "/" + url.PathEscape(name)
}

// HubFileURL is the Hugging Face download URL of a repository file.
func HubFileURL(namespace, name, path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return HubDatasetURL(namespace, name) + "/resolve/main/" + strings.Join(segments, "/") + "?download=true"
}

// DownloadPath is the same-origin API path that records and redirects a download.
func DownloadPath(namespace, name, path string) string {
	return "/api/v1/datasets/" + url.PathEscape(namespace) + "/" + url.PathEscape(name) + "/download?file=" + url.QueryEscape(path)
}

func (s *Service) languageNames(ctx context.Context, codes []string) (map[string]string, error) {
	names := map[string]string{}
	if len(codes) == 0 {
		return names, nil
	}
	rows, err := s.queries.ListLanguagesByCodes(ctx, unique(codes))
	if err != nil {
		return nil, fmt.Errorf("list languages: %w", err)
	}
	for _, row := range rows {
		names[row.Code] = row.Name
	}
	return names, nil
}

func summaryFromRow(row db.ListPublicDatasetsRow, names map[string]string) DatasetSummary {
	summary := DatasetSummary{
		ID:             row.Namespace + "/" + row.Name,
		Namespace:      row.Namespace,
		Name:           row.Name,
		Description:    textPtr(row.Description),
		TaskCategories: nonNil(row.TaskCategories),
		Languages:      languagesFor(row.Languages, names),
		Modalities:     nonNil(row.Modalities),
		License:        row.License,
		SizeCategory:   row.SizeCategory,
		SizeBytes:      int8Ptr(row.SizeBytes),
		Downloads:      row.Downloads,
		Likes:          row.Likes,
		Featured:       row.Featured,
		Source:         row.Source,
		ReviewKind:     row.ReviewKind,
		Quality:        defaultQuality(row.SplitRows),
		LastModified:   timePtr(row.LastModified),
	}
	if row.QualityStatus.Valid {
		summary.Quality = QualitySummary{
			Status:           row.QualityStatus.String,
			ReviewedRows:     row.QualityReviewedRows.Int64,
			TotalRows:        row.QualityTotalRows.Int64,
			Coverage:         row.QualityCoverage.Float64,
			ApprovalRate:     float8Ptr(row.QualityApprovalRate),
			WilsonLowerBound: float8Ptr(row.QualityWilsonLowerBound),
			VotesGood:        row.QualityVotesGood.Int64,
			VotesBad:         row.QualityVotesBad.Int64,
			VotesUnsure:      row.QualityVotesUnsure.Int64,
			UpdatedAt:        timePtr(row.QualityUpdatedAt),
		}
	}
	return summary
}

func defaultQuality(totalRows int64) QualitySummary {
	return QualitySummary{Status: "unrated", TotalRows: totalRows}
}

func languagesFor(codes []string, names map[string]string) []Language {
	out := make([]Language, 0, len(codes))
	for _, code := range codes {
		out = append(out, Language{Code: code, Name: languageName(code, names[code])})
	}
	return out
}

func unique(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func optionalText(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func textPtr(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	v := value.String
	return &v
}

func int8Ptr(value pgtype.Int8) *int64 {
	if !value.Valid {
		return nil
	}
	v := value.Int64
	return &v
}

func float8Ptr(value pgtype.Float8) *float64 {
	if !value.Valid {
		return nil
	}
	v := value.Float64
	return &v
}

func timePtr(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	v := value.Time.UTC()
	return &v
}
