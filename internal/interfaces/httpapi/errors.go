package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/pyshx/deployments-service/internal/domain/deployment"
)

// errorBody is the consistent envelope for every error response.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeJSON encodes v with the given status. If encoding fails the status line
// is already sent, so there's nothing to do but log it.
func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Error("encode response body", "error", err)
	}
}

// writeError sends an error envelope with the given status, code, and message.
func writeError(w http.ResponseWriter, logger *slog.Logger, status int, code, message string) {
	writeJSON(w, logger, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// writeDomainError maps an application/domain error to the right status code in
// one place, so handlers never hardcode 404 or 400. Anything unrecognised is a
// 500 and gets logged with its detail, while the client sees a generic message.
func writeDomainError(w http.ResponseWriter, logger *slog.Logger, err error) {
	switch {
	case errors.Is(err, deployment.ErrNotFound):
		writeError(w, logger, http.StatusNotFound, "not_found", "deployment not found")
	case errors.Is(err, deployment.ErrInvalidStatus):
		writeError(w, logger, http.StatusBadRequest, "invalid_status",
			"unknown status filter value")
	default:
		logger.Error("unhandled error serving request", "error", err)
		writeError(w, logger, http.StatusInternalServerError, "internal",
			"something went wrong on our end")
	}
}
