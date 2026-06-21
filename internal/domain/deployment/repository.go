package deployment

import "context"

// ListFilter narrows a listing. A zero-value field means "don't filter on this":
// an empty Service or Status is ignored, and a Limit of zero or less returns
// everything.
type ListFilter struct {
	Service string
	Status  Status
	Limit   int
}

// Repository is the persistence port for deployments. Infrastructure supplies
// the concrete implementation; the application layer only ever sees this
// interface, which keeps the domain free of storage concerns.
type Repository interface {
	// List returns deployments matching the filter, newest first.
	List(ctx context.Context, f ListFilter) ([]Deployment, error)

	// Get returns a single deployment by id, or ErrNotFound if there isn't one.
	Get(ctx context.Context, id string) (Deployment, error)
}
