package catalogsync

import (
	"encoding/json"
	"testing"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
)

func TestBuildDesiredAllFixtures(t *testing.T) {
	t.Parallel()
	set := loadFixtureSet(t)

	type expectation struct {
		reviewKind   string
		audioColumn  string
		promptColumn string
		responseCol  string
		labelColumn  string
		license      string
		sizeCategory string
		tasks        []string
		languages    []string
		modalities   []string
		sizeBytes    int64
		numConfigs   int
		numSplits    int
	}
	wants := map[string]expectation{
		"galsenai/WaxalNLP": {
			reviewKind: "audio_transcription", audioColumn: "audio", responseCol: "text",
			license: "unknown", sizeCategory: "1k_10k", tasks: []string{}, languages: []string{},
			modalities: []string{"text", "audio"}, sizeBytes: 6146314403, numConfigs: 1, numSplits: 3,
		},
		"galsenai/anta_women_tts": {
			reviewKind: "audio_transcription", audioColumn: "audio", responseCol: "text",
			license: "cc-by-4.0", sizeCategory: "10k_100k", tasks: []string{"text-to-speech"}, languages: []string{"wo"},
			modalities: []string{"text", "audio"}, sizeBytes: 4622425790, numConfigs: 1, numSplits: 1,
		},
		"galsenai/centralized_wolof_french_translation_data": {
			reviewKind: "translation", promptColumn: "wo", responseCol: "fr",
			license: "unknown", sizeCategory: "10k_100k", tasks: []string{}, languages: []string{"fr", "wo"},
			modalities: []string{"text"}, sizeBytes: 7812790, numConfigs: 1, numSplits: 1,
		},
		"galsenai/english-wolof-smol-translation": {
			reviewKind: "translation", promptColumn: "en", responseCol: "wo",
			license: "unknown", sizeCategory: "1k_10k", tasks: []string{}, languages: []string{"en", "wo"},
			modalities: []string{"text"}, sizeBytes: 494603, numConfigs: 1, numSplits: 1,
		},
		"galsenai/french-wolof-translation": {
			reviewKind: "translation", promptColumn: "french", responseCol: "wolof",
			license: "unknown", sizeCategory: "10k_100k", tasks: []string{}, languages: []string{"fr", "wo"},
			modalities: []string{"text"}, sizeBytes: 2681408, numConfigs: 1, numSplits: 1,
		},
		"galsenai/waxal_dataset": {
			reviewKind: "audio_transcription", audioColumn: "audio", responseCol: "transcript", labelColumn: "label",
			license: "creativeml-openrail-m", sizeCategory: "10k_100k", tasks: []string{}, languages: []string{"fuc", "srr", "wo"},
			modalities: []string{"text", "audio"}, sizeBytes: 546144081, numConfigs: 1, numSplits: 1,
		},
		"galsenai/wolof-audio-data": {
			reviewKind: "audio_transcription", audioColumn: "audio", responseCol: "sentence",
			license: "apache-2.0", sizeCategory: "10k_100k", tasks: []string{"automatic-speech-recognition"}, languages: []string{"wo"},
			modalities: []string{"text", "audio"}, sizeBytes: 6474496191, numConfigs: 1, numSplits: 2,
		},
		"galsenai/wolof_corpus": {
			reviewKind: "none", license: "unknown", sizeCategory: "10k_100k", tasks: []string{}, languages: []string{"wo"},
			modalities: []string{"text"}, sizeBytes: 4792167, numConfigs: 1, numSplits: 1,
		},
		"galsenai/wolof_tts": {
			reviewKind: "audio_transcription", audioColumn: "audio", responseCol: "text",
			license: "cc-by-4.0", sizeCategory: "10k_100k", tasks: []string{"text-to-speech"}, languages: []string{"wo"},
			modalities: []string{"text", "audio"}, sizeBytes: 4571561616, numConfigs: 1, numSplits: 2,
		},
	}

	for _, repo := range set.order {
		detail := set.details[repo]
		desired, err := buildDesired(repo, detail, set.readmes[repo], set.splits[repo], set.sizes[repo], true, true)
		if err != nil {
			t.Fatalf("buildDesired(%s) error = %v", repo, err)
		}
		want, ok := wants[repo]
		if !ok {
			t.Fatalf("missing expectation for %s", repo)
		}
		if desired.ReadmeMarkdown != set.readmes[repo] {
			t.Errorf("%s readme mismatch", repo)
		}
		if desired.License != want.license {
			t.Errorf("%s license = %q, want %q", repo, desired.License, want.license)
		}
		if desired.SizeCategory != want.sizeCategory {
			t.Errorf("%s size_category = %q, want %q", repo, desired.SizeCategory, want.sizeCategory)
		}
		if !desired.SizeBytes.Valid || desired.SizeBytes.Int64 != want.sizeBytes {
			t.Errorf("%s size_bytes = %+v, want %d", repo, desired.SizeBytes, want.sizeBytes)
		}
		assertStrings(t, repo+" tasks", desired.TaskCategories, want.tasks)
		assertStrings(t, repo+" languages", desired.Languages, want.languages)
		assertStrings(t, repo+" modalities", desired.Modalities, want.modalities)
		if desired.AutoReviewKind != want.reviewKind {
			t.Errorf("%s review kind = %q, want %q", repo, desired.AutoReviewKind, want.reviewKind)
		}
		var cfg reviewConfigJSON
		if err := json.Unmarshal(desired.AutoReviewConfig, &cfg); err != nil {
			t.Fatalf("%s review config JSON invalid: %v", repo, err)
		}
		if cfg.Kind != want.reviewKind || ptrValue(cfg.AudioColumn) != want.audioColumn ||
			ptrValue(cfg.PromptColumn) != want.promptColumn || ptrValue(cfg.ResponseColumn) != want.responseCol ||
			ptrValue(cfg.LabelColumn) != want.labelColumn {
			t.Errorf("%s review config = %s, want %+v", repo, desired.AutoReviewConfig, want)
		}
		if len(desired.Configs) != want.numConfigs {
			t.Errorf("%s configs = %d, want %d", repo, len(desired.Configs), want.numConfigs)
		}
		if len(desired.Configs) > 0 && len(desired.Configs[0].Splits) != want.numSplits {
			t.Errorf("%s splits = %d, want %d", repo, len(desired.Configs[0].Splits), want.numSplits)
		}
		if len(desired.Configs) > 0 {
			var features []map[string]any
			if err := json.Unmarshal(desired.Configs[0].Features, &features); err != nil {
				t.Errorf("%s features JSON invalid: %v", repo, err)
			}
			if len(features) == 0 {
				t.Errorf("%s stored zero features", repo)
			}
			for _, split := range desired.Configs[0].Splits {
				if split.NumExamples < 0 {
					t.Errorf("%s split %q negative examples", repo, split.Name)
				}
			}
		}
		if len(desired.Files) == 0 {
			t.Errorf("%s stored zero files", repo)
		}
		for _, file := range desired.Files {
			if file.Path == ".gitattributes" || file.Path == "README.md" {
				t.Errorf("%s kept metadata file %q", repo, file.Path)
			}
		}
		if !desired.Revision.Valid || desired.Revision.String != detail.SHA {
			t.Errorf("%s revision = %+v, want %q", repo, desired.Revision, detail.SHA)
		}
		if !desired.LastModified.Valid || !desired.LastModified.Time.Equal(detail.LastModified) {
			t.Errorf("%s last_modified = %+v, want %v", repo, desired.LastModified, detail.LastModified)
		}
	}
}

