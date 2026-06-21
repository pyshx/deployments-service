// Package httpapi is the inbound HTTP adapter: it translates requests into
// application calls and domain results into JSON. It's named httpapi rather than
// http so it doesn't shadow the standard library's net/http where both are used.
package httpapi

import (
	"time"

	"github.com/pyshx/deployments-service/internal/domain/deployment"
)

// deploymentDTO is the JSON representation of a deployment. It matches the shape
// in the brief: snake_case fields and an RFC3339 timestamp.
type deploymentDTO struct {
	ID        string `json:"id"`
	Service   string `json:"service"`
	Status    string `json:"status"`
	Duration  int    `json:"duration"`
	Timestamp string `json:"timestamp"`
	CommitSHA string `json:"commit_sha"`
}

func newDeploymentDTO(d deployment.Deployment) deploymentDTO {
	return deploymentDTO{
		ID:        d.ID,
		Service:   d.Service,
		Status:    string(d.Status),
		Duration:  d.Duration,
		Timestamp: d.Timestamp.UTC().Format(time.RFC3339),
		CommitSHA: d.CommitSHA,
	}
}

// listResponse wraps a collection so the top level is always an object, never a
// bare array. count is the number of items returned after filtering.
type listResponse struct {
	Data  []deploymentDTO `json:"data"`
	Count int             `json:"count"`
}

// itemResponse wraps a single resource in the same data envelope.
type itemResponse struct {
	Data deploymentDTO `json:"data"`
}
