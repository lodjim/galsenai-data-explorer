// Package logging builds the structured JSON logger used by all backend binaries.
package logging

import (
	"io"
	"log/slog"
	"strings"
)

const redacted = "[REDACTED]"

// New returns a JSON slog logger at the given level. Any attrs are attached to every record.
func New(w io.Writer, level slog.Level, attrs ...any) *slog.Logger {
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: redactSensitive,
	})
	return slog.New(handler).With(attrs...)
}

// redactSensitive replaces values of credential-like attributes so secrets never reach logs.
func redactSensitive(_ []string, attr slog.Attr) slog.Attr {
	key := strings.ToLower(attr.Key)
	if isSensitiveKey(key) {
		return slog.String(attr.Key, redacted)
	}
	return attr
}

func isSensitiveKey(key string) bool {
	normalized := strings.NewReplacer("-", "_", ".", "_").Replace(key)
	for _, marker := range []string{
		"authorization",
		"cookie",
		"password",
		"passwd",
		"secret",
		"token",
		"api_key",
		"apikey",
		"database_url",
		"credential",
	} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}
