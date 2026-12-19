package hfproxy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
)

const maxFeatureDepth = 8

// Media kinds exposed in RowMedia.Kind.
const (
	mediaAudio = "audio"
	mediaImage = "image"
	mediaVideo = "video"
)

// normalizeFeatures maps datasets-server feature types to FeatureSchema.
func normalizeFeatures(features []hf.RowFeature) []FeatureSchema {
	sorted := append([]hf.RowFeature(nil), features...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].FeatureIdx < sorted[j].FeatureIdx })
	out := make([]FeatureSchema, 0, len(sorted))
	for _, feature := range sorted {
		raw := feature.Type.Raw
		if len(raw) == 0 {
			raw, _ = json.Marshal(feature.Type)
		}
		out = append(out, serverFeature(feature.Name, raw, 0))
	}
	return out
}

func serverFeature(name string, raw json.RawMessage, depth int) FeatureSchema {
	schema := FeatureSchema{Name: name, Type: "other", Nullable: true, Fields: map[string]FeatureSchema{}}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || depth > maxFeatureDepth {
		return schema
	}
	// Legacy list encoding: [inner_feature].
	if trimmed[0] == '[' {
		var items []json.RawMessage
		if json.Unmarshal(trimmed, &items) == nil && len(items) == 1 {
			item := serverFeature("item", items[0], depth+1)
			schema.Type, schema.RawType = "list", "Sequence("+item.RawType+")"
			schema.Fields["item"] = item
		}
		return schema
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(trimmed, &object) != nil {
		return schema
	}
	var kind string
	if rawKind, ok := object["_type"]; ok {
		_ = json.Unmarshal(rawKind, &kind)
	} else {
		// A plain object is a struct of named sub-features.
		schema.Type, schema.RawType = "json", "struct"
		for field, inner := range object {
			schema.Fields[field] = serverFeature(field, inner, depth+1)
		}
		return schema
	}

	switch kind {
	case "Value":
		var dtype string
		_ = json.Unmarshal(object["dtype"], &dtype)
		schema.Type, schema.RawType = scalarType(dtype), dtype
	case "Audio":
		schema.Type, schema.RawType = mediaAudio, "Audio"
		var rate int
		if json.Unmarshal(object["sampling_rate"], &rate) == nil && rate > 0 {
			schema.RawType = fmt.Sprintf("Audio(sampling_rate=%d)", rate)
		}
	case "Image":
		schema.Type, schema.RawType = mediaImage, "Image"
	case "Video":
		schema.RawType = "Video"
	case "ClassLabel":
		schema.Type, schema.RawType = "class_label", "ClassLabel"
		var names []string
		if json.Unmarshal(object["names"], &names) == nil {
			schema.ClassNames = names
		}
	case "Sequence", "List", "LargeList", "Array2D", "Array3D", "Array4D", "Array5D":
		item := serverFeature("item", object["feature"], depth+1)
		if _, ok := object["feature"]; !ok {
			item = FeatureSchema{Name: "item", Type: "other", Nullable: true, Fields: map[string]FeatureSchema{}}
		}
		schema.Type, schema.RawType = "list", kind
		if item.RawType != "" {
			schema.RawType = kind + "(" + item.RawType + ")"
		}
		schema.Fields["item"] = item
	case "Translation", "TranslationVariableLanguages":
		schema.Type, schema.RawType = "json", kind
	default:
		schema.RawType = kind
	}
	return schema
}

func scalarType(dtype string) string {
	value := strings.ToLower(strings.TrimSpace(dtype))
	switch {
	case value == "string" || value == "large_string":
		return "string"
	case value == "bool":
		return "bool"
	case strings.HasPrefix(value, "int") || strings.HasPrefix(value, "uint"):
		return "int"
	case strings.HasPrefix(value, "float") || value == "double":
		return "float"
	case strings.HasPrefix(value, "timestamp") || strings.HasPrefix(value, "date") || strings.HasPrefix(value, "time"):
		return "timestamp"
	default:
		return "other"
	}
}

// mediaKind reports which media kind a column holds, or "".
func mediaKind(schema FeatureSchema) string {
	switch {
	case schema.Type == mediaAudio:
		return mediaAudio
	case schema.Type == mediaImage:
		return mediaImage
	case schema.RawType == "Video":
		return mediaVideo
	default:
		return ""
	}
}

// mediaSource is the upstream asset behind a media cell.
type mediaSource struct {
	URL         string
	ContentType string
	Width       *int
	Height      *int
}

// parseMediaCell reads the datasets-server media cell encodings:
// audio is [{"src", "type"}], images and video are {"src", "width", "height"}.
func parseMediaCell(raw json.RawMessage) (mediaSource, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return mediaSource{}, false
	}
	type asset struct {
		Src    string `json:"src"`
		Type   string `json:"type"`
		Width  *int   `json:"width"`
		Height *int   `json:"height"`
	}
	var one asset
	switch trimmed[0] {
	case '[':
		var many []asset
		if json.Unmarshal(trimmed, &many) != nil || len(many) == 0 {
			return mediaSource{}, false
		}
		one = many[0]
	case '{':
		if json.Unmarshal(trimmed, &one) != nil {
			return mediaSource{}, false
		}
	case '"':
		if json.Unmarshal(trimmed, &one.Src) != nil {
			return mediaSource{}, false
		}
	default:
		return mediaSource{}, false
	}
	if one.Src == "" {
		return mediaSource{}, false
	}
	return mediaSource{URL: one.Src, ContentType: one.Type, Width: one.Width, Height: one.Height}, true
}

