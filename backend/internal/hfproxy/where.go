package hfproxy

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of the filter grammar.
const (
	maxWhereLength   = 500
	maxOrderByLength = 100
	maxConditions    = 10
	maxInValues      = 50
	maxLiteralRunes  = 200
)

var numberPattern = regexp.MustCompile(`^-?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?$`)

// filterableTypes are the feature types a where/orderby clause may reference.
var filterableTypes = map[string]bool{
	"string": true, "int": true, "float": true, "bool": true, "timestamp": true, "class_label": true,
}

// filterColumns returns the columns that may appear in where/orderby clauses.
func filterColumns(features []FeatureSchema) map[string]string {
	columns := map[string]string{}
	for _, feature := range features {
		if filterableTypes[feature.Type] {
			columns[feature.Name] = feature.Type
		}
	}
	return columns
}

// WhereError is a user-facing grammar error.
type WhereError struct {
	Field   string // "where" or "orderby"
	Message string
}

func (e *WhereError) Error() string { return e.Field + ": " + e.Message }

type tokenKind int

const (
	tokIdent tokenKind = iota
	tokQuotedIdent
	tokString
	tokNumber
	tokOp
	tokLParen
	tokRParen
	tokComma
)

type token struct {
	kind  tokenKind
	value string
}

func tokenize(field, input string) ([]token, error) {
	fail := func(format string, args ...any) ([]token, error) {
		return nil, &WhereError{Field: field, Message: fmt.Sprintf(format, args...)}
	}
	if strings.Contains(input, "--") || strings.Contains(input, "/*") || strings.Contains(input, ";") {
		return fail("comments and semicolons are not allowed")
	}
	var tokens []token
	for i := 0; i < len(input); {
		r, size := utf8.DecodeRuneInString(input[i:])
		switch {
		case unicode.IsSpace(r):
			i += size
		case r == '(':
			tokens = append(tokens, token{kind: tokLParen})
			i++
		case r == ')':
			tokens = append(tokens, token{kind: tokRParen})
			i++
		case r == ',':
			tokens = append(tokens, token{kind: tokComma})
			i++
		case r == '\'' || r == '"':
			quote := byte(r)
			var b strings.Builder
			j := i + 1
			closed := false
			for j < len(input) {
				if input[j] == quote {
					if j+1 < len(input) && input[j+1] == quote { // doubled quote escapes itself
						b.WriteByte(quote)
						j += 2
						continue
					}
					closed = true
					j++
					break
				}
				b.WriteByte(input[j])
				j++
			}
			if !closed {
				return fail("unterminated quoted value")
			}
			kind := tokString
			if quote == '"' {
				kind = tokQuotedIdent
			}
			tokens = append(tokens, token{kind: kind, value: b.String()})
			i = j
		case strings.ContainsRune("=!<>", r):
			j := i + 1
			if j < len(input) && (input[j] == '=' || (r == '<' && input[j] == '>')) {
				j++
			}
			op := input[i:j]
			if op == "!" {
				return fail("unexpected '!'")
			}
			if op == "<>" {
				op = "!="
			}
			tokens = append(tokens, token{kind: tokOp, value: op})
			i = j
		case r == '-' || r == '.' || unicode.IsDigit(r):
			j := i + 1
			for j < len(input) && (strings.IndexByte("0123456789.eE+-", input[j]) >= 0) {
				j++
			}
			if !numberPattern.MatchString(input[i:j]) {
				return fail("invalid number %q", input[i:j])
			}
			tokens = append(tokens, token{kind: tokNumber, value: input[i:j]})
			i = j
		case r == '_' || unicode.IsLetter(r):
			j := i + size
			for j < len(input) {
				next, nextSize := utf8.DecodeRuneInString(input[j:])
				if next != '_' && !unicode.IsLetter(next) && !unicode.IsDigit(next) {
					break
				}
				j += nextSize
			}
			tokens = append(tokens, token{kind: tokIdent, value: input[i:j]})
			i = j
		default:
			return fail("unexpected character %q", r)
		}
	}
	return tokens, nil
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func quoteString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

// ParseWhere validates a where clause against the split's columns and returns
// a canonical rendering built only from validated parts.
func ParseWhere(input string, columns map[string]string) (string, error) {
	fail := func(format string, args ...any) (string, error) {
		return "", &WhereError{Field: "where", Message: fmt.Sprintf(format, args...)}
	}
	input = strings.TrimSpace(input)
	if input == "" {
		return "", nil
	}
	if len(input) > maxWhereLength {
		return fail("must be at most %d characters", maxWhereLength)
	}
	tokens, err := tokenize("where", input)
	if err != nil {
		return "", err
	}

	var conditions []string
	pos := 0
	next := func() (token, bool) {
		if pos >= len(tokens) {
			return token{}, false
		}
		tok := tokens[pos]
		pos++
		return tok, true
	}
	for {
		if len(conditions) == maxConditions {
			return fail("at most %d conditions are allowed", maxConditions)
		}
		columnTok, ok := next()
		if !ok {
			return fail("expected a column name")
		}
		if columnTok.kind != tokIdent && columnTok.kind != tokQuotedIdent {
			return fail("expected a column name")
		}
		columnType, known := columns[columnTok.value]
		if !known {
			return fail("unknown or non-filterable column %q", columnTok.value)
		}

		opTok, ok := next()
		if !ok {
			return fail("expected an operator after %q", columnTok.value)
		}
		var op string
		switch {
		case opTok.kind == tokOp:
			op = opTok.value
		case opTok.kind == tokIdent && strings.EqualFold(opTok.value, "LIKE"):
			op = "LIKE"
		case opTok.kind == tokIdent && strings.EqualFold(opTok.value, "ILIKE"):
			op = "ILIKE"
		case opTok.kind == tokIdent && strings.EqualFold(opTok.value, "IN"):
			op = "IN"
		default:
			return fail("unsupported operator %q", opTok.value)
		}
		if (op == "LIKE" || op == "ILIKE") && columnType != "string" {
			return fail("%s only applies to text columns", op)
		}

		var rendered string
		if op == "IN" {
			if columnType != "string" && columnType != "int" && columnType != "class_label" {
				return fail("IN only applies to text and integer columns")
			}
			if open, hasOpen := next(); !hasOpen || open.kind != tokLParen {
				return fail("IN must be followed by a parenthesized list")
			}
			var values []string
			for {
				valueTok, hasValue := next()
				if !hasValue {
					return fail("unterminated IN list")
				}
				literal, err := renderLiteral(valueTok, columnType)
				if err != nil {
					return "", err
				}
				values = append(values, literal)
				if len(values) > maxInValues {
					return fail("IN lists allow at most %d values", maxInValues)
				}
				sep, hasSep := next()
				if !hasSep {
					return fail("unterminated IN list")
				}
				if sep.kind == tokRParen {
					break
				}
				if sep.kind != tokComma {
					return fail("expected ',' or ')' in IN list")
				}
			}
			rendered = quoteIdent(columnTok.value) + " IN (" + strings.Join(values, ", ") + ")"
		} else {
			valueTok, hasValue := next()
			if !hasValue {
				return fail("expected a value after %s", op)
			}
			literal, err := renderLiteral(valueTok, columnType)
			if err != nil {
				return "", err
			}
			rendered = quoteIdent(columnTok.value) + " " + op + " " + literal
		}
		conditions = append(conditions, rendered)

		joiner, ok := next()
		if !ok {
			break
		}
		if joiner.kind != tokIdent || !strings.EqualFold(joiner.value, "AND") {
			if joiner.kind == tokIdent && strings.EqualFold(joiner.value, "OR") {
				return fail("only AND is supported between conditions")
			}
			return fail("expected AND between conditions")
		}
	}
	return strings.Join(conditions, " AND "), nil
}

func renderLiteral(tok token, columnType string) (string, error) {
	fail := func(format string, args ...any) (string, error) {
		return "", &WhereError{Field: "where", Message: fmt.Sprintf(format, args...)}
	}
	switch tok.kind {
	case tokString:
		if utf8.RuneCountInString(tok.value) > maxLiteralRunes {
			return fail("values must be at most %d characters", maxLiteralRunes)
		}
		if columnType != "string" && columnType != "timestamp" {
			return fail("expected a number or boolean, not text")
		}
		return quoteString(tok.value), nil
	case tokNumber:
		if columnType != "int" && columnType != "float" && columnType != "class_label" {
			return fail("expected a quoted value, not a number")
		}
		return tok.value, nil
	case tokIdent:
		if columnType == "bool" && (strings.EqualFold(tok.value, "true") || strings.EqualFold(tok.value, "false")) {
			return strings.ToUpper(tok.value), nil
		}
		return fail("text values must be in single quotes")
	case tokQuotedIdent:
		return fail("text values must be in single quotes, not double quotes")
	default:
		return fail("expected a value")
	}
}

// ParseOrderBy validates "column [ASC|DESC]" and returns a canonical clause.
func ParseOrderBy(input string, columns map[string]string) (string, error) {
	fail := func(format string, args ...any) (string, error) {
		return "", &WhereError{Field: "orderby", Message: fmt.Sprintf(format, args...)}
	}
	input = strings.TrimSpace(input)
	if input == "" {
		return "", nil
	}
	if len(input) > maxOrderByLength {
		return fail("must be at most %d characters", maxOrderByLength)
	}
	tokens, err := tokenize("orderby", input)
	if err != nil {
		return "", err
	}
	if len(tokens) == 0 || len(tokens) > 2 || (tokens[0].kind != tokIdent && tokens[0].kind != tokQuotedIdent) {
		return fail("expected a column name optionally followed by ASC or DESC")
	}
	if _, ok := columns[tokens[0].value]; !ok {
		return fail("unknown or non-sortable column %q", tokens[0].value)
	}
	direction := "ASC"
	if len(tokens) == 2 {
		if tokens[1].kind != tokIdent {
			return fail("direction must be ASC or DESC")
		}
		direction = strings.ToUpper(tokens[1].value)
		if direction != "ASC" && direction != "DESC" {
			return fail("direction must be ASC or DESC")
		}
	}
	return quoteIdent(tokens[0].value) + " " + direction, nil
}
