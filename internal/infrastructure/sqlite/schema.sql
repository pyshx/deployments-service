-- Desired database state. This file is the source of truth: sqlc reads it to
-- generate query code, and Atlas diffs against it to produce versioned
-- migrations. Keep it plain SQL so both tools stay happy.

CREATE TABLE deployments (
    id         TEXT    NOT NULL PRIMARY KEY,
    service    TEXT    NOT NULL,
    status     TEXT    NOT NULL,
    duration   INTEGER NOT NULL,
    timestamp  TEXT    NOT NULL,
    commit_sha TEXT    NOT NULL
);

-- We almost always list by service and/or status, ordered by time, so index the
-- columns that show up in the WHERE and ORDER BY clauses.
CREATE INDEX idx_deployments_service ON deployments (service);
CREATE INDEX idx_deployments_status ON deployments (status);
CREATE INDEX idx_deployments_timestamp ON deployments (timestamp);