func TestNormalizeFallbacksAndConstraints(t *testing.T) {
	t.Parallel()
	card := hf.CardData{
		TaskCategories: hf.StringList{"Automatic-Speech-Recognition", "audio-classification", "text-to-speech"},
		SizeCategories: hf.StringList{"n<1K"},
		DatasetInfo: hf.DatasetInfo{
			Features: []hf.Feature{
				{Name: "audio", DType: json.RawMessage(`{"audio":{"sampling_rate":16000}}`)},
				{Name: "text", DType: json.RawMessage(`"string"`)},
			},
		},
	}
	tags := []string{"language:WO", "language:wo", "modality:audio", "modality:text", "license:Apache-2.0"}
	detail := hf.Dataset{
		ID:        "galsenai/example",
		Tags:      tags,
		CardData:  card,
		Downloads: -5,
		Likes:     -2,
		Siblings: []hf.Sibling{
			{RFilename: ".gitattributes", Size: 10},
			{RFilename: "README.md", Size: 10},
			{RFilename: "data/train.parquet", Size: 100, LFS: &hf.LFSInfo{Size: 100}},
			{RFilename: ""},
			{RFilename: "data/train.parquet", Size: 100},
		},
	}
	desired, err := buildDesired("galsenai/example", detail, "readme", hf.SplitsResponse{}, hf.SizeResponse{}, false, false)
	if err != nil {
		t.Fatalf("buildDesired() error = %v", err)
	}
	assertStrings(t, "tasks", desired.TaskCategories, []string{"automatic-speech-recognition", "other", "text-to-speech"})
	assertStrings(t, "languages", desired.Languages, []string{"wo"})
	assertStrings(t, "modalities", desired.Modalities, []string{"text", "audio"})
	if desired.License != "apache-2.0" {
		t.Errorf("license = %q", desired.License)
	}
	if desired.SizeCategory != "lt_1k" {
		t.Errorf("size category = %q, want lt_1k", desired.SizeCategory)
	}
	if desired.Downloads != 0 || desired.Likes != 0 {
		t.Errorf("downloads/likes = %d/%d, want 0/0", desired.Downloads, desired.Likes)
	}
	if desired.SizeBytes.Valid {
		t.Errorf("size bytes = %+v, want null when server/card omit size", desired.SizeBytes)
	}
	if len(desired.Files) != 1 || desired.Files[0].Path != "data/train.parquet" || !desired.Files[0].Lfs {
		t.Errorf("files = %+v", desired.Files)
	}
	if len(desired.Configs) != 1 || desired.Configs[0].Name != "default" || len(desired.Configs[0].Splits) != 0 {
		t.Errorf("configs = %+v", desired.Configs)
	}
	if desired.AutoReviewKind != "audio_transcription" {
		t.Errorf("review kind = %q, want audio_transcription", desired.AutoReviewKind)
	}
}

