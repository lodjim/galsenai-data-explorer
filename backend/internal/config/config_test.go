package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func env(values map[string]string) lookupFunc {
	return func(key string) (string, bool) {
		v, ok := values[key]
		return v, ok
	}
}

func TestLoadDefaultsInDevelopment(t *testing.T) {
	t.Parallel()

	cfg, err := load(env(nil))
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	if cfg.Environment != EnvironmentDevelopment {
		t.Errorf("Environment = %q, want development", cfg.Environment)
	}
	if cfg.HTTP.Addr != ":8080" {
		t.Errorf("HTTP.Addr = %q, want :8080", cfg.HTTP.Addr)
	}
	if cfg.HTTP.ReadHeaderTimeout != 5*time.Second || cfg.HTTP.ReadTimeout != 15*time.Second ||
		cfg.HTTP.WriteTimeout != 30*time.Second || cfg.HTTP.IdleTimeout != 60*time.Second ||
		cfg.HTTP.ShutdownTimeout != 15*time.Second {
		t.Errorf("unexpected default timeouts: %+v", cfg.HTTP)
	}
	if cfg.DatabaseURL != "" {
		t.Errorf("DatabaseURL = %q, want empty in development", cfg.DatabaseURL)
	}
	wantOrigins := []string{"http://localhost:5173", "http://127.0.0.1:5173"}
	if strings.Join(cfg.AllowedOrigins, ",") != strings.Join(wantOrigins, ",") {
		t.Errorf("AllowedOrigins = %v, want %v", cfg.AllowedOrigins, wantOrigins)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, want info", cfg.LogLevel)
	}
}

func TestLoadProductionRequiresSecrets(t *testing.T) {
	t.Parallel()

	_, err := load(env(map[string]string{"APP_ENV": "production"}))
	if err == nil {
		t.Fatal("load() error = nil, want validation error")
	}
	msg := err.Error()
	for _, want := range []string{"DATABASE_URL is required", "ALLOWED_ORIGINS is required"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q does not contain %q", msg, want)
		}
	}
}

func TestLoadValidProduction(t *testing.T) {
	t.Parallel()

	cfg, err := load(env(map[string]string{ //nolint:gosec // synthetic test DSN, not a real credential
		"APP_ENV":               "production",
		"DATABASE_URL":          "postgres://app:secret@db.internal:5432/galsenai?sslmode=require",
		"ALLOWED_ORIGINS":       "https://explore.galsenai.org, https://www.galsenai.org ",
		"HTTP_ADDR":             "0.0.0.0:9090",
		"LOG_LEVEL":             "warn",
		"HTTP_SHUTDOWN_TIMEOUT": "25s",
	}))
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	if cfg.Environment != EnvironmentProduction {
		t.Errorf("Environment = %q, want production", cfg.Environment)
	}
	if cfg.HTTP.Addr != "0.0.0.0:9090" || cfg.HTTP.ShutdownTimeout != 25*time.Second {
		t.Errorf("unexpected HTTP config: %+v", cfg.HTTP)
	}
	if len(cfg.AllowedOrigins) != 2 || cfg.AllowedOrigins[0] != "https://explore.galsenai.org" || cfg.AllowedOrigins[1] != "https://www.galsenai.org" {
		t.Errorf("AllowedOrigins = %v", cfg.AllowedOrigins)
	}
	if cfg.LogLevel != slog.LevelWarn {
		t.Errorf("LogLevel = %v, want warn", cfg.LogLevel)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		env  map[string]string
		want []string
	}{
		{
			name: "unknown environment",
			env:  map[string]string{"APP_ENV": "prod"},
			want: []string{"APP_ENV must be one of"},
		},
		{
			name: "invalid http address",
			env:  map[string]string{"HTTP_ADDR": "8080"},
			want: []string{"HTTP_ADDR", "missing port"},
		},
		{
			name: "port out of range",
			env:  map[string]string{"HTTP_ADDR": ":70000"},
			want: []string{"port must be between 1 and 65535"},
		},
		{
			name: "bad duration",
			env:  map[string]string{"HTTP_READ_TIMEOUT": "soon"},
			want: []string{"HTTP_READ_TIMEOUT must be a duration"},
		},
		{
			name: "zero duration",
			env:  map[string]string{"HTTP_IDLE_TIMEOUT": "0s"},
			want: []string{"HTTP_IDLE_TIMEOUT must be greater than zero"},
		},
		{
			name: "non-postgres database url",
			env: map[string]string{ //nolint:gosec // synthetic test DSN, not a real credential
				"APP_ENV":         "production",
				"DATABASE_URL":    "mysql://user:pass@localhost:3306/app",
				"ALLOWED_ORIGINS": "https://explore.galsenai.org",
			},
			want: []string{"scheme must be postgres or postgresql"},
		},
		{
			name: "database url without database name",
			env:  map[string]string{"DATABASE_URL": "postgres://user:pass@localhost:5432/"}, //nolint:gosec // synthetic test DSN, not a real credential
			want: []string{"database name is required"},
		},
		{
			name: "http origin in production",
			env: map[string]string{ //nolint:gosec // synthetic test DSN, not a real credential
				"APP_ENV":         "production",
				"DATABASE_URL":    "postgres://app:pass@db:5432/galsenai",
				"ALLOWED_ORIGINS": "http://explore.galsenai.org",
			},
			want: []string{"https is required"},
		},
		{
			name: "wildcard origin",
			env:  map[string]string{"ALLOWED_ORIGINS": "*"},
			want: []string{"wildcard origin is not allowed"},
		},
		{
			name: "origin with path",
			env:  map[string]string{"ALLOWED_ORIGINS": "http://localhost:5173/app"},
			want: []string{"origin must not contain a path"},
		},
		{
			name: "invalid log level",
			env:  map[string]string{"LOG_LEVEL": "verbose"},
			want: []string{"LOG_LEVEL must be one of"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := load(env(tt.env))
			if err == nil {
				t.Fatal("load() error = nil, want validation error")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err.Error(), want)
				}
			}
		})
	}
}

func TestLoadWhitespaceValuesUseDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := load(env(map[string]string{
		"APP_ENV":         "   ",
		"HTTP_ADDR":       " ",
		"ALLOWED_ORIGINS": " , ",
		"LOG_LEVEL":       "",
	}))
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	if cfg.Environment != EnvironmentDevelopment || cfg.HTTP.Addr != ":8080" || len(cfg.AllowedOrigins) != 2 {
		t.Errorf("unexpected config for whitespace env: %+v", cfg)
	}
}

func TestLoadWorkerRequiresDatabaseAndReadsSyncConfig(t *testing.T) {
	t.Parallel()

	_, err := loadWorker(env(nil))
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL is required for the worker") {
		t.Fatalf("loadWorker() error = %v, want DATABASE_URL requirement", err)
	}

	cfg, err := loadWorker(env(map[string]string{ //nolint:gosec // synthetic test DSN, not a real credential
		"DATABASE_URL":       "postgres://app:pass@db:5432/galsenai",
		"SYNC_INTERVAL":      "30m",
		"SYNC_RUN_ON_START":  "false",
		"HF_TOKEN":           "hf_test_token",
		"HF_HUB_BASE_URL":    "http://hf-hub.internal:9000/",
		"HF_SERVER_BASE_URL": "https://datasets.internal",
		"HF_TIMEOUT":         "15s",
	}))
	if err != nil {
		t.Fatalf("loadWorker() error = %v", err)
	}
	if cfg.Sync.Interval != 30*time.Minute || cfg.Sync.RunOnStart {
		t.Errorf("Sync = %+v, want 30m and run-on-start false", cfg.Sync)
	}
	if cfg.HF.Token != "hf_test_token" || cfg.HF.HubBaseURL != "http://hf-hub.internal:9000" ||
		cfg.HF.ServerBaseURL != "https://datasets.internal" || cfg.HF.Timeout != 15*time.Second {
		t.Errorf("HF = %+v", cfg.HF)
	}
	if len(cfg.AllowedOrigins) != 0 {
		t.Errorf("worker AllowedOrigins = %v, want none", cfg.AllowedOrigins)
	}
}

func TestLoadRejectsInvalidSyncAndHFValues(t *testing.T) {
	t.Parallel()

	_, err := loadWorker(env(map[string]string{ //nolint:gosec // synthetic test DSN, not a real credential
		"DATABASE_URL":       "postgres://app:pass@db:5432/galsenai",
		"SYNC_INTERVAL":      "-1h",
		"SYNC_RUN_ON_START":  "maybe",
		"HF_HUB_BASE_URL":    "ftp://example.org",
		"HF_SERVER_BASE_URL": "not-a-url",
		"HF_TIMEOUT":         "0s",
	}))
	if err == nil {
		t.Fatal("loadWorker() error = nil, want validation errors")
	}
	for _, want := range []string{
		"SYNC_INTERVAL must be greater than zero",
		"SYNC_RUN_ON_START must be a boolean",
		"HF_HUB_BASE_URL is invalid",
		"HF_SERVER_BASE_URL is invalid",
		"HF_TIMEOUT must be greater than zero",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err.Error(), want)
		}
	}
}

func TestLoadAPIDefaultsForSyncAndHF(t *testing.T) {
	t.Parallel()

	cfg, err := load(env(nil))
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	if cfg.Sync.Interval != 6*time.Hour || !cfg.Sync.RunOnStart {
		t.Errorf("Sync = %+v, want 6h and run-on-start true", cfg.Sync)
	}
	if cfg.HF.Token != "" || cfg.HF.Timeout != 10*time.Second {
		t.Errorf("HF = %+v, want empty token and 10s timeout", cfg.HF)
	}
}
