package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"deployments/internal/infrastructure/sqlite/db"
)

// seedRow is one canned deployment event. Timestamps are RFC3339 text, matching
// how the column is stored.
type seedRow struct {
	id        string
	service   string
	status    string
	duration  int64
	timestamp string
	commitSHA string
}

// Seed loads the sample data set the first time the service starts against an
// empty database. If anything is already there it does nothing and returns 0, so
// restarts don't pile up duplicates. The return value is the number of rows
// inserted.
func Seed(ctx context.Context, pool *sql.DB) (int, error) {
	queries := db.New(pool)

	existing, err := queries.CountDeployments(ctx)
	if err != nil {
		return 0, fmt.Errorf("count deployments: %w", err)
	}
	if existing > 0 {
		return 0, nil
	}

	tx, err := pool.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	txQueries := queries.WithTx(tx)
	for _, row := range seedData {
		err := txQueries.InsertDeployment(ctx, db.InsertDeploymentParams{
			ID:        row.id,
			Service:   row.service,
			Status:    row.status,
			Duration:  row.duration,
			Timestamp: row.timestamp,
			CommitSha: row.commitSHA,
		})
		if err != nil {
			return 0, fmt.Errorf("insert seed %s: %w", row.id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(seedData), nil
}

// seedData covers six services and all six statuses, spread across roughly three
// months so listing and time-ordering have something interesting to show.
var seedData = []seedRow{
	// billing-api
	{"deploy_1001", "billing-api", "succeeded", 184, "2025-03-04T09:12:00Z", "a1b2c3d"},
	{"deploy_1002", "billing-api", "failed", 320, "2025-03-19T14:32:00Z", "b2c3d4e"},
	{"deploy_1003", "billing-api", "succeeded", 167, "2025-04-02T11:05:00Z", "c3d4e5f"},
	{"deploy_1004", "billing-api", "rolled_back", 402, "2025-04-21T16:48:00Z", "d4e5f60"},
	{"deploy_1005", "billing-api", "succeeded", 159, "2025-05-09T08:21:00Z", "e5f6071"},
	{"deploy_1006", "billing-api", "running", 0, "2025-06-18T13:55:00Z", "f607182"},

	// auth-service
	{"deploy_2001", "auth-service", "succeeded", 96, "2025-03-07T10:40:00Z", "11a22b3"},
	{"deploy_2002", "auth-service", "canceled", 41, "2025-03-25T19:03:00Z", "22b33c4"},
	{"deploy_2003", "auth-service", "succeeded", 102, "2025-04-12T07:58:00Z", "33c44d5"},
	{"deploy_2004", "auth-service", "failed", 270, "2025-05-01T22:14:00Z", "44d55e6"},
	{"deploy_2005", "auth-service", "succeeded", 88, "2025-05-23T12:30:00Z", "55e66f7"},
	{"deploy_2006", "auth-service", "queued", 0, "2025-06-20T06:11:00Z", "66f7708"},

	// web-frontend
	{"deploy_3001", "web-frontend", "succeeded", 213, "2025-03-11T15:25:00Z", "77a88b9"},
	{"deploy_3002", "web-frontend", "succeeded", 198, "2025-03-29T09:47:00Z", "88b99c0"},
	{"deploy_3003", "web-frontend", "failed", 145, "2025-04-15T18:02:00Z", "99c00d1"},
	{"deploy_3004", "web-frontend", "rolled_back", 356, "2025-05-06T11:39:00Z", "00d11e2"},
	{"deploy_3005", "web-frontend", "succeeded", 221, "2025-05-28T14:18:00Z", "11e22f3"},
	{"deploy_3006", "web-frontend", "running", 0, "2025-06-19T17:44:00Z", "22f3304"},

	// notifications-worker
	{"deploy_4001", "notifications-worker", "succeeded", 64, "2025-03-14T08:09:00Z", "33a44b5"},
	{"deploy_4002", "notifications-worker", "failed", 512, "2025-04-03T23:51:00Z", "44b55c6"},
	{"deploy_4003", "notifications-worker", "succeeded", 71, "2025-04-24T10:27:00Z", "55c66d7"},
	{"deploy_4004", "notifications-worker", "canceled", 33, "2025-05-13T13:06:00Z", "66d77e8"},
	{"deploy_4005", "notifications-worker", "succeeded", 69, "2025-06-02T09:33:00Z", "77e88f9"},
	{"deploy_4006", "notifications-worker", "queued", 0, "2025-06-21T05:02:00Z", "88f9900"},

	// search-indexer
	{"deploy_5001", "search-indexer", "succeeded", 640, "2025-03-17T12:48:00Z", "99a00b1"},
	{"deploy_5002", "search-indexer", "running", 0, "2025-04-08T20:19:00Z", "00b11c2"},
	{"deploy_5003", "search-indexer", "failed", 781, "2025-04-27T03:41:00Z", "11c22d3"},
	{"deploy_5004", "search-indexer", "succeeded", 588, "2025-05-16T16:55:00Z", "22d33e4"},
	{"deploy_5005", "search-indexer", "succeeded", 612, "2025-06-05T11:12:00Z", "33e44f5"},
	{"deploy_5006", "search-indexer", "rolled_back", 905, "2025-06-17T22:37:00Z", "44f5506"},

	// payments-gateway
	{"deploy_6001", "payments-gateway", "succeeded", 142, "2025-03-21T07:24:00Z", "55a66b7"},
	{"deploy_6002", "payments-gateway", "failed", 298, "2025-04-10T14:09:00Z", "66b77c8"},
	{"deploy_6003", "payments-gateway", "succeeded", 137, "2025-04-30T19:36:00Z", "77c88d9"},
	{"deploy_6004", "payments-gateway", "canceled", 52, "2025-05-20T08:50:00Z", "88d99e0"},
	{"deploy_6005", "payments-gateway", "succeeded", 151, "2025-06-09T10:44:00Z", "99e00f1"},
	{"deploy_6006", "payments-gateway", "queued", 0, "2025-06-20T21:28:00Z", "00f1102"},
}
