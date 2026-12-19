package hf

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"
)

// ErrorKind classifies Hugging Face client failures.
type ErrorKind string

// Error kinds returned by the client.
const (
	KindInvalidArgument ErrorKind = "invalid_argument"
	KindNotFound        ErrorKind = "not_found"
	KindUnauthorized    ErrorKind = "unauthorized"
	KindForbidden       ErrorKind = "forbidden"
	KindRateLimited     ErrorKind = "rate_limited"
	KindServer          ErrorKind = "server"
	KindTimeout         ErrorKind = "timeout"
	KindTransport       ErrorKind = "transport"
	KindDecode          ErrorKind = "decode"
	KindClient          ErrorKind = "client"
)

// Error is the typed error returned for every Hugging Face failure.
type Error struct {
	Kind       ErrorKind
	Op         string
	StatusCode int
	RetryAfter time.Duration
	Message    string
	Err        error
}

// Error implements error without ever including request headers or tokens.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	prefix := "hf"
	if e.Op != "" {
		prefix = "hf " + e.Op
	}
	if e.StatusCode > 0 {
		prefix = fmt.Sprintf("%s: status %d", prefix, e.StatusCode)
	}
	if e.Message != "" {
		prefix += ": " + e.Message
	}
	if e.Err != nil && !errors.Is(e.Err, context.Canceled) && !errors.Is(e.Err, context.DeadlineExceeded) {
		prefix += ": " + e.Err.Error()
	}
	return prefix
}

// Unwrap exposes the underlying cause for errors.Is / errors.As.
func (e *Error) Unwrap() error { return e.Err }

// Timeout reports whether the failure was a request timeout.
func (e *Error) Timeout() bool { return e != nil && e.Kind == KindTimeout }

// Temporary reports whether the failure may succeed on a retry.
func (e *Error) Temporary() bool { return e != nil && e.retryable() }

func (e *Error) retryable() bool {
	if e == nil {
		return false
	}
	switch e.Kind {
	case KindRateLimited, KindServer, KindTimeout:
		return true
	case KindTransport:
		return !errors.Is(e.Err, context.Canceled)
	default:
		return false
	}
}

// IsNotFound reports whether err is a typed Hugging Face 404 error.
func IsNotFound(err error) bool {
	return hasKind(err, KindNotFound)
}

// IsUnauthorized reports whether err is a typed Hugging Face 401 error.
func IsUnauthorized(err error) bool {
	return hasKind(err, KindUnauthorized)
}

// IsForbidden reports whether err is a typed Hugging Face 403 error.
func IsForbidden(err error) bool {
	return hasKind(err, KindForbidden)
}

// IsRateLimited reports whether err is a typed Hugging Face 429 error.
func IsRateLimited(err error) bool {
	return hasKind(err, KindRateLimited)
}

// IsTimeout reports whether err is a typed Hugging Face timeout error.
func IsTimeout(err error) bool {
	return hasKind(err, KindTimeout)
}

func hasKind(err error, kind ErrorKind) bool {
	var target *Error
	return errors.As(err, &target) && target.Kind == kind
}

// RetryAfterFrom reports the server-requested delay attached to err, if any.
func RetryAfterFrom(err error) time.Duration {
	var target *Error
	if errors.As(err, &target) {
		return target.RetryAfter
	}
	return 0
}

func invalidArgument(op, format string, args ...any) *Error {
	return &Error{Kind: KindInvalidArgument, Op: op, Message: fmt.Sprintf(format, args...)}
}

func validateBaseURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return nil, fmt.Errorf("base URL scheme must be http or https")
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("base URL host is required")
	}
	if parsed.User != nil {
		return nil, fmt.Errorf("base URL must not include userinfo")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("base URL must not include a query or fragment")
	}
	parsed.Path = trimTrailingSlash(parsed.Path)
	return parsed, nil
}

func trimTrailingSlash(value string) string {
	for len(value) > 0 && value[len(value)-1] == '/' {
		value = value[:len(value)-1]
	}
	return value
}
