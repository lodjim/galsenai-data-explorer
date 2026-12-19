package catalogsync

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
)

var (
	repoSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,96}$`)
)

var allowedTaskCategories = map[string]struct{}{
	"automatic-speech-recognition": {},
	"text-to-speech":               {},
	"translation":                  {},
	"text-generation":              {},
	"text-classification":          {},
	"token-classification":         {},
	"sentence-similarity":          {},
	"summarization":                {},
	"question-answering":           {},
	"other":                        {},
}

var allowedModalities = map[string]struct{}{
	"text":       {},
	"audio":      {},
	"image":      {},
	"video":      {},
	"tabular":    {},
	"multimodal": {},
}

var modalityOrder = []string{"text", "audio", "image", "video", "tabular", "multimodal"}

var featureLanguageNames = map[string]string{
	"wo":         "wo",
	"wolof":      "wo",
	"fr":         "fr",
	"french":     "fr",
	"en":         "en",
	"english":    "en",
	"ff":         "ff",
	"fulfulde":   "ff",
	"fuc":        "fuc",
	"pulaar":     "ff",
	"srr":        "srr",
	"serer":      "srr",
	"mnk":        "mnk",
	"mandinka":   "mnk",
	"snk":        "snk",
	"soninke":    "snk",
	"dyo":        "dyo",
	"jola":       "dyo",
	"jola-fonyi": "dyo",
}

var metadataColumns = map[string]struct{}{
	"id":         {},
	"speaker_id": {},
	"speaker":    {},
	"locale":     {},
	"locale_id":  {},
	"gender":     {},
	"source":     {},
	"sources":    {},
	"language":   {},
	"lang":       {},
	"label":      {},
}

var responseColumnPreference = []string{
	"transcript",
	"transcription",
	"text",
	"sentence",
	"caption",
	"response",
	"target",
}

type desiredDataset struct {
	Namespace        string
	Name             string
	Description      pgtype.Text
	TaskCategories   []string
	Languages        []string
	Modalities       []string
	License          string
	SizeCategory     string
	SizeBytes        pgtype.Int8
	Downloads        int64
	Likes            int64
	Source           string
	ReviewKind       string
	ReviewConfig     []byte
	AutoReviewKind   string
	AutoReviewConfig []byte
	ReadmeMarkdown   string
	Tags             []string
	Revision         pgtype.Text
	LastModified     pgtype.Timestamptz
	Configs          []desiredConfig
	Files            []desiredFile
}

type desiredConfig struct {
	Name     string
	Features []byte
	Splits   []desiredSplit
}

type desiredSplit struct {
	Name        string
	NumExamples int64
	NumBytes    pgtype.Int8
}

type desiredFile struct {
	Path      string
	SizeBytes int64
	Lfs       bool
}

func splitRepo(repo string) (string, string, error) {
	repo = strings.TrimSpace(repo)
	parts := strings.Split(repo, "/")
	if len(parts) != 2 || !repoSegmentPattern.MatchString(parts[0]) || !repoSegmentPattern.MatchString(parts[1]) {
		return "", "", fmt.Errorf("invalid dataset repo %q", repo)
	}
	return parts[0], parts[1], nil
}

func buildDesired(
	repo string,
	detail hf.Dataset,
	readme string,
	splits hf.SplitsResponse,
	size hf.SizeResponse,
	splitsOK, sizeOK bool,
) (desiredDataset, error) {
	namespace, name, err := splitRepo(repo)
	if err != nil {
		return desiredDataset{}, err
	}

	allTags := normalizeTags(detail.Tags)
	card := detail.CardData
	taskCategories := normalizeTaskCategories(card, allTags)
	languages := normalizeLanguages(card, allTags, card.DatasetInfo.Features)
	modalities := normalizeModalities(allTags, card.DatasetInfo.Features)
	reviewKind, reviewConfig := classifyReview(card.DatasetInfo.Features, taskCategories)
	sizeBytes := normalizeSizeBytes(card, size, sizeOK)
	sizeCategory := normalizeSizeCategory(card, allTags, size, sizeOK, card.DatasetInfo.Splits)

	revision := strings.TrimSpace(detail.SHA)
	d := desiredDataset{
		Namespace:        namespace,
		Name:             name,
		Description:      pgtype.Text{String: normalizeDescription(detail.Description), Valid: normalizeDescription(detail.Description) != ""},
		TaskCategories:   taskCategories,
		Languages:        languages,
		Modalities:       modalities,
		License:          normalizeLicense(card, allTags),
		SizeCategory:     sizeCategory,
		SizeBytes:        sizeBytes,
		Downloads:        max(detail.Downloads, 0),
		Likes:            max(detail.Likes, 0),
		Source:           "galsenai",
		ReviewKind:       reviewKind,
		ReviewConfig:     reviewConfig,
		AutoReviewKind:   reviewKind,
		AutoReviewConfig: reviewConfig,
		ReadmeMarkdown:   readme,
		Tags:             allTags,
		Revision:         pgtype.Text{String: revision, Valid: revision != ""},
		LastModified:     normalizeTimestamp(detail.LastModified),
		Configs:          buildConfigs(detail, splits, size, splitsOK, sizeOK),
		Files:            buildFiles(detail.Siblings),
	}
	return d, nil
}

func normalizeDescription(raw string) string {
	return strings.TrimSpace(raw)
}

func normalizeTags(raw []string) []string {
	tags := make([]string, 0, len(raw))
	for _, tag := range raw {
		if trimmed := strings.TrimSpace(tag); trimmed != "" {
			tags = append(tags, trimmed)
		}
	}
	slices.Sort(tags)
	tags = slices.Compact(tags)
	if tags == nil {
		return []string{}
	}
	return tags
}

func tagValues(tags []string, prefix string) []string {
	values := make([]string, 0)
	for _, tag := range tags {
		if !strings.HasPrefix(tag, prefix) {
			continue
		}
		raw := strings.TrimPrefix(tag, prefix)
		for _, part := range strings.Split(raw, ",") {
			value := strings.ToLower(strings.TrimSpace(part))
			if value != "" {
				values = append(values, value)
			}
		}
	}
	return values
}

func normalizedValues(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.ToLower(strings.TrimSpace(value))
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	slices.Sort(out)
	out = slices.Compact(out)
	if out == nil {
		return []string{}
	}
	return out
}

func normalizeTaskCategories(card hf.CardData, tags []string) []string {
	raw := append([]string{}, card.TaskCategories...)
	raw = append(raw, tagValues(tags, "task_categories:")...)
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, value := range raw {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" {
			continue
		}
		if _, ok := allowedTaskCategories[value]; !ok {
			value = "other"
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	slices.Sort(out)
	if out == nil {
		return []string{}
	}
	return out
}

func normalizeLanguages(card hf.CardData, tags []string, features []hf.Feature) []string {
	raw := append([]string{}, card.Languages...)
	raw = append(raw, tagValues(tags, "language:")...)
	if len(raw) == 0 {
		for _, feature := range features {
			name := strings.ToLower(strings.TrimSpace(feature.Name))
			if code, ok := featureLanguageNames[name]; ok {
				raw = append(raw, code)
			}
		}
	}
	languages := normalizedValues(raw)
	if len(languages) > 20 {
		languages = languages[:20]
	}
	return languages
}

func normalizeModalities(tags []string, features []hf.Feature) []string {
	raw := append([]string{}, tagValues(tags, "modality:")...)
	if len(raw) == 0 {
		for _, feature := range features {
			switch strings.ToLower(feature.TypeName()) {
			case "audio":
				raw = append(raw, "audio")
			case "image":
				raw = append(raw, "image")
			case "video":
				raw = append(raw, "video")
			case "string":
				raw = append(raw, "text")
			case "int", "int64", "float", "float64", "bool", "class_label":
				raw = append(raw, "tabular")
			}
		}
	}
	seen := make(map[string]struct{}, len(raw))
	for _, value := range raw {
		value = strings.ToLower(strings.TrimSpace(value))
		if _, ok := allowedModalities[value]; ok {
			seen[value] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for _, modality := range modalityOrder {
		if _, ok := seen[modality]; ok {
			out = append(out, modality)
		}
	}
	return out
}

func normalizeLicense(card hf.CardData, tags []string) string {
	candidates := append([]string{card.License}, tagValues(tags, "license:")...)
	for _, candidate := range candidates {
		value := strings.ToLower(strings.TrimSpace(candidate))
		if value == "" {
			continue
		}
		if len(value) > 64 {
			value = strings.TrimSpace(value[:64])
		}
		if value != "" {
			return value
		}
	}
	return "unknown"
}

func normalizeSizeBytes(card hf.CardData, size hf.SizeResponse, sizeOK bool) pgtype.Int8 {
	if sizeOK {
		if size.Size.Dataset.NumBytesParquetFiles > 0 {
			return pgtype.Int8{Int64: size.Size.Dataset.NumBytesParquetFiles, Valid: true}
		}
		if size.Size.Dataset.NumBytesOriginalFiles > 0 {
			return pgtype.Int8{Int64: size.Size.Dataset.NumBytesOriginalFiles, Valid: true}
		}
	}
	if card.DatasetInfo.DownloadSize > 0 {
		return pgtype.Int8{Int64: card.DatasetInfo.DownloadSize, Valid: true}
	}
	return pgtype.Int8{}
}

func normalizeSizeCategory(card hf.CardData, tags []string, size hf.SizeResponse, sizeOK bool, cardSplits []hf.SplitInfo) string {
	candidates := append([]string{}, card.SizeCategories...)
	candidates = append(candidates, tagValues(tags, "size_categories:")...)
	for _, candidate := range candidates {
		if mapped := mapSizeBucket(strings.ToLower(strings.ReplaceAll(strings.TrimSpace(candidate), " ", ""))); mapped != "" {
			return mapped
		}
	}

	rows := int64(0)
	if sizeOK && size.Size.Dataset.NumRows > 0 {
		rows = size.Size.Dataset.NumRows
	} else {
		for _, split := range cardSplits {
			if split.NumExamples > 0 {
				rows += split.NumExamples
			}
		}
	}
	switch {
	case rows >= 1_000_000:
		return "gt_1m"
	case rows >= 100_000:
		return "100k_1m"
	case rows >= 10_000:
		return "10k_100k"
	case rows >= 1_000:
		return "1k_10k"
	default:
		return "lt_1k"
	}
}

func mapSizeBucket(raw string) string {
	switch {
	case raw == "n<1k":
		return "lt_1k"
	case raw == "1k<n<10k":
		return "1k_10k"
	case raw == "10k<n<100k":
		return "10k_100k"
	case raw == "100k<n<1m":
		return "100k_1m"
	case strings.HasPrefix(raw, "1m<n"), strings.HasPrefix(raw, "10m<n"),
		strings.HasPrefix(raw, "100m<n"), strings.HasPrefix(raw, "n>1m"),
		strings.HasPrefix(raw, "n>1b"):
		return "gt_1m"
	default:
		return ""
	}
}

func normalizeTimestamp(t time.Time) pgtype.Timestamptz {
	if t.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func featuresJSON(features []hf.Feature) []byte {
	if features == nil {
		features = []hf.Feature{}
	}
	encoded, err := json.Marshal(features)
	if err != nil {
		return []byte("[]")
	}
	return encoded
}

func buildConfigs(detail hf.Dataset, splits hf.SplitsResponse, size hf.SizeResponse, splitsOK, sizeOK bool) []desiredConfig {
	card := detail.CardData
	configs := make(map[string]*desiredConfig)
	ensure := func(name string) *desiredConfig {
		name = trimConstraint(name, 100)
		if name == "" {
			name = "default"
		}
		cfg, ok := configs[name]
		if !ok {
			cfg = &desiredConfig{Name: name, Features: featuresJSON(card.DatasetInfo.Features)}
			configs[name] = cfg
		}
		return cfg
	}
	addSplit := func(configName, splitName string, examples int64, numBytes pgtype.Int8) {
		splitName = trimConstraint(splitName, 100)
		if splitName == "" {
			return
		}
		cfg := ensure(configName)
		for i := range cfg.Splits {
			if cfg.Splits[i].Name == splitName {
				if examples > 0 {
					cfg.Splits[i].NumExamples = examples
				}
				if numBytes.Valid {
					cfg.Splits[i].NumBytes = numBytes
				}
				return
			}
		}
		cfg.Splits = append(cfg.Splits, desiredSplit{Name: splitName, NumExamples: max(examples, 0), NumBytes: numBytes})
	}

	for _, cfg := range card.Configs {
		ensure(cfg.ConfigName)
	}
	if splitsOK {
		for _, split := range splits.Splits {
			ensure(split.Config)
		}
	}
	if sizeOK {
		for _, split := range size.Size.Splits {
			ensure(split.Config)
			numBytes := pgtype.Int8{}
			if split.NumBytesParquetFiles > 0 {
				numBytes = pgtype.Int8{Int64: split.NumBytesParquetFiles, Valid: true}
			}
			addSplit(split.Config, split.Split, split.NumRows, numBytes)
		}
	}
	if splitsOK {
		for _, split := range splits.Splits {
			addSplit(split.Config, split.Split, 0, pgtype.Int8{})
		}
	}

	hasDefault := false
	for name := range configs {
		if name == "default" {
			hasDefault = true
			break
		}
	}
	if len(configs) == 0 || hasDefault {
		defaultConfig := ensure("default")
		for _, split := range card.DatasetInfo.Splits {
			examples := max(split.NumExamples, 0)
			numBytes := pgtype.Int8{}
			if split.NumBytes > 0 {
				numBytes = pgtype.Int8{Int64: int64(math.Round(split.NumBytes)), Valid: true}
			}
			splitName := trimConstraint(split.Name, 100)
			if splitName == "" {
				continue
			}
			existingSplit := -1
			for i := range defaultConfig.Splits {
				if defaultConfig.Splits[i].Name == splitName {
					existingSplit = i
					break
				}
			}
			if existingSplit >= 0 {
				if defaultConfig.Splits[existingSplit].NumExamples == 0 && examples > 0 {
					defaultConfig.Splits[existingSplit].NumExamples = examples
				}
				if !defaultConfig.Splits[existingSplit].NumBytes.Valid && numBytes.Valid {
					defaultConfig.Splits[existingSplit].NumBytes = numBytes
				}
				continue
			}
			defaultConfig.Splits = append(defaultConfig.Splits, desiredSplit{
				Name:        splitName,
				NumExamples: examples,
				NumBytes:    numBytes,
			})
		}
	}

	out := make([]desiredConfig, 0, len(configs))
	for _, cfg := range configs {
		slices.SortFunc(cfg.Splits, func(a, b desiredSplit) int { return strings.Compare(a.Name, b.Name) })
		if cfg.Splits == nil {
			cfg.Splits = []desiredSplit{}
		}
		out = append(out, *cfg)
	}
	slices.SortFunc(out, func(a, b desiredConfig) int { return strings.Compare(a.Name, b.Name) })
	return out
}

func buildFiles(siblings []hf.Sibling) []desiredFile {
	byPath := make(map[string]desiredFile, len(siblings))
	for _, sibling := range siblings {
		path := strings.TrimSpace(sibling.RFilename)
		if path == "" || len(path) > 500 {
			continue
		}
		if strings.EqualFold(path, ".gitattributes") || strings.EqualFold(path, "README.md") {
			continue
		}
		size := sibling.Size
		if size <= 0 && sibling.LFS != nil {
			size = sibling.LFS.Size
		}
		if size < 0 {
			size = 0
		}
		if existing, ok := byPath[path]; ok {
			if size == 0 {
				size = existing.SizeBytes
			}
			byPath[path] = desiredFile{
				Path:      path,
				SizeBytes: size,
				Lfs:       existing.Lfs || sibling.LFS != nil,
			}
			continue
		}
		byPath[path] = desiredFile{
			Path:      path,
			SizeBytes: size,
			Lfs:       sibling.LFS != nil,
		}
	}
	out := make([]desiredFile, 0, len(byPath))
	for _, file := range byPath {
		out = append(out, file)
	}
	slices.SortFunc(out, func(a, b desiredFile) int { return strings.Compare(a.Path, b.Path) })
	return out
}

func trimConstraint(raw string, limit int) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) > limit {
		trimmed = strings.TrimSpace(trimmed[:limit])
	}
	return trimmed
}
