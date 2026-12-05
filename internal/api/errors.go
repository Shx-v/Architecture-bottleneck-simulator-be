package api

import (
	"encoding/json"
	"net/http"

	"archsim/internal/architecture"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

// statusForValidationError maps an architecture.ValidationError's Kind to
// the HTTP status code the API contract promises: 400 for malformed input,
// 422 for a well-formed but semantically invalid graph. Any other error is
// treated as malformed input.
func statusForValidationError(err error) int {
	if ve, ok := err.(*architecture.ValidationError); ok && ve.Kind == architecture.ErrInvalidGraph {
		return http.StatusUnprocessableEntity
	}
	return http.StatusBadRequest
}
