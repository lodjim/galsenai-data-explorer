package hfproxy

import (
	"strings"
	"testing"
)

var testColumns = map[string]string{
	"text":     "string",
	"lang":     "string",
	"duration": "float",
	"speaker":  "int",
	"label":    "class_label",
	"verified": "bool",
	"my col":   "string",
}

func TestParseWhereCanonicalizes(t *testing.T) {
	cases := map[string]string{
		`text ILIKE '%wolof%'`:                    `"text" ILIKE '%wolof%'`,
		`"lang" = 'wo' and duration >= 1.5`:       `"lang" = 'wo' AND "duration" >= 1.5`,
		`speaker <> -3`:                           `"speaker" != -3`,
		`lang IN ('wo', 'fr','ff')`:               `"lang" IN ('wo', 'fr', 'ff')`,
		`label in (0, 2)`:                         `"label" IN (0, 2)`,
		`verified = true`:                         `"verified" = TRUE`,
		`text = 'it''s'`:                          `"text" = 'it''s'`,
		`"my col" LIKE 'a%'`:                      `"my col" LIKE 'a%'`,
		`  `:                                      ``,
		`text = 'naka nga def' AND speaker < 100`: `"text" = 'naka nga def' AND "speaker" < 100`,
	}
	for input, want := range cases {
		got, err := ParseWhere(input, testColumns)
		if err != nil {
			t.Errorf("ParseWhere(%q) error: %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("ParseWhere(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestParseWhereRejectsInjectionAndInvalidInput(t *testing.T) {
	cases := map[string]string{
		`text = 'a'; DROP TABLE rows`:     "semicolons",
		`text = 'a' -- comment`:           "comments",
		`text = 'a' /* x */`:              "comments",
		`text = 'a' OR 1 = 1`:             "only AND",
		`text IN (SELECT text FROM rows)`: "single quotes",
		`(text = 'a')`:                    "column name",
		`secret = 'x'`:                    "unknown",
		`audio = 'x'`:                     "unknown",
		`text = "wolof"`:                  "not double quotes",
		`text = wolof`:                    "single quotes",
		`speaker = '3'`:                   "not text",
		`duration LIKE '1%'`:              "text columns",
		`text = 'unterminated`:            "unterminated",
		`text`:                            "operator",
		`text =`:                          "value",
		`text = 'a' text = 'b'`:           "AND",
		`text ! 'a'`:                      "'!'",
		`text = 'a' AND`:                  "column name",
		`lang IN ('wo'`:                   "unterminated",
		`text = 'a' UNION SELECT 1`:       "AND",
		`speaker = 1e`:                    "invalid number",
		strings.Repeat("text = 'a' AND ", 11) + `text = 'a'`: "at most 10",
		`text = '` + strings.Repeat("x", 201) + `'`:          "at most 200",
	}
	for input, wantMessage := range cases {
		_, err := ParseWhere(input, testColumns)
		if err == nil {
			t.Errorf("ParseWhere(%q) succeeded, want error containing %q", input, wantMessage)
			continue
		}
		if !strings.Contains(err.Error(), wantMessage) {
			t.Errorf("ParseWhere(%q) error = %q, want it to contain %q", input, err, wantMessage)
		}
	}
	if _, err := ParseWhere(strings.Repeat("a", maxWhereLength+1), testColumns); err == nil {
		t.Error("overlong where accepted")
	}
}

func TestParseOrderBy(t *testing.T) {
	for input, want := range map[string]string{
		"duration":     `"duration" ASC`,
		"speaker desc": `"speaker" DESC`,
		`"my col" ASC`: `"my col" ASC`,
		"":             "",
	} {
		got, err := ParseOrderBy(input, testColumns)
		if err != nil || got != want {
			t.Errorf("ParseOrderBy(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	for _, input := range []string{"secret", "speaker sideways", "speaker, text", "speaker; DROP", "1"} {
		if _, err := ParseOrderBy(input, testColumns); err == nil {
			t.Errorf("ParseOrderBy(%q) succeeded, want error", input)
		}
	}
}
