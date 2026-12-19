package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/catalogsync"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/db"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/testdb"
)

type fakeSyncService struct {
	mu        sync.Mutex
	startRun  catalogsync.Run
	startErr  error
	status    catalogsync.Status
	statusErr error
	runs      []catalogsync.Run
	total     int64
	listErr   error

	calls      int
	trigger    string
	targetRepo string
	limit      int32
	offset     int64
}

func (f *fakeSyncService) Start(_ context.Context, trigger, targetRepo string) (catalogsync.Run, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.trigger = trigger
	f.targetRepo = targetRepo
	if f.startErr != nil {
		return catalogsync.Run{}, f.startErr
	}
	return f.startRun, nil
}

func (f *fakeSyncService) Status(context.Context) (catalogsync.Status, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.statusErr != nil {
		return catalogsync.Status{}, f.statusErr
	}
	return f.status, nil
}

func (f *fakeSyncService) ListRuns(_ context.Context, limit int32, offset int64) ([]catalogsync.Run, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.limit = limit
	f.offset = offset
	if f.listErr != nil {
		return nil, 0, f.listErr
	}
	return f.runs, f.total, nil
}

type failingSessionStore struct {
	err error
}

func (f failingSessionStore) LookupAdminSession(context.Context, string) (AdminSession, error) {
	return AdminSession{}, f.err
}

func adminTestRouter(t *testing.T, store AdminSessionStore, syncSvc SyncService) testRouter {
	t.Helper()
	opts := Options{
		AllowedOrigins: []string{"http://localhost:5173"},
		AdminSessions:  store,
		Sync:           syncSvc,
	}
	return newTestRouter(t, opts)
}

