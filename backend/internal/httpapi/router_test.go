package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/health"
)

type testRouter struct {
	handler http.Handler
	logs    *bytes.Buffer
}

func newTestRouter(t *testing.T, opts Options) testRouter {
	t.Helper()
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	if opts.Logger == nil {
		opts.Logger = logger
	}
	if len(opts.AllowedOrigins) == 0 {
		opts.AllowedOrigins = []string{"http://localhost:5173"}
	}
	if opts.StartedAt.IsZero() {
		opts.StartedAt = time.Now()
	}
	return testRouter{handler: NewRouter(opts), logs: &buf}
}

func (tr testRouter) do(method, target string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	tr.handler.ServeHTTP(rec, req)
	return rec
}

func decodeErrorEnvelope(t *testing.T, rec *httptest.ResponseRecorder) ErrorEnvelope {
	t.Helper()
	var env ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("response is not an error envelope: %v\n%s", err, rec.Body.String())
	}
	return env
}

func lastLogEntry(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) == 0 || lines[len(lines)-1] == "" {
		t.Fatal("no log output")
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &entry); err != nil {
		t.Fatalf("log line is not JSON: %v\n%s", err, lines[len(lines)-1])
	}
	return entry
}

func TestHealthz(t *testing.T) {
	t.Parallel()
	tr := newTestRouter(t, Options{Version: "1.2.3", Commit: "abc123"})

	rec := tr.do(http.MethodGet, "/healthz", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	requestID := rec.Header().Get(headerRequestID)
	if _, err := uuid.Parse(requestID); err != nil {
		t.Errorf("X-Request-ID %q is not a UUID: %v", requestID, err)
	}

	var body healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Status != "ok" || body.Service != serviceName || body.Version != "1.2.3" || body.Commit != "abc123" {
		t.Errorf("unexpected body: %+v", body)
	}
	if body.UptimeSeconds < 0 {
		t.Errorf("uptime = %v, want >= 0", body.UptimeSeconds)
	}

	wantHeaders := map[string]string{
		"X-Content-Type-Options":     "nosniff",
		"X-Frame-Options":            "DENY",
		"Referrer-Policy":            "strict-origin-when-cross-origin",
		"Permissions-Policy":         "camera=(), microphone=(), geolocation=()",
		"Cross-Origin-Opener-Policy": "same-origin",
		headerCSP:                    apiCSP,
	}
	for name, want := range wantHeaders {
		if got := rec.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if got := rec.Header().Get(headerHSTS); got != "" {
		t.Errorf("HSTS = %q in plain development request, want empty", got)
	}

	entry := lastLogEntry(t, tr.logs)
	if entry["msg"] != "http request completed" {
		t.Errorf("log msg = %v", entry["msg"])
	}
	if entry["request_id"] != requestID {
		t.Errorf("log request_id = %v, want %s", entry["request_id"], requestID)
	}
	if entry["status"] != float64(http.StatusOK) {
		t.Errorf("log status = %v, want 200", entry["status"])
	}
}

func TestRequestIDEchoAndRejectInvalid(t *testing.T) {
	t.Parallel()
	tr := newTestRouter(t, Options{})

	valid := uuid.NewString()
	rec := tr.do(http.MethodGet, "/healthz", map[string]string{headerRequestID: valid})
	if got := rec.Header().Get(headerRequestID); got != valid {
		t.Errorf("echoed request id = %q, want %q", got, valid)
	}

	rec = tr.do(http.MethodGet, "/healthz", map[string]string{headerRequestID: "not-a-uuid\r\nforged"})
	got := rec.Header().Get(headerRequestID)
	if got == "not-a-uuid\r\nforged" {
		t.Fatal("invalid incoming request id was echoed")
	}
	if _, err := uuid.Parse(got); err != nil {
		t.Errorf("generated request id %q is not a UUID: %v", got, err)
	}
}

func TestRequestLogsOmitQueryString(t *testing.T) {
	t.Parallel()
	tr := newTestRouter(t, Options{})

	rec := tr.do(http.MethodGet, "/healthz?token=super-secret&x=1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if strings.Contains(tr.logs.String(), "super-secret") {
		t.Errorf("logs leaked query string: %s", tr.logs.String())
	}
	entry := lastLogEntry(t, tr.logs)
	if entry["path"] != "/healthz" {
		t.Errorf("logged path = %v, want /healthz", entry["path"])
	}
}

func TestReadyz(t *testing.T) {
	t.Parallel()

	t.Run("ready without checks", func(t *testing.T) {
		t.Parallel()
		tr := newTestRouter(t, Options{Readiness: health.New(time.Second)})
		rec := tr.do(http.MethodGet, "/readyz", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var body readinessResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Status != "ready" || len(body.Checks) != 0 {
			t.Errorf("unexpected body: %+v", body)
		}
	})

	t.Run("not ready when a check fails", func(t *testing.T) {
		t.Parallel()
		checker := health.New(time.Second)
		checker.Register("postgres", func(_ context.Context) error { return errors.New("dial tcp refused") })
		tr := newTestRouter(t, Options{Readiness: checker})

		rec := tr.do(http.MethodGet, "/readyz", nil)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
		var body readinessResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Status != "not_ready" || body.Checks["postgres"].Status != health.StatusError {
			t.Errorf("unexpected body: %+v", body)
		}
		entry := lastLogEntry(t, tr.logs)
		if entry["status"] != float64(http.StatusServiceUnavailable) {
			t.Errorf("log status = %v, want 503", entry["status"])
		}
	})
}

func TestNotFoundAndMethodNotAllowedUseErrorEnvelope(t *testing.T) {
	t.Parallel()
	tr := newTestRouter(t, Options{})

	rec := tr.do(http.MethodGet, "/api/v1/unknown", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("404 status = %d, want 404", rec.Code)
	}
	env := decodeErrorEnvelope(t, rec)
	if env.Error.Code != "not_found" || env.Error.Message == "" {
		t.Errorf("unexpected error envelope: %+v", env)
	}
	if env.Error.RequestID != rec.Header().Get(headerRequestID) {
		t.Errorf("error request_id = %q, header = %q", env.Error.RequestID, rec.Header().Get(headerRequestID))
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}

	rec = tr.do(http.MethodPost, "/healthz", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("405 status = %d, want 405", rec.Code)
	}
	env = decodeErrorEnvelope(t, rec)
	if env.Error.Code != "method_not_allowed" {
		t.Errorf("error code = %q, want method_not_allowed", env.Error.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("security headers missing on 405 response")
	}
}

func TestPanicRecoveryReturnsSafeEnvelope(t *testing.T) {
	t.Parallel()
	tr := newTestRouter(t, Options{
		Mount: func(r chi.Router) {
			r.Get("/__test/panic", func(http.ResponseWriter, *http.Request) {
				panic("database password leak: hunter2")
			})
		},
	})

	rec := tr.do(http.MethodGet, "/__test/panic", nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "hunter2") {
		t.Errorf("response leaked panic value: %s", rec.Body.String())
	}
	env := decodeErrorEnvelope(t, rec)
	if env.Error.Code != "internal_error" || env.Error.Message != "An unexpected error occurred." {
		t.Errorf("unexpected error envelope: %+v", env)
	}
	if env.Error.RequestID == "" || env.Error.RequestID != rec.Header().Get(headerRequestID) {
		t.Errorf("request id mismatch: envelope=%q header=%q", env.Error.RequestID, rec.Header().Get(headerRequestID))
	}
	logs := tr.logs.String()
	if !strings.Contains(logs, `"msg":"panic recovered"`) || !strings.Contains(logs, "stack") {
		t.Errorf("panic was not logged with stack: %s", logs)
	}
	lines := strings.Split(strings.TrimSpace(logs), "\n")
	var completion map[string]any
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &completion); err != nil {
		t.Fatalf("completion log is not JSON: %v", err)
	}
	if completion["msg"] != "http request completed" || completion["status"] != float64(http.StatusInternalServerError) {
		t.Errorf("unexpected completion log: %v", completion)
	}
}

func TestCORS(t *testing.T) {
	t.Parallel()
	tr := newTestRouter(t, Options{AllowedOrigins: []string{"http://localhost:5173"}})

	rec := tr.do(http.MethodGet, "/healthz", map[string]string{"Origin": "http://localhost:5173"})
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("Access-Control-Allow-Origin = %q, want allowed origin", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want true", got)
	}
	exposed := strings.ToLower(rec.Header().Get("Access-Control-Expose-Headers"))
	if !strings.Contains(exposed, "x-request-id") {
		t.Errorf("Access-Control-Expose-Headers = %q, want X-Request-ID", rec.Header().Get("Access-Control-Expose-Headers"))
	}

	preflight := tr.do(http.MethodOptions, "/healthz", map[string]string{
		"Origin":                         "http://localhost:5173",
		"Access-Control-Request-Method":  http.MethodPost,
		"Access-Control-Request-Headers": "content-type,x-csrf-token,x-request-id",
	})
	if preflight.Code >= 400 {
		t.Fatalf("preflight status = %d, want 2xx\n%s", preflight.Code, preflight.Body.String())
	}
	if got := preflight.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("preflight allow origin = %q", got)
	}
	if got := preflight.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, http.MethodPost) {
		t.Errorf("preflight allow methods = %q, want POST", got)
	}
	if got := strings.ToLower(preflight.Header().Get("Access-Control-Allow-Headers")); !strings.Contains(got, "x-csrf-token") {
		t.Errorf("preflight allow headers = %q, want X-CSRF-Token", got)
	}

	denied := tr.do(http.MethodGet, "/healthz", map[string]string{"Origin": "https://evil.example"})
	if got := denied.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q for disallowed origin, want empty", got)
	}
}

func TestHSTS(t *testing.T) {
	t.Parallel()

	forced := newTestRouter(t, Options{ForceHSTS: true})
	rec := forced.do(http.MethodGet, "/healthz", nil)
	if got := rec.Header().Get(headerHSTS); got != hstsMaxAge {
		t.Errorf("forced HSTS = %q, want %q", got, hstsMaxAge)
	}

	proxied := newTestRouter(t, Options{})
	rec = proxied.do(http.MethodGet, "/healthz", map[string]string{"X-Forwarded-Proto": "https"})
	if got := rec.Header().Get(headerHSTS); got != hstsMaxAge {
		t.Errorf("proxied TLS HSTS = %q, want %q", got, hstsMaxAge)
	}
}
