// Package deployment is the domain core. It models deployment events and the
// rules around them, and knows nothing about HTTP, SQL, or how it gets wired up.
package deployment

import "time"

// Status is where a deployment sits in its lifecycle. It's a typed string so the
// edges of the system can validate input and reject values we don't recognise.
type Status string

const (
	StatusQueued     Status = "queued"
	StatusRunning    Status = "running"
	StatusSucceeded  Status = "succeeded"
	StatusFailed     Status = "failed"
	StatusRolledBack Status = "rolled_back"
	StatusCanceled   Status = "canceled"
)

// Valid reports whether s is one of the statuses we understand.
func (s Status) Valid() bool {
	switch s {
	case StatusQueued, StatusRunning, StatusSucceeded,
		StatusFailed, StatusRolledBack, StatusCanceled:
		return true
	default:
		return false
	}
}

// Deployment is a single deploy of a service at a point in time.
type Deployment struct {
	ID        string
	Service   string
	Status    Status
	Duration  int // wall-clock seconds the deploy took
	Timestamp time.Time
	CommitSHA string
}
