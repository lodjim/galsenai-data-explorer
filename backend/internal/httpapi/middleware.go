package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

type contextKey int

const (
	requestIDKey contextKey = iota
	loggerKey
)

const (
	headerRequestID = "X-Request-ID"
	headerCSP       = "Content-Security-Policy"
	headerHSTS      = "Strict-Transport-Security"
	hstsMaxAge      = "max-age=31536000; includeSubDomains"
	apiCSP          = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
)

// RequestIDFromContext returns the request id attached by RequestIDMiddleware.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

func loggerFromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(loggerKey).(*slog.Logger); ok && logger != nil {
		return logger
	}
	return slog.Default()
}

func withLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

// requestIDMiddleware propagates a valid incoming UUID or generates a new one.
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := newRequestID(r.Header.Get(headerRequestID))
		w.Header().Set(headerRequestID, id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func newRequestID(incoming string) string {
	if parsed, err := uuid.Parse(strings.TrimSpace(incoming)); err == nil {
		return parsed.String()
	}
	return uuid.NewString()
}

// requestLoggerMiddleware logs one structured line per request after it completes.
func requestLoggerMiddleware(base *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			requestID := RequestIDFromContext(r.Context())
			reqLogger := base.With(
				"request_id", requestID,
				"method", r.Method,
				"path", r.URL.Path,
			)
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			ctx := withLogger(r.Context(), reqLogger)

			next.ServeHTTP(ww, r.WithContext(ctx))

			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}
			attrs := []any{
				"status", status,
				"bytes", ww.BytesWritten(),
				"duration_ms", float64(time.Since(start).Microseconds()) / 1000,
				"remote_ip", remoteIP(r),
			}
			switch {
			case status >= http.StatusInternalServerError:
				reqLogger.ErrorContext(ctx, "http request completed", attrs...)
			case status >= http.StatusBadRequest:
				reqLogger.WarnContext(ctx, "http request completed", attrs...)
			default:
				reqLogger.InfoContext(ctx, "http request completed", attrs...)
			}
		})
	}
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// recovererMiddleware converts panics into logged 500 error envelopes and never exposes the panic value.
func recovererMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				rec := recover()
				if rec == nil {
					return
				}
				if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(rec)
				}
				loggerFromContext(r.Context()).ErrorContext(r.Context(), "panic recovered",
					"panic", fmt.Sprint(rec),
					"stack", string(debug.Stack()),
				)
				if ww, ok := w.(interface{ Status() int }); ok && ww.Status() != 0 {
					return
				}
				WriteError(w, r, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.", nil)
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// securityHeadersMiddleware sets conservative headers for every API response.
func securityHeadersMiddleware(forceHSTS bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
			h.Set("Cross-Origin-Opener-Policy", "same-origin")
			h.Set("Cross-Origin-Resource-Policy", "same-origin")
			h.Set(headerCSP, apiCSP)
			if forceHSTS || r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
				h.Set(headerHSTS, hstsMaxAge)
			}
			next.ServeHTTP(w, r)
		})
	}
}
