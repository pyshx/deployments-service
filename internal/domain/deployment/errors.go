package deployment

import "errors"

// Domain errors. Callers match on these with errors.Is rather than inspecting
// strings, and the HTTP layer turns them into status codes in one place.
var (
	// ErrNotFound means no deployment exists for the given id.
	ErrNotFound = errors.New("deployment not found")

	// ErrInvalidStatus means a caller asked to filter by a status that isn't a
	// real lifecycle state.
	ErrInvalidStatus = errors.New("invalid deployment status")
)