// rowContext identifies the split rows belong to, for media URLs.
type rowContext struct {
	namespace, name, config, split string
}

func (rc rowContext) mediaPath(rowIdx int64, column string) string {
	query := url.Values{}
	query.Set("config", rc.config)
	query.Set("split", rc.split)
	query.Set("row_idx", strconv.FormatInt(rowIdx, 10))
	query.Set("column", column)
	return "/api/v1/datasets/" + url.PathEscape(rc.namespace) + "/" + url.PathEscape(rc.name) + "/media?" + query.Encode()
}

// normalizeRows converts upstream rows. remember is called with every media
// source found, so the media endpoint can stream it without refetching rows.
func normalizeRows(rc rowContext, features []FeatureSchema, rows []hf.Row, remember func(rowIdx int64, column string, src mediaSource)) []RowData {
	kinds := map[string]string{}
	for _, feature := range features {
		if kind := mediaKind(feature); kind != "" {
			kinds[feature.Name] = kind
		}
	}
	out := make([]RowData, 0, len(rows))
	for _, row := range rows {
		normalized := RowData{
			RowIdx:         row.RowIdx,
			TruncatedCells: nonNilStrings(row.TruncatedCells),
			Data:           make(map[string]json.RawMessage, len(row.Row)),
			Media:          map[string]RowMedia{},
		}
		// Hash input: media cells are reduced to their asset path, because the
		// signed query string changes on every upstream response.
		hashInput := make(map[string]json.RawMessage, len(row.Row))
		for column, cell := range row.Row {
			kind, isMedia := kinds[column]
			if !isMedia {
				normalized.Data[column] = nullIfEmpty(cell)
				hashInput[column] = nullIfEmpty(cell)
				continue
			}
			normalized.Data[column] = json.RawMessage("null")
			src, ok := parseMediaCell(cell)
			if !ok {
				hashInput[column] = json.RawMessage("null")
				continue
			}
			media := RowMedia{Kind: kind, URL: rc.mediaPath(row.RowIdx, column), Width: src.Width, Height: src.Height}
			if src.ContentType != "" {
				contentType := src.ContentType
				media.ContentType = &contentType
			}
			normalized.Media[column] = media
			assetPath, _ := json.Marshal(stripQuery(src.URL))
			hashInput[column] = assetPath
			if remember != nil {
				remember(row.RowIdx, column, src)
			}
		}
		normalized.RowHash = rowHash(hashInput)
		out = append(out, normalized)
	}
	return out
}

func nullIfEmpty(cell json.RawMessage) json.RawMessage {
	if len(bytes.TrimSpace(cell)) == 0 {
		return json.RawMessage("null")
	}
	return cell
}

func stripQuery(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	parsed.RawQuery, parsed.Fragment = "", ""
	return parsed.String()
}

