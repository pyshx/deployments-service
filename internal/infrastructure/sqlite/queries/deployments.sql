-- name: GetDeployment :one
SELECT id, service, status, duration, timestamp, commit_sha
FROM deployments
WHERE id = ?;

-- name: ListDeployments :many
-- The NULL guards let one query cover every filter combination: pass NULL to
-- skip a filter, or a value to apply it. limit <= 0 means "no limit".
SELECT id, service, status, duration, timestamp, commit_sha
FROM deployments
WHERE (sqlc.narg('service') IS NULL OR service = sqlc.narg('service'))
  AND (sqlc.narg('status') IS NULL OR status = sqlc.narg('status'))
ORDER BY timestamp DESC, id DESC
LIMIT CASE WHEN sqlc.arg('row_limit') <= 0 THEN -1 ELSE sqlc.arg('row_limit') END;

-- name: CountDeployments :one
SELECT COUNT(*) FROM deployments;

-- name: InsertDeployment :exec
INSERT INTO deployments (id, service, status, duration, timestamp, commit_sha)
VALUES (?, ?, ?, ?, ?, ?);
