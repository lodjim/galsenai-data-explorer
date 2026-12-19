package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/catalogsync"
	"github.com/galsenai/galsenai-data-explorer/backend/internal/db"
)

const (
	sessionCookieName = "galsenai_session"
	headerCSRFToken   = "X-CSRF-Token" //nolint:gosec // HTTP header name, not a credential
	defaultSyncLimit  = 20
	maxSyncLimit      = 100
)

var (
	// ErrSessionNotFound indicates no active, unexpired session matches a token.
	ErrSessionNotFound = errors.New("admin session not found")
	repoSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$`)
)

// AdminSession is the authenticated session record needed by admin routes.
type AdminSession struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	CSRFHash  string
	Role      string
	Email     string
	Suspended bool
}

// AdminSessionStore looks up active sessions by the SHA-256 hash of the
// opaque cookie token. Implementations must return ErrSessionNotFound when no
// active session matches.
type AdminSessionStore interface {
	LookupAdminSession(ctx context.Context, tokenHash string) (AdminSession, error)
}

// DBAdminSessionStore reads sessions and users from Postgres.
type DBAdminSessionStore struct {
	queries *db.Queries
}

// NewDBAdminSessionStore creates a PostgreSQL-backed session store.
func NewDBAdminSessionStore(queries *db.Queries) *DBAdminSessionStore {
	return &DBAdminSessionStore{queries: queries}
}

// LookupAdminSession resolves a hashed session token to an active session.
func (s *DBAdminSessionStore) LookupAdminSession(ctx context.Context, tokenHash string) (AdminSession, error) {
	if s == nil || s.queries == nil {
		return AdminSession{}, errors.New("admin session store is not configured")
	}
	row, err := s.queries.GetActiveSessionByTokenHash(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return AdminSession{}, ErrSessionNotFound
	}
	if err != nil {
		return AdminSession{}, err
	}
	return AdminSession{
		ID:        row.ID,
		UserID:    row.UserID,
		CSRFHash:  row.CsrfTokenHash,
		Role:      row.Role,
		Email:     row.Email,
		Suspended: row.SuspendedAt.Valid,
	}, nil
}

// SyncService is the admin-facing catalog sync surface.
type SyncService interface {
	Start(ctx context.Context, trigger, targetRepo string) (catalogsync.Run, error)
	Status(ctx context.Context) (catalogsync.Status, error)
	ListRuns(ctx context.Context, limit int32, offset int64) ([]catalogsync.Run, int64, error)
}

type adminSessionKey struct{}

func hashOpaqueToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func originAllowed(origin string, allowed []string) bool {
	for _, candidate := range allowed {
		if strings.EqualFold(strings.TrimSpace(candidate), origin) {
			return true
		}
	}
	return false
}

func isSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// adminAuthMiddleware enforces the opaque session cookie, admin role, origin
// allowlist, and per-session CSRF token described in ADR-0002. Full login and
// session issuance endpoints arrive with GAL-17; this guard only consumes rows
// already present in the sessions table.
func adminAuthMiddleware(store AdminSessionStore, allowedOrigins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger := loggerFromContext(r.Context())

			if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" && !originAllowed(origin, allowedOrigins) {
				WriteError(w, r, http.StatusForbidden, "csrf_invalid", "The request origin is not allowed.", nil)
				return
			}
			if store == nil {
				logger.ErrorContext(r.Context(), "admin session store is not configured")
				WriteError(w, r, http.StatusServiceUnavailable, "service_unavailable", "Authentication is temporarily unavailable.", nil)
				return
			}

			cookie, err := r.Cookie(sessionCookieName)
			if err != nil || strings.TrimSpace(cookie.Value) == "" || len(cookie.Value) > 512 {
				WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication is required.", nil)
				return
			}

			session, err := store.LookupAdminSession(r.Context(), hashOpaqueToken(cookie.Value))
			if err != nil {
				if errors.Is(err, ErrSessionNotFound) {
					WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "Authentication is required.", nil)
					return
				}
				logger.ErrorContext(r.Context(), "admin session lookup failed", "error", err)
				WriteError(w, r, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.", nil)
				return
			}
			if session.Suspended || session.Role != "admin" {
				WriteError(w, r, http.StatusForbidden, "forbidden", "You do not have permission to perform this action.", nil)
				return
			}

			if !isSafeMethod(r.Method) {
				presented := strings.TrimSpace(r.Header.Get(headerCSRFToken))
				computed := hashOpaqueToken(presented)
				if presented == "" ||
					subtle.ConstantTimeCompare([]byte(computed), []byte(session.CSRFHash)) != 1 {
					WriteError(w, r, http.StatusForbidden, "csrf_invalid", "The CSRF token is missing or invalid.", nil)
					return
				}
			}

			ctx := context.WithValue(r.Context(), adminSessionKey{}, session)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func (a *api) requireSyncService(w http.ResponseWriter, r *http.Request) (SyncService, bool) {
	if a.sync == nil {
		loggerFromContext(r.Context()).ErrorContext(r.Context(), "catalog sync service is not configured")
		WriteError(w, r, http.StatusServiceUnavailable, "service_unavailable", "Catalog sync is temporarily unavailable.", nil)
		return nil, false
	}
	return a.sync, true
}

func (a *api) handleTriggerSync(w http.ResponseWriter, r *http.Request) {
	svc, ok := a.requireSyncService(w, r)
	if !ok {
		return
	}
	run, err := svc.Start(r.Context(), catalogsync.TriggerManual, "")
	if err != nil {
		a.writeSyncError(w, r, err, "start manual catalog sync")
		return
	}
	WriteJSON(w, r, http.StatusAccepted, run)
}

func (a *api) handleResyncDataset(w http.ResponseWriter, r *http.Request) {
	namespace := chi.URLParam(r, "namespace")
	name := chi.URLParam(r, "name")
	if !repoSegmentPattern.MatchString(namespace) || !repoSegmentPattern.MatchString(name) {
		WriteError(w, r, http.StatusBadRequest, "invalid_parameter",
			"namespace and name must be valid Hugging Face repository identifiers.", nil)
		return
	}
	svc, ok := a.requireSyncService(w, r)
	if !ok {
		return
	}
	run, err := svc.Start(r.Context(), catalogsync.TriggerDatasetResync, namespace+"/"+name)
	if err != nil {
		a.writeSyncError(w, r, err, "start dataset resync")
		return
	}
	WriteJSON(w, r, http.StatusAccepted, run)
}

func (a *api) writeSyncError(w http.ResponseWriter, r *http.Request, err error, action string) {
	switch {
	case errors.Is(err, catalogsync.ErrSyncRunning):
		WriteError(w, r, http.StatusConflict, "sync_already_running", "A catalog sync is already running.", nil)
	case errors.Is(err, catalogsync.ErrDatasetNotFound):
		WriteError(w, r, http.StatusNotFound, "dataset_not_found", "The requested dataset was not found in the catalog.", nil)
	default:
		loggerFromContext(r.Context()).ErrorContext(r.Context(), action+" failed", "error", err)
		WriteError(w, r, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.", nil)
	}
}

func (a *api) handleSyncStatus(w http.ResponseWriter, r *http.Request) {
	svc, ok := a.requireSyncService(w, r)
	if !ok {
		return
	}
	status, err := svc.Status(r.Context())
	if err != nil {
		loggerFromContext(r.Context()).ErrorContext(r.Context(), "read catalog sync status", "error", err)
		WriteError(w, r, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.", nil)
		return
	}
	WriteJSON(w, r, http.StatusOK, status)
}

type paginatedSyncRunsResponse struct {
	Items  []catalogsync.Run `json:"items"`
	Limit  int32             `json:"limit"`
	Offset int64             `json:"offset"`
	Total  int64             `json:"total"`
}

func parsePagination(r *http.Request) (int32, int64, bool) {
	limit := int64(defaultSyncLimit)
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || parsed < 1 || parsed > maxSyncLimit {
			return 0, 0, false
		}
		limit = parsed
	}
	offset := int64(0)
	if raw := strings.TrimSpace(r.URL.Query().Get("offset")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed < 0 {
			return 0, 0, false
		}
		offset = parsed
	}
	return int32(limit), offset, true
}

func (a *api) handleListSyncRuns(w http.ResponseWriter, r *http.Request) {
	limit, offset, valid := parsePagination(r)
	if !valid {
		WriteError(w, r, http.StatusBadRequest, "invalid_parameter",
			"limit must be between 1 and 100 and offset must be zero or greater.", nil)
		return
	}
	svc, ok := a.requireSyncService(w, r)
	if !ok {
		return
	}
	items, total, err := svc.ListRuns(r.Context(), limit, offset)
	if err != nil {
		loggerFromContext(r.Context()).ErrorContext(r.Context(), "list catalog sync runs", "error", err)
		WriteError(w, r, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.", nil)
		return
	}
	if items == nil {
		items = []catalogsync.Run{}
	}
	WriteJSON(w, r, http.StatusOK, paginatedSyncRunsResponse{
		Items:  items,
		Limit:  limit,
		Offset: offset,
		Total:  total,
	})
}
