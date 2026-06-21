package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/pyshx/deployments-service/internal/application"
)

// Handler serves the deployment endpoints. It holds the application service and
// a logger, and keeps no other state.
type Handler struct {
	service *application.DeploymentService
	logger  *slog.Logger
}

// NewHandler builds a Handler.
func NewHandler(service *application.DeploymentService, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// list handles GET /deployments, with optional service, status, and limit query
// parameters. Unknown parameters are ignored.
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	limit, err := parseLimit(query.Get("limit"))
	if err != nil {
		writeError(w, h.logger, http.StatusBadRequest, "invalid_limit",
			"limit must be a non-negative integer")
		return
	}

	results, err := h.service.List(r.Context(), application.ListInput{
		Service: query.Get("service"),
		Status:  query.Get("status"),
		Limit:   limit,
	})
	if err != nil {
		writeDomainError(w, h.logger, err)
		return
	}

	items := make([]deploymentDTO, 0, len(results))
	for _, d := range results {
		items = append(items, newDeploymentDTO(d))
	}
	writeJSON(w, h.logger, http.StatusOK, listResponse{Data: items, Count: len(items)})
}

// get handles GET /deployments/{id}.
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	d, err := h.service.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, h.logger, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, itemResponse{Data: newDeploymentDTO(d)})
}

// health is the unauthenticated liveness probe.
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.logger, http.StatusOK, map[string]string{"status": "ok"})
}

// parseLimit reads the limit parameter. Empty means "no limit" (zero); anything
// that isn't a non-negative integer is an error the caller turns into a 400.
func parseLimit(raw string) (int, error) {
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, errors.New("invalid limit")
	}
	return n, nil
}
