package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/pyshx/deployments-service/internal/domain/deployment"
	"github.com/pyshx/deployments-service/internal/infrastructure/sqlite/db"
)

// Repository is the SQLite-backed implementation of deployment.Repository. It
// translates between domain types and the sqlc-generated row types.
type Repository struct {
	queries *db.Queries
}

// NewRepository builds a repository over an open connection pool.
func NewRepository(pool *sql.DB) *Repository {
	return &Repository{queries: db.New(pool)}
}

// Fail the build if we ever drift from the port we're meant to implement.
var _ deployment.Repository = (*Repository)(nil)

// List returns deployments matching the filter, newest first. Empty filter
// fields are passed through as NULL so the query ignores them.
func (r *Repository) List(ctx context.Context, f deployment.ListFilter) ([]deployment.Deployment, error) {
	params := db.ListDeploymentsParams{RowLimit: int64(f.Limit)}
	if f.Service != "" {
		params.Service = f.Service
	}
	if f.Status != "" {
		params.Status = string(f.Status)
	}

	rows, err := r.queries.ListDeployments(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list deployments: %w", err)
	}

	out := make([]deployment.Deployment, 0, len(rows))
	for _, row := range rows {
		d, err := toDomain(row)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// Get returns a single deployment, mapping a missing row to the domain's
// ErrNotFound so callers don't have to know about sql.ErrNoRows.
func (r *Repository) Get(ctx context.Context, id string) (deployment.Deployment, error) {
	row, err := r.queries.GetDeployment(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return deployment.Deployment{}, deployment.ErrNotFound
	}
	if err != nil {
		return deployment.Deployment{}, fmt.Errorf("get deployment %q: %w", id, err)
	}
	return toDomain(row)
}

// toDomain converts a stored row into a domain entity. Timestamps live in the
// database as RFC3339 text, so we parse them back into time.Time here.
func toDomain(row db.Deployment) (deployment.Deployment, error) {
	ts, err := time.Parse(time.RFC3339, row.Timestamp)
	if err != nil {
		return deployment.Deployment{}, fmt.Errorf("parse timestamp for %q: %w", row.ID, err)
	}
	return deployment.Deployment{
		ID:        row.ID,
		Service:   row.Service,
		Status:    deployment.Status(row.Status),
		Duration:  int(row.Duration),
		Timestamp: ts,
		CommitSHA: row.CommitSha,
	}, nil
}
