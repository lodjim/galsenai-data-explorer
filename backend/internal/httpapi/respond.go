package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// ErrorDetail is the machine-readable error payload described by the OpenAPI contract.
type ErrorDetail struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Details   any    `json:"details,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

// ErrorEnvelope wraps every API error response.
type ErrorEnvelope struct {
	Error ErrorDetail `json:"error"`
}

// WriteJSON encodes payload as JSON with the standard API headers.
func WriteJSON(w http.ResponseWriter, r *http.Request, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		loggerFromContext(r.Context()).ErrorContext(r.Context(), "encode json response failed", slog.Any("error", err))
		writeRawError(w, http.StatusInternalServerError, "internal_error", "An unexpected error occurred.", RequestIDFromContext(r.Context()))
		return
	}
	writeBody(w, status, body)
}

// WriteError writes the standard error envelope with the request id attached.
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string, details any) {
	requestID := RequestIDFromContext(r.Context())
	envelope := ErrorEnvelope{Error: ErrorDetail{
		Code:      code,
		Message:   message,
		Details:   details,
		RequestID: requestID,
	}}
	WriteJSON(w, r, status, envelope)
}

// WriteNoContent sends a 204 response with no body.
func WriteNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func writeRawError(w http.ResponseWriter, status int, code, message, requestID string) {
	envelope := ErrorEnvelope{Error: ErrorDetail{Code: code, Message: message, RequestID: requestID}}
	body, err := json.Marshal(envelope)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal_error","message":"An unexpected error occurred."}}`, status)
		return
	}
	writeBody(w, status, body)
}

func writeBody(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}