func adminRequest(
	t *testing.T,
	router http.Handler,
	method, target string,
	token string,
	headers map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	if token != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func seedUserSession(t *testing.T, pool *pgxpool.Pool, role string, opts ...func(*time.Time, *string, *bool)) (string, string) {
	t.Helper()
	userID := uuid.NewString()
	email := "user-" + userID[:8] + "@example.test"
	suspendedAt := false
	suspendedReason := ""
	var expiresAt = time.Now().Add(time.Hour)
	for _, opt := range opts {
		opt(&expiresAt, &suspendedReason, &suspendedAt)
	}
	if suspendedAt && suspendedReason == "" {
		suspendedReason = "suspended for test"
	}
	_, err := pool.Exec(context.Background(), `
		INSERT INTO users (id, email, password_hash, display_name, role, suspended_at, suspended_reason)
		VALUES ($1, $2, $3, 'Test User', $4,
			CASE WHEN $5 THEN now() ELSE NULL END, $6)
	`, userID, email, strings.Repeat("x", 40), role, suspendedAt, suspendedReason)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	rawToken := "session-token-" + uuid.NewString()
	rawCSRF := "csrf-token-" + uuid.NewString()
	_, err = pool.Exec(context.Background(), `
		INSERT INTO sessions (user_id, token_hash, csrf_token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, LEAST(now(), $4::timestamptz - interval '1 hour'))
	`, userID, hashOpaqueToken(rawToken), hashOpaqueToken(rawCSRF), expiresAt)
	if err != nil {
		t.Fatalf("seed session: %v", err)
	}
	return rawToken, rawCSRF
}

func TestAdminSyncAuthenticationAndCSRF(t *testing.T) {
	t.Parallel()
	pool := testdb.Open(t)
	store := NewDBAdminSessionStore(db.New(pool))
	fake := &fakeSyncService{
		startRun: catalogsync.Run{ID: uuid.NewString(), Trigger: catalogsync.TriggerManual, Status: catalogsync.StatusRunning, StartedAt: time.Now().UTC()},
		status:   catalogsync.Status{},
	}
	tr := adminTestRouter(t, store, fake)
	allowedOrigin := map[string]string{"Origin": "http://localhost:5173"}

	t.Run("missing cookie is 401", func(t *testing.T) {
		rec := adminRequest(t, tr.handler, http.MethodPost, "/api/v1/admin/sync", "", nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		env := decodeErrorEnvelope(t, rec)
		if env.Error.Code != "unauthenticated" {
			t.Errorf("code = %q, want unauthenticated", env.Error.Code)
		}
	})

	t.Run("unknown cookie is 401", func(t *testing.T) {
		rec := adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/status", "not-a-real-session", nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("non-admin role is 403", func(t *testing.T) {
		token, csrf := seedUserSession(t, pool, "moderator")
		rec := adminRequest(t, tr.handler, http.MethodPost, "/api/v1/admin/sync", token, map[string]string{
			headerCSRFToken: csrf,
			"Origin":        "http://localhost:5173",
		})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
		env := decodeErrorEnvelope(t, rec)
		if env.Error.Code != "forbidden" {
			t.Errorf("code = %q, want forbidden", env.Error.Code)
		}
	})

	t.Run("suspended admin is 403", func(t *testing.T) {
		suspended := true
		token, _ := seedUserSession(t, pool, "admin", func(_ *time.Time, _ *string, s *bool) { *s = suspended })
		rec := adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/status", token, nil)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("expired session is 401", func(t *testing.T) {
		past := time.Now().Add(-time.Minute)
		token, _ := seedUserSession(t, pool, "admin", func(expires *time.Time, _ *string, _ *bool) { *expires = past })
		rec := adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/status", token, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	adminToken, adminCSRF := seedUserSession(t, pool, "admin")

	t.Run("safe method needs no CSRF", func(t *testing.T) {
		rec := adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/status", adminToken, allowedOrigin)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("mutation without CSRF is 403", func(t *testing.T) {
		rec := adminRequest(t, tr.handler, http.MethodPost, "/api/v1/admin/sync", adminToken, allowedOrigin)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
		env := decodeErrorEnvelope(t, rec)
		if env.Error.Code != "csrf_invalid" {
			t.Errorf("code = %q, want csrf_invalid", env.Error.Code)
		}
	})

	t.Run("mutation with wrong CSRF is 403", func(t *testing.T) {
		rec := adminRequest(t, tr.handler, http.MethodPost, "/api/v1/admin/sync", adminToken, map[string]string{
			headerCSRFToken: "wrong-token",
			"Origin":        "http://localhost:5173",
		})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
		if env := decodeErrorEnvelope(t, rec); env.Error.Code != "csrf_invalid" {
			t.Errorf("code = %q, want csrf_invalid", env.Error.Code)
		}
	})

	t.Run("disallowed Origin is 403", func(t *testing.T) {
		for _, tc := range []struct {
			method string
			path   string
		}{
			{http.MethodGet, "/api/v1/admin/sync/status"},
			{http.MethodPost, "/api/v1/admin/sync"},
		} {
			headers := map[string]string{"Origin": "https://evil.example"}
			if tc.method == http.MethodPost {
				headers[headerCSRFToken] = adminCSRF
			}
			rec := adminRequest(t, tr.handler, tc.method, tc.path, adminToken, headers)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s status = %d, want 403", tc.method, tc.path, rec.Code)
			}
			if env := decodeErrorEnvelope(t, rec); env.Error.Code != "csrf_invalid" {
				t.Errorf("%s %s code = %q, want csrf_invalid", tc.method, tc.path, env.Error.Code)
			}
		}
	})

	t.Run("mutation with CSRF and allowed Origin succeeds", func(t *testing.T) {
		rec := adminRequest(t, tr.handler, http.MethodPost, "/api/v1/admin/sync", adminToken, map[string]string{
			headerCSRFToken: adminCSRF,
			"Origin":        "http://localhost:5173",
		})
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202: %s", rec.Code, rec.Body.String())
		}
		if fake.trigger != catalogsync.TriggerManual || fake.targetRepo != "" {
			t.Errorf("Start called with trigger=%q target=%q", fake.trigger, fake.targetRepo)
		}
	})

	t.Run("session store failure is 500 without leaking details", func(t *testing.T) {
		secretErr := errors.New("database password hunter2 failed")
		failingRouter := adminTestRouter(t, failingSessionStore{err: secretErr}, fake)
		rec := adminRequest(t, failingRouter.handler, http.MethodGet, "/api/v1/admin/sync/status", adminToken, nil)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "hunter2") {
			t.Errorf("response leaked internal error: %s", rec.Body.String())
		}
		if env := decodeErrorEnvelope(t, rec); env.Error.Code != "internal_error" {
			t.Errorf("code = %q", env.Error.Code)
		}
		if !strings.Contains(failingRouter.logs.String(), "admin session lookup failed") {
			t.Errorf("logs missing session lookup error: %s", failingRouter.logs.String())
		}
	})

	if strings.Contains(tr.logs.String(), adminToken) || strings.Contains(tr.logs.String(), adminCSRF) {
		t.Errorf("logs leaked session or CSRF token: %s", tr.logs.String())
	}
}

func TestAdminSyncHandlers(t *testing.T) {
	t.Parallel()
	pool := testdb.Open(t)
	store := NewDBAdminSessionStore(db.New(pool))
	fake := &fakeSyncService{}
	tr := adminTestRouter(t, store, fake)
	token, csrf := seedUserSession(t, pool, "admin")
	mutateHeaders := map[string]string{headerCSRFToken: csrf, "Origin": "http://localhost:5173"}

	t.Run("trigger sync returns 202 running run", func(t *testing.T) {
		started := time.Now().UTC().Truncate(time.Millisecond)
		fake.startRun = catalogsync.Run{
			ID:        uuid.NewString(),
			Trigger:   catalogsync.TriggerManual,
			Status:    catalogsync.StatusRunning,
			StartedAt: started,
		}
		fake.startErr = nil
		rec := adminRequest(t, tr.handler, http.MethodPost, "/api/v1/admin/sync", token, mutateHeaders)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202: %s", rec.Code, rec.Body.String())
		}
		var run catalogsync.Run
		if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
			t.Fatalf("decode run: %v", err)
		}
		if run.ID != fake.startRun.ID || run.Status != "running" || run.Trigger != "manual" {
			t.Errorf("run = %+v", run)
		}
		if fake.trigger != catalogsync.TriggerManual || fake.targetRepo != "" {
			t.Errorf("Start args trigger=%q target=%q", fake.trigger, fake.targetRepo)
		}
	})

	t.Run("trigger conflict returns 409", func(t *testing.T) {
		fake.startErr = catalogsync.ErrSyncRunning
		rec := adminRequest(t, tr.handler, http.MethodPost, "/api/v1/admin/sync", token, mutateHeaders)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want 409", rec.Code)
		}
		if env := decodeErrorEnvelope(t, rec); env.Error.Code != "sync_already_running" {
			t.Errorf("code = %q, want sync_already_running", env.Error.Code)
		}
	})

	t.Run("trigger internal error returns 500 envelope", func(t *testing.T) {
		fake.startErr = errors.New("boom-secret-detail")
		rec := adminRequest(t, tr.handler, http.MethodPost, "/api/v1/admin/sync", token, mutateHeaders)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "boom-secret-detail") {
			t.Errorf("response leaked internal error: %s", rec.Body.String())
		}
		if env := decodeErrorEnvelope(t, rec); env.Error.Code != "internal_error" {
			t.Errorf("code = %q", env.Error.Code)
		}
		fake.startErr = nil
	})

	t.Run("resync existing dataset calls Start with target", func(t *testing.T) {
		fake.startRun = catalogsync.Run{
			ID:        uuid.NewString(),
			Trigger:   catalogsync.TriggerDatasetResync,
			Status:    catalogsync.StatusRunning,
			StartedAt: time.Now().UTC(),
		}
		rec := adminRequest(t, tr.handler, http.MethodPost,
			"/api/v1/admin/datasets/galsenai/wolof_tts/resync", token, mutateHeaders)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202: %s", rec.Code, rec.Body.String())
		}
		if fake.trigger != catalogsync.TriggerDatasetResync || fake.targetRepo != "galsenai/wolof_tts" {
			t.Errorf("Start args trigger=%q target=%q", fake.trigger, fake.targetRepo)
		}
	})

	t.Run("resync missing dataset returns 404", func(t *testing.T) {
		fake.startErr = catalogsync.ErrDatasetNotFound
		rec := adminRequest(t, tr.handler, http.MethodPost,
			"/api/v1/admin/datasets/galsenai/missing/resync", token, mutateHeaders)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
		if env := decodeErrorEnvelope(t, rec); env.Error.Code != "dataset_not_found" {
			t.Errorf("code = %q, want dataset_not_found", env.Error.Code)
		}
		fake.startErr = nil
	})

	t.Run("resync conflict returns 409", func(t *testing.T) {
		fake.startErr = catalogsync.ErrSyncRunning
		rec := adminRequest(t, tr.handler, http.MethodPost,
			"/api/v1/admin/datasets/galsenai/wolof_tts/resync", token, mutateHeaders)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want 409", rec.Code)
		}
		fake.startErr = nil
	})

	t.Run("resync invalid path params returns 400", func(t *testing.T) {
		rec := adminRequest(t, tr.handler, http.MethodPost,
			"/api/v1/admin/datasets/-bad/wolof_tts/resync", token, mutateHeaders)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
		}
		if env := decodeErrorEnvelope(t, rec); env.Error.Code != "invalid_parameter" {
			t.Errorf("code = %q, want invalid_parameter", env.Error.Code)
		}
	})

	t.Run("status returns current and last runs", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Second)
		lastRun := catalogsync.Run{
			ID:        uuid.NewString(),
			Trigger:   catalogsync.TriggerScheduled,
			Status:    catalogsync.StatusSucceeded,
			StartedAt: now.Add(-time.Minute),
			Stats:     catalogsync.Stats{Discovered: 9, Added: 9},
		}
		next := now.Add(5 * time.Hour)
		fake.status = catalogsync.Status{Running: false, LastRun: &lastRun, NextScheduledAt: &next}
		rec := adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/status", token, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		var body map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode status: %v", err)
		}
		for _, key := range []string{"running", "current_run", "last_run", "next_scheduled_at"} {
			if _, ok := body[key]; !ok {
				t.Errorf("status JSON missing key %q: %s", key, rec.Body.String())
			}
		}
		if string(body["current_run"]) != "null" {
			t.Errorf("current_run = %s, want null", body["current_run"])
		}
		if string(body["running"]) != "false" {
			t.Errorf("running = %s, want false", body["running"])
		}
	})

	t.Run("status error returns 500", func(t *testing.T) {
		fake.statusErr = errors.New("status failed")
		rec := adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/status", token, nil)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		fake.statusErr = nil
	})

	t.Run("runs list pagination and validation", func(t *testing.T) {
		fake.runs = nil
		fake.total = 3
		fake.listErr = nil
		rec := adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/runs", token, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"items":[]`) {
			t.Errorf("empty items not encoded as []: %s", rec.Body.String())
		}
		if fake.limit != 20 || fake.offset != 0 {
			t.Errorf("default pagination passed = limit %d offset %d, want 20/0", fake.limit, fake.offset)
		}
		var body paginatedSyncRunsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode runs: %v", err)
		}
		if body.Limit != 20 || body.Offset != 0 || body.Total != 3 || len(body.Items) != 0 {
			t.Errorf("body = %+v", body)
		}

		fake.runs = []catalogsync.Run{{ID: uuid.NewString(), Trigger: "manual", Status: "succeeded", StartedAt: time.Now().UTC()}}
		rec = adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/runs?limit=5&offset=10", token, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if fake.limit != 5 || fake.offset != 10 {
			t.Errorf("pagination passed = limit %d offset %d, want 5/10", fake.limit, fake.offset)
		}
		body = paginatedSyncRunsResponse{}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode runs: %v", err)
		}
		if len(body.Items) != 1 || body.Limit != 5 || body.Offset != 10 || body.Total != 3 {
			t.Errorf("body = %+v", body)
		}

		for _, query := range []string{"limit=0", "limit=101", "limit=abc", "limit=-2", "offset=-1", "offset=abc"} {
			rec = adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/runs?"+query, token, nil)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("%s status = %d, want 400", query, rec.Code)
				continue
			}
			if env := decodeErrorEnvelope(t, rec); env.Error.Code != "invalid_parameter" {
				t.Errorf("%s code = %q, want invalid_parameter", query, env.Error.Code)
			}
		}

		fake.listErr = errors.New("list failed")
		rec = adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/runs", token, nil)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("list error status = %d, want 500", rec.Code)
		}
		fake.listErr = nil
	})
}

