package catalog

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestParseListQueryDefaults(t *testing.T) {
	q, problems := ParseListQuery(url.Values{})
	if len(problems) != 0 {
		t.Fatalf("problems = %v", problems)
	}
	if q.Sort != "updated" || q.Page != 1 || q.PerPage != DefaultPerPage || q.Featured != nil {
		t.Fatalf("defaults = %+v", q)
	}
}

func TestParseListQueryCombinesAndNormalizes(t *testing.T) {
	values := url.Values{
		"q":        {"  Wolof TTS "},
		"language": {"WO", "fr,wo"},
		"task":     {"text-to-speech"},
		"modality": {"audio"},
		"license":  {"CC-BY-4.0"},
		"size":     {"10k_100k"},
		"source":   {"galsenai"},
		"featured": {"true"},
		"sort":     {"downloads"},
		"page":     {"3"},
		"per_page": {"100"},
	}
	q, problems := ParseListQuery(values)
	if len(problems) != 0 {
		t.Fatalf("problems = %v", problems)
	}
	if q.Q != "Wolof TTS" {
		t.Errorf("Q = %q", q.Q)
	}
	if !reflect.DeepEqual(q.Languages, []string{"wo", "fr"}) {
		t.Errorf("Languages = %v (want deduplicated, lower-cased)", q.Languages)
	}
	if !reflect.DeepEqual(q.Licenses, []string{"cc-by-4.0"}) {
		t.Errorf("Licenses = %v", q.Licenses)
	}
	if q.Featured == nil || !*q.Featured || q.Sort != "downloads" || q.Page != 3 || q.PerPage != 100 {
		t.Errorf("parsed = %+v", q)
	}
}

func TestParseListQueryRejectsInvalidValues(t *testing.T) {
	cases := map[string]url.Values{
		"q":        {"q": {strings.Repeat("a", 201)}},
		"language": {"language": {"wolof"}},
		"task":     {"task": {"dancing"}},
		"modality": {"modality": {"smell"}},
		"license":  {"license": {strings.Repeat("x", 65)}},
		"size":     {"size": {"huge"}},
		"source":   {"source": {"elsewhere"}},
		"featured": {"featured": {"maybe"}},
		"sort":     {"sort": {"random"}},
		"page":     {"page": {"0"}},
		"per_page": {"per_page": {"101"}},
	}
	for field, values := range cases {
		t.Run(field, func(t *testing.T) {
			_, problems := ParseListQuery(values)
			if _, ok := problems[field]; !ok {
				t.Fatalf("problems = %v, want an entry for %s", problems, field)
			}
		})
	}

	tooMany := url.Values{}
	for _, code := range strings.Split("aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au", ",") {
		tooMany.Add("language", code)
	}
	if _, problems := ParseListQuery(tooMany); problems["language"] == "" {
		t.Fatalf("21 languages accepted")
	}
}

