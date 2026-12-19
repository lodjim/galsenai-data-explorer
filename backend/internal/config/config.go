// Package config loads and validates runtime configuration from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Environment identifies a deployment environment.
type Environment string

// Environment values accepted for APP_ENV.
const (
	EnvironmentDevelopment Environment = "development"
	EnvironmentTest        Environment = "test"
	EnvironmentStaging     Environment = "staging"
	EnvironmentProduction  Environment = "production"
)

// HTTPConfig holds server addresses and timeouts.
type HTTPConfig struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

// Config is the validated runtime configuration for the API service.
type Config struct {
	Environment    Environment
	HTTP           HTTPConfig
	DatabaseURL    string
	AllowedOrigins []string
	LogLevel       slog.Level
}

// Load reads configuration from the process environment.
func Load() (Config, error) {
	return load(os.LookupEnv)
}

type lookupFunc func(string) (string, bool)

func load(lookup lookupFunc) (Config, error) {
	var problems []string
	cfg := Config{}

	rawEnv := value(lookup, "APP_ENV", string(EnvironmentDevelopment))
	cfg.Environment = Environment(strings.ToLower(rawEnv))
	switch cfg.Environment {
	case EnvironmentDevelopment, EnvironmentTest, EnvironmentStaging, EnvironmentProduction:
	default:
		problems = append(problems, fmt.Sprintf("APP_ENV must be one of development, test, staging, production (got %q)", rawEnv))
	}

	addr := value(lookup, "HTTP_ADDR", ":8080")
	if err := validateAddr(addr); err != nil {
		problems = append(problems, fmt.Sprintf("HTTP_ADDR %q is invalid: %v", addr, err))
	}

	cfg.HTTP = HTTPConfig{
		Addr:              addr,
		ReadHeaderTimeout: parseDuration(lookup, "HTTP_READ_HEADER_TIMEOUT", 5*time.Second, &problems),
		ReadTimeout:       parseDuration(lookup, "HTTP_READ_TIMEOUT", 15*time.Second, &problems),
		WriteTimeout:      parseDuration(lookup, "HTTP_WRITE_TIMEOUT", 30*time.Second, &problems),
		IdleTimeout:       parseDuration(lookup, "HTTP_IDLE_TIMEOUT", 60*time.Second, &problems),
		ShutdownTimeout:   parseDuration(lookup, "HTTP_SHUTDOWN_TIMEOUT", 15*time.Second, &problems),
	}

	cfg.DatabaseURL = value(lookup, "DATABASE_URL", "")
	requiresDatabase := cfg.Environment == EnvironmentStaging || cfg.Environment == EnvironmentProduction
	if requiresDatabase && cfg.DatabaseURL == "" {
		problems = append(problems, fmt.Sprintf("DATABASE_URL is required when APP_ENV=%s", cfg.Environment))
	}
	if cfg.DatabaseURL != "" {
		if err := validateDatabaseURL(cfg.DatabaseURL); err != nil {
			problems = append(problems, fmt.Sprintf("DATABASE_URL is invalid: %v", err))
		}
	}

	cfg.AllowedOrigins = parseOrigins(value(lookup, "ALLOWED_ORIGINS", ""))
	if len(cfg.AllowedOrigins) == 0 {
		if requiresDatabase {
			problems = append(problems, fmt.Sprintf("ALLOWED_ORIGINS is required when APP_ENV=%s", cfg.Environment))
		} else {
			cfg.AllowedOrigins = []string{"http://localhost:5173", "http://127.0.0.1:5173"}
		}
	}
	for _, origin := range cfg.AllowedOrigins {
		if err := validateOrigin(origin, requiresDatabase); err != nil {
			problems = append(problems, fmt.Sprintf("ALLOWED_ORIGINS entry %q is invalid: %v", origin, err))
		}
	}

	cfg.LogLevel = parseLogLevel(value(lookup, "LOG_LEVEL", "info"), &problems)

	if len(problems) > 0 {
		return Config{}, fmt.Errorf("invalid configuration: %s", strings.Join(problems, "; "))
	}
	return cfg, nil
}

func value(lookup lookupFunc, key, fallback string) string {
	raw, ok := lookup(key)
	if !ok {
		return fallback
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}

func parseDuration(lookup lookupFunc, key string, fallback time.Duration, problems *[]string) time.Duration {
	raw := value(lookup, key, "")
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		*problems = append(*problems, fmt.Sprintf("%s must be a duration such as 15s (got %q)", key, raw))
		return fallback
	}
	if d <= 0 {
		*problems = append(*problems, fmt.Sprintf("%s must be greater than zero (got %q)", key, raw))
		return fallback
	}
	return d
}

func validateAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host != "" && net.ParseIP(host) == nil && !validHostname(host) {
		return fmt.Errorf("invalid host %q", host)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	return nil
}

func validHostname(host string) bool {
	if len(host) == 0 || len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for _, r := range label {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' {
				return false
			}
		}
	}
	return true
}

func validateDatabaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return fmt.Errorf("scheme must be postgres or postgresql")
	}
	if u.Host == "" {
		return fmt.Errorf("host is required")
	}
	if strings.TrimPrefix(u.Path, "/") == "" {
		return fmt.Errorf("database name is required")
	}
	return nil
}

func parseOrigins(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

func validateOrigin(origin string, requireHTTPS bool) error {
	if origin == "*" {
		return fmt.Errorf("wildcard origin is not allowed with credentialed requests")
	}
	u, err := url.Parse(origin)
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("scheme must be http or https")
	}
	if requireHTTPS && u.Scheme != "https" {
		return fmt.Errorf("https is required outside development and test")
	}
	if u.Host == "" {
		return fmt.Errorf("host is required")
	}
	if u.User != nil {
		return fmt.Errorf("userinfo is not allowed")
	}
	if u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("origin must not contain a path, query, or fragment")
	}
	return nil
}

func parseLogLevel(raw string, problems *[]string) slog.Level {
	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		*problems = append(*problems, fmt.Sprintf("LOG_LEVEL must be one of debug, info, warn, error (got %q)", raw))
		return slog.LevelInfo
	}
}
