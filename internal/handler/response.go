package handler

import (
	"encoding/json"
	"net/http"
)

// Error codes every handler in this package uses. Centralizing them here
// means a client can reliably switch on `error.code` instead of
// string-matching `error.message` — messages are for humans reading logs,
// codes are for programs branching on them. This is the "consistent
// error shape" piece of Module 1.5.
const (
	CodeInvalidRequest      = "invalid_request"
	CodeValidationError     = "validation_error"
	CodeEmailAlreadyExists  = "email_already_exists"
	CodeInvalidCredentials  = "invalid_credentials"
	CodeUnauthorized        = "unauthorized"
	CodeNotFound            = "not_found"
	CodeConflict            = "conflict"
	CodeInsufficientStock   = "insufficient_stock"
	CodeEmptyCart           = "empty_cart"
	CodeIdempotencyRequired = "idempotency_key_required"
	CodeIdempotencyInFlight = "idempotency_key_in_flight"
	CodeInternal            = "internal_error"
)

type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError always emits {"error": {"code": ..., "message": ...}} — the
// same shape from every handler in this project, so a client written
// against one endpoint's errors already knows every other endpoint's
// shape too.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: errorDetail{Code: code, Message: message}})
}
