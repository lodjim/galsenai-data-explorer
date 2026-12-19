package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNewRedactsSensitiveAttributes(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := New(&buf, slog.LevelInfo, "service", "api", "hf_token", "hf_supersecret")
	logger.Info("upstream call",
		"authorization", "Bearer abc.def",
		"password", "hunter2",
		"csrf_token", "csrf-value",
		"database_url", "postgres://user:pass@db/app",
		"dataset", "galsenai/wolof_tts",
	)

	raw := buf.String()
	for _, leaked := range []string{"hf_supersecret", "abc.def", "hunter2", "csrf-value", "user:pass"} {
		if strings.Contains(raw, leaked) {
			t.Errorf("log output leaked %q: %s", leaked, raw)
		}
	}
	if !strings.Contains(raw, "galsenai/wolof_tts") {
		t.Errorf("log output dropped safe attribute: %s", raw)
	}
	if !strings.Contains(raw, "[REDACTED]") {
		t.Errorf("log output missing redaction marker: %s", raw)
	}

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("log output is not valid JSON: %v\n%s", err, raw)
	}
	if entry["msg"] != "upstream call" {
		t.Errorf("msg = %v, want upstream call", entry["msg"])
	}
	if entry["service"] != "api" {
		t.Errorf("service = %v, want api", entry["service"])
	}
}
