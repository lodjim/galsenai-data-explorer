package catalog

import "strings"

// Allowed filter values; they mirror the enums in the OpenAPI contract and the
// CHECK constraints on the datasets table.
var (
	taskCategories = []string{
		"automatic-speech-recognition", "text-to-speech", "translation", "text-generation",
		"text-classification", "token-classification", "sentence-similarity", "summarization",
		"question-answering", "other",
	}
	modalities     = []string{"text", "audio", "image", "video", "tabular", "multimodal"}
	sizeCategories = []string{"lt_1k", "1k_10k", "10k_100k", "100k_1m", "gt_1m"}
	sources        = []string{"galsenai", "community"}
	sorts          = []string{"updated", "downloads", "likes", "name"}
)

var taskLabels = map[string]string{
	"automatic-speech-recognition": "Speech recognition",
	"text-to-speech":               "Text to speech",
	"translation":                  "Translation",
	"text-generation":              "Text generation",
	"text-classification":          "Text classification",
	"token-classification":         "Token classification",
	"sentence-similarity":          "Sentence similarity",
	"summarization":                "Summarization",
	"question-answering":           "Question answering",
	"other":                        "Other",
}

var modalityLabels = map[string]string{
	"text":       "Text",
	"audio":      "Audio",
	"image":      "Image",
	"video":      "Video",
	"tabular":    "Tabular",
	"multimodal": "Multimodal",
}

var sizeLabels = map[string]string{
	"lt_1k":    "Fewer than 1K rows",
	"1k_10k":   "1K–10K rows",
	"10k_100k": "10K–100K rows",
	"100k_1m":  "100K–1M rows",
	"gt_1m":    "More than 1M rows",
}

var sourceLabels = map[string]string{
	"galsenai":  "GalsenAI",
	"community": "Community",
}

var licenseLabels = map[string]string{
	"apache-2.0":      "Apache 2.0",
	"mit":             "MIT",
	"cc-by-4.0":       "CC BY 4.0",
	"cc-by-sa-4.0":    "CC BY-SA 4.0",
	"cc-by-nc-4.0":    "CC BY-NC 4.0",
	"cc-by-nc-sa-4.0": "CC BY-NC-SA 4.0",
	"cc0-1.0":         "CC0 1.0",
	"openrail":        "OpenRAIL",
	"other":           "Other",
	"unknown":         "Unknown",
}

// languageNames is the fallback when the languages table has no row for a
// code. It covers the languages GalsenAI datasets use today.
var languageNames = map[string]string{
	"wo":  "Wolof",
	"fr":  "French",
	"en":  "English",
	"ar":  "Arabic",
	"ff":  "Fula",
	"fuc": "Pulaar",
	"srr": "Serer",
	"dyo": "Jola-Fonyi",
	"snk": "Soninke",
	"mnk": "Mandinka",
	"bm":  "Bambara",
	"ha":  "Hausa",
	"yo":  "Yoruba",
	"ig":  "Igbo",
	"sw":  "Swahili",
	"pt":  "Portuguese",
	"es":  "Spanish",
}

func labelFor(labels map[string]string, value string) string {
	if label, ok := labels[value]; ok {
		return label
	}
	return value
}

func licenseLabel(license string) string {
	normalized := strings.ToLower(strings.TrimSpace(license))
	if label, ok := licenseLabels[normalized]; ok {
		return label
	}
	return strings.ToUpper(normalized)
}

func languageName(code, stored string) string {
	if strings.TrimSpace(stored) != "" {
		return stored
	}
	if name, ok := languageNames[code]; ok {
		return name
	}
	return strings.ToUpper(code)
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