func TestBuildDesiredSizeFallbackAndCardSplits(t *testing.T) {
	t.Parallel()
	detail := hf.Dataset{
		ID: "galsenai/fallback",
		CardData: hf.CardData{DatasetInfo: hf.DatasetInfo{
			DownloadSize: 12345,
			Features:     []hf.Feature{{Name: "text", DType: json.RawMessage(`"string"`)}},
			Splits: []hf.SplitInfo{
				{Name: "test", NumExamples: 20, NumBytes: 110.6},
				{Name: "train", NumExamples: 1000, NumBytes: 5000},
			},
		}},
	}
	desired, err := buildDesired("galsenai/fallback", detail, "", hf.SplitsResponse{}, hf.SizeResponse{}, false, false)
	if err != nil {
		t.Fatalf("buildDesired() error = %v", err)
	}
	if !desired.SizeBytes.Valid || desired.SizeBytes.Int64 != 12345 {
		t.Errorf("size bytes = %+v, want 12345", desired.SizeBytes)
	}
	if desired.SizeCategory != "1k_10k" {
		t.Errorf("size category = %q, want 1k_10k from card split rows", desired.SizeCategory)
	}
	if len(desired.Configs) != 1 || len(desired.Configs[0].Splits) != 2 {
		t.Fatalf("configs = %+v", desired.Configs)
	}
	if desired.Configs[0].Splits[0].Name != "test" || !desired.Configs[0].Splits[0].NumBytes.Valid || desired.Configs[0].Splits[0].NumBytes.Int64 != 111 {
		t.Errorf("test split = %+v", desired.Configs[0].Splits[0])
	}
	if desired.Configs[0].Splits[0].NumExamples != 20 {
		t.Errorf("test examples = %d, want 20", desired.Configs[0].Splits[0].NumExamples)
	}
	if desired.Configs[0].Splits[1].Name != "train" || desired.Configs[0].Splits[1].NumExamples != 1000 {
		t.Errorf("train split = %+v", desired.Configs[0].Splits[1])
	}
}

func TestSplitRepoValidation(t *testing.T) {
	t.Parallel()
	valid := []string{"galsenai/wolof_tts", "org/dataset.name-1"}
	for _, repo := range valid {
		if _, _, err := splitRepo(repo); err != nil {
			t.Errorf("splitRepo(%q) error = %v", repo, err)
		}
	}
	invalid := []string{"", "single", "a/b/c", "galsenai/", "/name", "org/bad name", "org/" + string(make([]byte, 100))}
	for _, repo := range invalid {
		if _, _, err := splitRepo(repo); err == nil {
			t.Errorf("splitRepo(%q) error = nil, want error", repo)
		}
	}
}

func assertStrings(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s = %v, want %v", label, got, want)
		return
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s = %v, want %v", label, got, want)
			return
		}
	}
}

func ptrValue(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}