func TestAdminSyncRoutesUnavailableWithoutService(t *testing.T) {
	t.Parallel()
	pool := testdb.Open(t)
	store := NewDBAdminSessionStore(db.New(pool))
	tr := adminTestRouter(t, store, nil)
	token, csrf := seedUserSession(t, pool, "admin")
	headers := map[string]string{headerCSRFToken: csrf, "Origin": "http://localhost:5173"}
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/admin/sync"},
		{http.MethodGet, "/api/v1/admin/sync/status"},
		{http.MethodGet, "/api/v1/admin/sync/runs"},
		{http.MethodPost, "/api/v1/admin/datasets/galsenai/wolof_tts/resync"},
	} {
		rec := adminRequest(t, tr.handler, tc.method, tc.path, token, headers)
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s status = %d, want 503", tc.method, tc.path, rec.Code)
		}
		if env := decodeErrorEnvelope(t, rec); env.Error.Code != "service_unavailable" {
			t.Errorf("%s %s code = %q, want service_unavailable", tc.method, tc.path, env.Error.Code)
		}
	}
}

func TestAdminSyncRoutesRequireAuthWhenStoreMissing(t *testing.T) {
	t.Parallel()
	tr := adminTestRouter(t, nil, &fakeSyncService{})
	rec := adminRequest(t, tr.handler, http.MethodGet, "/api/v1/admin/sync/status", "anything", nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestDBAdminSessionStoreMapsNotFound(t *testing.T) {
	t.Parallel()
	pool := testdb.Open(t)
	store := NewDBAdminSessionStore(db.New(pool))
	_, err := store.LookupAdminSession(context.Background(), hashOpaqueToken("missing"))
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("LookupAdminSession error = %v, want ErrSessionNotFound", err)
	}
}