// rowHash is the SHA-256 of the row's canonical JSON (sorted keys, numbers
// kept verbatim), so equal content always hashes equally.
func rowHash(row map[string]json.RawMessage) string {
	canonical := make(map[string]any, len(row))
	for column, cell := range row {
		decoder := json.NewDecoder(bytes.NewReader(cell))
		decoder.UseNumber()
		var value any
		if decoder.Decode(&value) != nil {
			value = string(cell)
		}
		canonical[column] = value
	}
	encoded, _ := json.Marshal(canonical) // map keys are sorted by encoding/json
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func normalizeSize(dataset string, upstream hf.SizeResponse) SizeResponse {
	out := SizeResponse{Dataset: dataset, Configs: []SizeConfig{}}
	total := upstream.Size.Dataset.NumBytesParquetFiles
	if total <= 0 {
		total = upstream.Size.Dataset.NumBytesOriginalFiles
	}
	if total > 0 {
		out.TotalBytes = &total
	}
	index := map[string]int{}
	for _, cfg := range upstream.Size.Configs {
		index[cfg.Config] = len(out.Configs)
		out.Configs = append(out.Configs, SizeConfig{Config: cfg.Config, Splits: []SizeSplit{}})
	}
	for _, split := range upstream.Size.Splits {
		position, ok := index[split.Config]
		if !ok {
			index[split.Config] = len(out.Configs)
			position = len(out.Configs)
			out.Configs = append(out.Configs, SizeConfig{Config: split.Config, Splits: []SizeSplit{}})
		}
		rows, size := split.NumRows, split.NumBytesParquetFiles
		entry := SizeSplit{Split: split.Split, NumRows: &rows}
		if size > 0 {
			entry.NumBytes = &size
		}
		out.Configs[position].Splits = append(out.Configs[position].Splits, entry)
	}
	return out
}

// normalizeStatistics maps the datasets-server statistics payload.
func normalizeStatistics(dataset, config, split string, upstream hf.StatisticsResponse) StatisticsResponse {
	out := StatisticsResponse{Dataset: dataset, Config: config, Split: split, Columns: map[string]ColumnStatistics{}}
	for _, column := range upstream.Statistics {
		var raw struct {
			NanCount  *int64   `json:"nan_count"`
			NUnique   *int64   `json:"n_unique"`
			Min       any      `json:"min"`
			Max       any      `json:"max"`
			Mean      *float64 `json:"mean"`
			Median    *float64 `json:"median"`
			Std       *float64 `json:"std"`
			Histogram *struct {
				Hist     []int64   `json:"hist"`
				BinEdges []float64 `json:"bin_edges"`
			} `json:"histogram"`
			Frequencies map[string]int64 `json:"frequencies"`
		}
		_ = json.Unmarshal(column.ColumnStatistics, &raw)

		stats := ColumnStatistics{
			Type:          statisticsType(column.ColumnType),
			DistinctCount: raw.NUnique,
			Min:           scalarOrNil(raw.Min),
			Max:           scalarOrNil(raw.Max),
			Mean:          finite(raw.Mean),
			Std:           finite(raw.Std),
			Median:        finite(raw.Median),
			Histogram:     []HistogramBucket{},
		}
		if raw.NanCount != nil {
			stats.NullCount = *raw.NanCount
		}
		stats.Count = max(upstream.NumExamples-stats.NullCount, 0)
		if raw.Histogram != nil && len(raw.Histogram.BinEdges) == len(raw.Histogram.Hist)+1 {
			for i, count := range raw.Histogram.Hist {
				stats.Histogram = append(stats.Histogram, HistogramBucket{
					Bucket: formatEdge(raw.Histogram.BinEdges[i]) + "–" + formatEdge(raw.Histogram.BinEdges[i+1]),
					Count:  count,
				})
			}
		}
		if len(raw.Frequencies) > 0 {
			for label, count := range raw.Frequencies {
				stats.Histogram = append(stats.Histogram, HistogramBucket{Bucket: label, Count: count})
			}
			sort.Slice(stats.Histogram, func(i, j int) bool {
				a, b := stats.Histogram[i], stats.Histogram[j]
				return a.Count > b.Count || (a.Count == b.Count && a.Bucket < b.Bucket)
			})
		}
		out.Columns[column.ColumnName] = stats
	}
	return out
}

func statisticsType(columnType string) string {
	switch columnType {
	case "int":
		return "int"
	case "float":
		return "float"
	case "bool":
		return "bool"
	case "class_label":
		return "class_label"
	case "string_label", "string_text":
		return "string"
	case "list":
		return "list"
	case "audio":
		return mediaAudio
	case "image":
		return mediaImage
	case "datetime":
		return "timestamp"
	default:
		return "other"
	}
}

func scalarOrNil(value any) any {
	switch typed := value.(type) {
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return nil
		}
		return typed
	case string:
		return typed
	default:
		return nil
	}
}

func finite(value *float64) *float64 {
	if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) {
		return nil
	}
	return value
}

func formatEdge(value float64) string {
	return strconv.FormatFloat(value, 'g', 6, 64)
}
