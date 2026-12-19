// Package testdb creates isolated PostgreSQL databases for integration tests.
package testdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Open creates a fresh database from TEST_DATABASE_URL, applies every goose
// migration Up section, and drops the database when the test finishes. Tests
// are skipped when TEST_DATABASE_URL is not set.
func Open(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if base == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}
	adminURL, err := url.Parse(base)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	if adminURL.Scheme != "postgres" && adminURL.Scheme != "postgresql" {
		t.Fatalf("TEST_DATABASE_URL scheme = %q, want postgres or postgresql", adminURL.Scheme)
	}
	adminURL.Path = "/postgres"

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	admin, err := pgx.Connect(ctx, adminURL.String())
	if err != nil {
		t.Fatalf("connect admin database: %v", err)
	}
	defer func() { _ = admin.Close(context.Background()) }()

	var suffix [6]byte
	if _, err = rand.Read(suffix[:]); err != nil {
		t.Fatalf("generate database suffix: %v", err)
	}
	dbName := "galsenai_test_" + hex.EncodeToString(suffix[:])
	if _, err = admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{dbName}.Sanitize()); err != nil {
		t.Fatalf("create test database: %v", err)
	}

	testURL := *adminURL
	testURL.Path = "/" + dbName
	dsn := testURL.String()

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cleanupCancel()
		cleanupConn, cleanupErr := pgx.Connect(cleanupCtx, adminURL.String())
		if cleanupErr != nil {
			t.Logf("testdb cleanup: connect admin database: %v", cleanupErr)
			return
		}
		defer func() { _ = cleanupConn.Close(cleanupCtx) }()
		if _, cleanupErr = cleanupConn.Exec(cleanupCtx,
			"SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()",
			dbName,
		); cleanupErr != nil {
			t.Logf("testdb cleanup: terminate connections: %v", cleanupErr)
		}
		if _, cleanupErr = cleanupConn.Exec(cleanupCtx, "DROP DATABASE IF EXISTS "+pgx.Identifier{dbName}.Sanitize()); cleanupErr != nil {
			t.Logf("testdb cleanup: drop database: %v", cleanupErr)
		}
	})

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("create test database pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}
	applyMigrations(t, ctx, pool)
	return pool
}

// ApplyMigrations executes all migration Up sections in order.
func applyMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	dir := migrationsDir(t)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read migrations directory %s: %v", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // migrations directory is resolved from this source file
		if err != nil {
			t.Fatalf("read migration %s: %v", name, err)
		}
		up := upSection(string(raw))
		if strings.TrimSpace(up) == "" {
			t.Fatalf("migration %s has empty Up section", name)
		}
		if _, err := pool.Exec(ctx, up); err != nil {
			t.Fatalf("apply migration %s: %v", name, err)
		}
	}
}

func upSection(content string) string {
	start := strings.Index(content, "-- +goose Up")
	if start < 0 {
		return ""
	}
	content = content[start:]
	if end := strings.Index(content, "-- +goose Down"); end >= 0 {
		content = content[:end]
	}
	lines := strings.Split(content, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- +goose ") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func migrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve testdb source path")
	}
	// internal/testdb/testdb.go -> backend/migrations
	dir := filepath.Join(filepath.Dir(file), "..", "..", "migrations")
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("migrations directory %s is unavailable: %v", dir, err)
	}
	return dir
}
