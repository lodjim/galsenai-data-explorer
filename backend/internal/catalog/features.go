package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// storedFeature is the shape catalogsync writes to dataset_configs.features:
// the Hugging Face card's {name, dtype} entries, with dtype kept verbatim.
type storedFeature struct {
	Name  string          `json:"name"`
	DType json.RawMessage `json:"dtype"`
}

// parseFeatures maps stored Hugging Face features to FeatureSchema values.
// Unknown or malformed dtypes degrade to type "other" rather than failing the
// whole dataset.
func parseFeatures(raw []byte) []FeatureSchema {
	var stored []storedFeature
	if len(bytes.TrimSpace(raw)) == 0 || json.Unmarshal(raw, &stored) != nil {
		return []FeatureSchema{}
	}
	out := make([]FeatureSchema, 0, len(stored))
	for _, feature := range stored {
		if strings.TrimSpace(feature.Name) == "" {
			continue
		}
		out = append(out, featureSchema(feature.Name, feature.DType, 0))
	}
	return out
}

const maxFeatureDepth = 8

func featureSchema(name string, dtype json.RawMessage, depth int) FeatureSchema {
	schema := FeatureSchema{
		Name:     name,
		Type:     "other",
		Nullable: true,
		Fields:   map[string]FeatureSchema{},
	}
	trimmed := bytes.TrimSpace(dtype)
	if len(trimmed) == 0 || depth > maxFeatureDepth {
		return schema
	}

	switch trimmed[0] {
	case '"':
		var value string
		if json.Unmarshal(trimmed, &value) == nil {
			schema.RawType = value
			schema.Type = scalarType(value)
		}
	case '{':
		var object map[string]json.RawMessage
		if json.Unmarshal(trimmed, &object) != nil || len(object) != 1 {
			schema.RawType = compactJSON(trimmed)
			return schema
		}
		for kind, inner := range object {
			describeObject(&schema, kind, inner, depth)
		}
	case '[':
		// A list of {name, dtype} entries is a struct.
		var fields []storedFeature
		if json.Unmarshal(trimmed, &fields) == nil {
			schema.Type = "json"
			schema.RawType = "struct"
			for _, field := range fields {
				schema.Fields[field.Name] = featureSchema(field.Name, field.DType, depth+1)
			}
		}
	}
	return schema
}

func describeObject(schema *FeatureSchema, kind string, inner json.RawMessage, depth int) {
	switch kind {
	case "audio":
		schema.Type = "audio"
		schema.RawType = "Audio"
		var params struct {
			SamplingRate *int `json:"sampling_rate"`
		}
		if json.Unmarshal(inner, &params) == nil && params.SamplingRate != nil {
			schema.RawType = fmt.Sprintf("Audio(sampling_rate=%d)", *params.SamplingRate)
		}
	case "image":
		schema.Type = "image"
		schema.RawType = "Image"
	case "class_label":
		schema.Type = "class_label"
		schema.RawType = "ClassLabel"
		schema.ClassNames = classNames(inner)
	case "list", "sequence", "large_list":
		schema.Type = "list"
		schema.RawType = "Sequence"
		item := featureSchema("item", inner, depth+1)
		schema.Fields["item"] = item
		if item.RawType != "" {
			schema.RawType = "Sequence(" + item.RawType + ")"
		}
	case "struct", "translation", "translation_variable_languages":
		schema.Type = "json"
		schema.RawType = kind
		var fields []storedFeature
		if json.Unmarshal(inner, &fields) == nil {
			for _, field := range fields {
				schema.Fields[field.Name] = featureSchema(field.Name, field.DType, depth+1)
			}
		}
	default:
		schema.RawType = compactJSON(map[string]json.RawMessage{kind: inner})
	}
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
	case value == "audio":
		return "audio"
	case value == "image":
		return "image"
	default:
		return "other"
	}
}

// classNames reads {"names": {"0": "neg", "1": "pos"}} or {"names": ["neg", "pos"]}.
func classNames(inner json.RawMessage) []string {
	var params struct {
		Names json.RawMessage `json:"names"`
	}
	if json.Unmarshal(inner, &params) != nil || len(params.Names) == 0 {
		return nil
	}
	var list []string
	if json.Unmarshal(params.Names, &list) == nil {
		return list
	}
	var byIndex map[string]string
	if json.Unmarshal(params.Names, &byIndex) != nil {
		return nil
	}
	type entry struct {
		index int
		name  string
	}
	entries := make([]entry, 0, len(byIndex))
	for key, name := range byIndex {
		index, err := strconv.Atoi(key)
		if err != nil {
			continue
		}
		entries = append(entries, entry{index: index, name: name})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].index < entries[j].index })
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.name
	}
	return out
}

func compactJSON(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(encoded)
}
