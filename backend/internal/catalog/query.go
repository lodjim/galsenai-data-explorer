package catalog

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Query limits from the OpenAPI contract.
const (
	DefaultPerPage   = 24
	MaxPerPage       = 100
	maxQueryRunes    = 200
	maxArrayValues   = 20
	maxLicenseLength = 64
	maxSearchTokens  = 8
	maxTokenRunes    = 64
	// maxPage keeps OFFSET bounded (and inside int32) for absurd page numbers.
	maxPage = 10_000
)

var languageCodePattern = regexp.MustCompile(`^[a-z]{2,3}$`)

// ListQuery is a validated catalog search request.
type ListQuery struct {
	Q          string
	Languages  []string
	Tasks      []string
	Modalities []string
	Licenses   []string
	Size       string
	Source     string
	Featured   *bool
	Sort       string
	Page       int
	PerPage    int
}

// ParseListQuery validates GET /api/v1/datasets query parameters. It returns
// field errors keyed by parameter name; the query is only usable when the map
// is empty.
func ParseListQuery(values url.Values) (ListQuery, map[string]string) {
	problems := map[string]string{}
	query := ListQuery{Sort: "updated", Page: 1, PerPage: DefaultPerPage}

	query.Q = strings.TrimSpace(values.Get("q"))
	if utf8.RuneCountInString(query.Q) > maxQueryRunes {
		problems["q"] = fmt.Sprintf("must be at most %d characters", maxQueryRunes)
	}

	query.Languages = parseArray(values, "language", maxArrayValues, problems, func(v string) (string, bool) {
		v = strings.ToLower(v)
		return v, languageCodePattern.MatchString(v)
	}, "must be ISO 639-1 or 639-3 codes such as wo")
	query.Tasks = parseArray(values, "task", maxArrayValues, problems, enumValue(taskCategories), "contains an unknown task category")
	query.Modalities = parseArray(values, "modality", len(modalities), problems, enumValue(modalities), "contains an unknown modality")
	query.Licenses = parseArray(values, "license", maxArrayValues, problems, func(v string) (string, bool) {
		v = strings.ToLower(v)
		return v, len(v) <= maxLicenseLength && !strings.ContainsFunc(v, unicode.IsControl)
	}, fmt.Sprintf("values must be at most %d characters", maxLicenseLength))

	query.Size = parseEnum(values, "size", sizeCategories, "", problems)
	query.Source = parseEnum(values, "source", sources, "", problems)
	query.Sort = parseEnum(values, "sort", sorts, "updated", problems)

	if raw := strings.TrimSpace(values.Get("featured")); raw != "" {
		featured, err := strconv.ParseBool(raw)
		if err != nil {
			problems["featured"] = "must be true or false"
		} else {
			query.Featured = &featured
		}
	}

	query.Page = parseInt(values, "page", 1, 1, maxPage, problems)
	query.PerPage = parseInt(values, "per_page", DefaultPerPage, 1, MaxPerPage, problems)
	return query, problems
}

func enumValue(allowed []string) func(string) (string, bool) {
	return func(v string) (string, bool) {
		return v, contains(allowed, v)
	}
}

func parseArray(values url.Values, key string, maxItems int, problems map[string]string, normalize func(string) (string, bool), message string) []string {
	raw := values[key]
	if len(raw) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		// Accept comma-separated values as well as repeated parameters.
		for _, part := range strings.Split(item, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			value, ok := normalize(part)
			if !ok {
				problems[key] = message
				return nil
			}
			if !seen[value] {
				seen[value] = true
				out = append(out, value)
			}
		}
	}
	if len(out) > maxItems {
		problems[key] = fmt.Sprintf("accepts at most %d values", maxItems)
		return nil
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func parseEnum(values url.Values, key string, allowed []string, fallback string, problems map[string]string) string {
	raw := strings.TrimSpace(values.Get(key))
	if raw == "" {
		return fallback
	}
	if !contains(allowed, raw) {
		problems[key] = "must be one of " + strings.Join(allowed, ", ")
		return fallback
	}
	return raw
}

func parseInt(values url.Values, key string, fallback, minValue, maxValue int, problems map[string]string) int {
	raw := strings.TrimSpace(values.Get(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < minValue || n > maxValue {
		problems[key] = fmt.Sprintf("must be an integer between %d and %d", minValue, maxValue)
		return fallback
	}
	return n
}

// prefixTSQuery turns free text into a safe to_tsquery expression that
// prefix-matches every word, for example "Wolof TTS" -> "wolof:* & tts:*".
// Only letters and digits survive, so the result cannot inject tsquery syntax.
// It returns "" when the text has no searchable words.
func prefixTSQuery(text string) string {
	tokens := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	parts := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if len(parts) == maxSearchTokens {
			break
		}
		if utf8.RuneCountInString(token) > maxTokenRunes {
			token = string([]rune(token)[:maxTokenRunes])
		}
		parts = append(parts, token+":*")
	}
	return strings.Join(parts, " & ")
}

// likePattern escapes LIKE wildcards (with \ as the escape character) and
// wraps the text for a substring match.
func likePattern(text string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + replacer.Replace(text) + "%"
}
