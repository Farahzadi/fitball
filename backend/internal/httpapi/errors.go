package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const (
	CodeValidationError = "VALIDATION_ERROR"
	CodeInvalidJSON     = "INVALID_JSON"
	CodeInternalError   = "INTERNAL_ERROR"

	maxJSONBodyBytes = 1 << 20
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type APIError struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

type ErrorEnvelope struct {
	Error APIError `json:"error"`
}

func WriteJSON(w http.ResponseWriter, status int, value any) error {
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return nil
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return fmt.Errorf("encode JSON response: %w", err)
	}
	return nil
}

func WriteError(w http.ResponseWriter, status int, code, message string, fields ...FieldError) {
	_ = WriteJSON(w, status, ErrorEnvelope{Error: APIError{
		Code:    code,
		Message: message,
		Fields:  fields,
	}})
}

func WriteInvalidJSON(w http.ResponseWriter, causes ...error) {
	for _, cause := range causes {
		var tooLarge *http.MaxBytesError
		if errors.As(cause, &tooLarge) {
			WriteError(w, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "Request body exceeds the 1 MiB limit.")
			return
		}
	}
	WriteError(w, http.StatusBadRequest, CodeInvalidJSON, "Request body must contain exactly one valid JSON value.")
}

func WriteInternalError(w http.ResponseWriter) {
	WriteError(w, http.StatusInternalServerError, CodeInternalError, "An unexpected error occurred.")
}

// DecodeJSON decodes one JSON value, rejects unknown object fields, and then
// requires EOF apart from JSON whitespace. Callers map every error to
// INVALID_JSON rather than exposing decoder details.
func DecodeJSON(r *http.Request, destination any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("decode JSON body: %w", err)
	}

	var extra any
	err := decoder.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return errors.New("request body contains multiple JSON values")
	}
	return fmt.Errorf("decode trailing JSON body: %w", err)
}
