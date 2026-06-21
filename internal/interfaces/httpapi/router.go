package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/pyshx/deployments-service/internal/infrastructure/auth"
)

// NewRouter builds the HTTP handler for the service. The read endpoints sit
// behind the auth middleware; /healthz stays open so liveness probes don't need
// a token. Request logging wraps everything.
//
// It returns http.Handler so the rest of the app doesn't depend on it being a
// *ServeMux specifically.
func NewRouter(h *Handler, tokens *auth.TokenService, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	guard := requireAuth(tokens, logger)

	// Go 1.22+ pattern routing gives us method + path matching and a free 405
	// for the wrong method on a known path.
	mux.Handle("GET /deployments", guard(http.HandlerFunc(h.list)))
	mux.Handle("GET /deployments/{id}", guard(http.HandlerFunc(h.get)))
	mux.HandleFunc("GET /healthz", h.health)

	return logRequests(logger, mux)
}
