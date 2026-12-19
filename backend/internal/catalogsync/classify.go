package catalogsync

import (
	"encoding/json"
	"strings"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
)

type reviewConfigJSON struct {
	Kind           string  `json:"kind"`
	AudioColumn    *string `json:"audio_column"`
	PromptColumn   *string `json:"prompt_column"`
	ResponseColumn *string `json:"response_column"`
	LabelColumn    *string `json:"label_column"`
}

func classifyReview(features []hf.Feature, taskCategories []string) (string, []byte) {
	audioColumn := ""
	labelColumn := ""
	stringColumns := make([]string, 0, len(features))
	languageColumns := make([]string, 0)
	for _, feature := range features {
		name := strings.TrimSpace(feature.Name)
		if name == "" {
			continue
		}
		lower := strings.ToLower(name)
		switch strings.ToLower(feature.TypeName()) {
		case "audio":
			if audioColumn == "" {
				audioColumn = name
			}
		case "class_label":
			if labelColumn == "" {
				labelColumn = name
			}
			stringColumns = append(stringColumns, name)
		default:
			stringColumns = append(stringColumns, name)
			if _, ok := featureLanguageNames[lower]; ok {
				languageColumns = append(languageColumns, name)
			}
		}
	}

	tasks := make(map[string]struct{}, len(taskCategories))
	for _, task := range taskCategories {
		tasks[strings.ToLower(strings.TrimSpace(task))] = struct{}{}
	}
	_, hasTranslationTask := tasks["translation"]
	_, hasSpeechTask := tasks["automatic-speech-recognition"]
	_, hasTTSTask := tasks["text-to-speech"]

	kind := "none"
	var cfg reviewConfigJSON
	switch {
	case hasTranslationTask || (len(languageColumns) >= 2 && audioColumn == ""):
		kind = "translation"
		cols := languageColumns
		if len(cols) < 2 {
			cols = nonMetadataColumns(stringColumns)
		}
		if len(cols) > 0 {
			cfg.PromptColumn = stringPtr(cols[0])
		}
		if len(cols) > 1 {
			cfg.ResponseColumn = stringPtr(cols[1])
		}
		if audioColumn != "" {
			cfg.AudioColumn = stringPtr(audioColumn)
		}
		if labelColumn != "" {
			cfg.LabelColumn = stringPtr(labelColumn)
		}
	case audioColumn != "" && (hasSpeechTask || hasTTSTask || pickResponseColumn(features) != ""):
		kind = "audio_transcription"
		cfg.AudioColumn = stringPtr(audioColumn)
		if response := pickResponseColumn(features); response != "" {
			cfg.ResponseColumn = stringPtr(response)
		}
		if labelColumn != "" {
			cfg.LabelColumn = stringPtr(labelColumn)
		}
	case hasSpeechTask || hasTTSTask:
		kind = "audio_transcription"
		if labelColumn != "" {
			cfg.LabelColumn = stringPtr(labelColumn)
		}
	}
	cfg.Kind = kind
	encoded, err := json.Marshal(cfg)
	if err != nil {
		return kind, []byte(`{"kind":"none","audio_column":null,"prompt_column":null,"response_column":null,"label_column":null}`)
	}
	return kind, encoded
}

func nonMetadataColumns(columns []string) []string {
	out := make([]string, 0, len(columns))
	for _, column := range columns {
		lower := strings.ToLower(strings.TrimSpace(column))
		if _, meta := metadataColumns[lower]; meta {
			continue
		}
		if _, isLanguage := featureLanguageNames[lower]; isLanguage {
			continue
		}
		out = append(out, column)
	}
	return out
}

func pickResponseColumn(features []hf.Feature) string {
	byLower := make(map[string]string, len(features))
	stringColumns := make([]string, 0, len(features))
	for _, feature := range features {
		name := strings.TrimSpace(feature.Name)
		if name == "" {
			continue
		}
		lower := strings.ToLower(name)
		typeName := strings.ToLower(feature.TypeName())
		if typeName == "audio" || typeName == "class_label" {
			continue
		}
		if _, meta := metadataColumns[lower]; meta {
			continue
		}
		if _, isLanguage := featureLanguageNames[lower]; isLanguage {
			continue
		}
		byLower[lower] = name
		stringColumns = append(stringColumns, name)
	}
	for _, preferred := range responseColumnPreference {
		if name, ok := byLower[preferred]; ok {
			return name
		}
	}
	if len(stringColumns) > 0 {
		return stringColumns[0]
	}
	return ""
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
