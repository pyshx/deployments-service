// Package application holds the use cases. It orchestrates the domain and the
// repository port, validates input, and is the only layer the HTTP handlers talk
// to. It has no idea HTTP or SQL exist.
package application

import (
	"context"

	"github.com/pyshx/deployments-service/internal/domain/deployment"
)

// DeploymentService exposes the read operations the API needs.
type DeploymentService struct {
	repo deployment.Repository
}

// NewDeploymentService wires the service to a repository.
func NewDeploymentService(repo deployment.Repository) *DeploymentService {
	return &DeploymentService{repo: repo}
}

// ListInput is the raw, unvalidated request to list deployments. Status comes in
// as a plain string because it originates from a query parameter; we validate it
// here rather than trusting the caller.
type ListInput struct {
	Service string
	Status  string
	Limit   int
}

// List validates the input and returns the matching deployments. A non-empty but
// unrecognised Status is rejected with deployment.ErrInvalidStatus.
func (s *DeploymentService) List(ctx context.Context, in ListInput) ([]deployment.Deployment, error) {
	var status deployment.Status
	if in.Status != "" {
		status = deployment.Status(in.Status)
		if !status.Valid() {
			return nil, deployment.ErrInvalidStatus
		}
	}

	return s.repo.List(ctx, deployment.ListFilter{
		Service: in.Service,
		Status:  status,
		Limit:   in.Limit,
	})
}

// Get returns one deployment by id. A blank id can never match, so we treat it
// as not found instead of hitting the database.
func (s *DeploymentService) Get(ctx context.Context, id string) (deployment.Deployment, error) {
	if id == "" {
		return deployment.Deployment{}, deployment.ErrNotFound
	}
	return s.repo.Get(ctx, id)
}