func TestPrefixTSQueryIsSafe(t *testing.T) {
	cases := map[string]string{
		"Wolof TTS":                 "wolof:* & tts:*",
		"wolof_tts":                 "wolof:* & tts:*",
		"french-wolof!":             "french:* & wolof:*",
		"') | !x:* <-> (":           "x:*",
		"   ":                       "",
		"Sénégal":                   "sénégal:*",
		"a b c d e f g h i j k l m": "a:* & b:* & c:* & d:* & e:* & f:* & g:* & h:*",
	}
	for input, want := range cases {
		if got := prefixTSQuery(input); got != want {
			t.Errorf("prefixTSQuery(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestLikePatternEscapesWildcards(t *testing.T) {
	if got := likePattern(`50%_off\`); got != `%50\%\_off\\%` {
		t.Fatalf("likePattern = %q", got)
	}
}

func TestParseFeatures(t *testing.T) {
	raw := []byte(`[
		{"name": "audio", "dtype": {"audio": {"sampling_rate": 16000}}},
		{"name": "clip", "dtype": "audio"},
		{"name": "text", "dtype": "string"},
		{"name": "duration", "dtype": "float32"},
		{"name": "speaker", "dtype": "int64"},
		{"name": "label", "dtype": {"class_label": {"names": {"1": "male", "0": "female"}}}},
		{"name": "tokens", "dtype": {"sequence": "string"}},
		{"name": "pair", "dtype": {"translation": {"languages": ["fr", "wo"]}}},
		{"name": "meta", "dtype": [{"name": "source", "dtype": "string"}]},
		{"name": "weird", "dtype": {"decimal": {"precision": 4}}},
		{"name": "", "dtype": "string"}
	]`)
	features := parseFeatures(raw)
	if len(features) != 10 {
		t.Fatalf("len = %d, want 10 (empty names dropped)", len(features))
	}
	byName := map[string]FeatureSchema{}
	for _, f := range features {
		byName[f.Name] = f
		if f.Fields == nil {
			t.Errorf("%s: fields must be an empty object, not null", f.Name)
		}
	}
	checks := map[string]string{
		"audio": "audio", "clip": "audio", "text": "string", "duration": "float", "speaker": "int",
		"label": "class_label", "tokens": "list", "pair": "json", "meta": "json", "weird": "other",
	}
	for name, want := range checks {
		if got := byName[name].Type; got != want {
			t.Errorf("%s type = %q, want %q", name, got, want)
		}
	}
	if got := byName["audio"].RawType; got != "Audio(sampling_rate=16000)" {
		t.Errorf("audio raw_type = %q", got)
	}
	if got := byName["label"].ClassNames; !reflect.DeepEqual(got, []string{"female", "male"}) {
		t.Errorf("class names = %v", got)
	}
	if byName["tokens"].Fields["item"].Type != "string" {
		t.Errorf("sequence item = %+v", byName["tokens"].Fields)
	}
	if byName["meta"].Fields["source"].Type != "string" {
		t.Errorf("struct fields = %+v", byName["meta"].Fields)
	}
	if got := parseFeatures([]byte("not json")); len(got) != 0 {
		t.Errorf("malformed features = %v", got)
	}
}

func TestRenderReadmeSanitizesAndResolvesLinks(t *testing.T) {
	markdown := strings.Join([]string{
		"---",
		"license: cc-by-4.0",
		"language: [wo]",
		"---",
		"# Wolof TTS",
		"",
		"<script>alert('x')</script>",
		`<img src="x" onerror="alert(1)">`,
		`<a href="javascript:alert(1)">bad link</a>`,
		`<iframe src="https://evil.example"></iframe>`,
		"",
		"![chart](./assets/chart.png) [data](data/train.csv) [anchor](#usage) [hub](https://huggingface.co/galsenai)",
		"",
		"| col | val |",
		"| --- | --- |",
		"| a   | b   |",
		"",
		"```python",
		"print('hi')",
		"```",
	}, "\n")
	html := RenderReadme(markdown, "galsenai", "wolof_tts")

	for _, forbidden := range []string{"<script", "onerror", "javascript:", "<iframe", "license: cc-by-4.0"} {
		if strings.Contains(html, forbidden) {
			t.Errorf("rendered README contains %q:\n%s", forbidden, html)
		}
	}
	for _, want := range []string{
		`<h1 id="wolof-tts">Wolof TTS</h1>`,
		`src="https://huggingface.co/datasets/galsenai/wolof_tts/resolve/main/assets/chart.png"`,
		`href="https://huggingface.co/datasets/galsenai/wolof_tts/blob/main/data/train.csv"`,
		`href="#usage"`,
		`rel="nofollow noreferrer noopener"`,
		`<table>`,
		`<code class="language-python">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered README missing %q:\n%s", want, html)
		}
	}
	if got := RenderReadme("---\nlicense: mit\n---\n", "a", "b"); got != "" {
		t.Errorf("front-matter-only README = %q, want empty", got)
	}
}

func TestExtractCitation(t *testing.T) {
	markdown := "---\nx: 1\n---\n## Usage\n```python\nfrom datasets import load_dataset\n```\n## Citation\n```bibtex\n@misc{galsenai2024,\n  title={Wolof TTS}\n}\n```\n"
	got := ExtractCitation(markdown)
	if !strings.HasPrefix(got, "@misc{galsenai2024,") || !strings.HasSuffix(got, "}") {
		t.Fatalf("citation = %q", got)
	}
	if got := ExtractCitation("```\nno entry here\n```"); got != "" {
		t.Fatalf("citation without BibTeX = %q", got)
	}
}

func TestValidFilePath(t *testing.T) {
	for _, ok := range []string{"README.md", "data/train-00000-of-00001.parquet", "audio/clip 01.wav"} {
		if !validFilePath(ok) {
			t.Errorf("validFilePath(%q) = false", ok)
		}
	}
	for _, bad := range []string{"", "/etc/passwd", "../secret", "data/../x", "data//x", `data\x`, "a\x00b", strings.Repeat("a", 501)} {
		if validFilePath(bad) {
			t.Errorf("validFilePath(%q) = true", bad)
		}
	}
}

func TestURLBuilders(t *testing.T) {
	if got := HubFileURL("galsenai", "wolof_tts", "data/train 1#.parquet"); got != "https://huggingface.co/datasets/galsenai/wolof_tts/resolve/main/data/train%201%23.parquet?download=true" {
		t.Errorf("HubFileURL = %q", got)
	}
	if got := DownloadPath("galsenai", "wolof_tts", "data/a&b.parquet"); got != "/api/v1/datasets/galsenai/wolof_tts/download?file=data%2Fa%26b.parquet" {
		t.Errorf("DownloadPath = %q", got)
	}
}

func TestSortSplits(t *testing.T) {
	splits := []Split{{Name: "test"}, {Name: "zeta"}, {Name: "train"}, {Name: "validation"}, {Name: "alpha"}}
	sortSplits(splits)
	var names []string
	for _, s := range splits {
		names = append(names, s.Name)
	}
	if !reflect.DeepEqual(names, []string{"train", "validation", "test", "alpha", "zeta"}) {
		t.Fatalf("order = %v", names)
	}
}
