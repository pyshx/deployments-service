package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pyshx/deployments-service/internal/infrastructure/sqlite/db"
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

// seedData covers nine services and every status, spread across about eight
// months (January–August 2025) so listing, filtering, and time-ordering all have
// something interesting to show.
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

	// More history for the services above — earlier deploys from the start of the
	// year and a few from mid-summer, so the window isn't just spring.
	{"deploy_1007", "billing-api", "queued", 0, "2025-01-15T08:30:00Z", "7a1b2c0"},
	{"deploy_1008", "billing-api", "succeeded", 176, "2025-07-08T10:15:00Z", "7a1b2c1"},
	{"deploy_2007", "auth-service", "succeeded", 91, "2025-02-03T09:20:00Z", "7b2c3d0"},
	{"deploy_2008", "auth-service", "rolled_back", 188, "2025-07-19T14:05:00Z", "7b2c3d1"},
	{"deploy_3007", "web-frontend", "canceled", 47, "2025-01-28T16:40:00Z", "7c3d4e0"},
	{"deploy_3008", "web-frontend", "succeeded", 205, "2025-08-02T11:50:00Z", "7c3d4e1"},
	{"deploy_4007", "notifications-worker", "succeeded", 58, "2025-02-17T07:25:00Z", "7d4e5f0"},
	{"deploy_4008", "notifications-worker", "failed", 433, "2025-07-30T22:10:00Z", "7d4e5f1"},
	{"deploy_5007", "search-indexer", "succeeded", 705, "2025-01-09T03:55:00Z", "7e5f600"},
	{"deploy_5008", "search-indexer", "queued", 0, "2025-08-14T20:30:00Z", "7e5f601"},
	{"deploy_6007", "payments-gateway", "failed", 312, "2025-02-25T13:15:00Z", "7f6a700"},
	{"deploy_6008", "payments-gateway", "succeeded", 129, "2025-07-22T08:45:00Z", "7f6a701"},

	// api-gateway
	{"deploy_7001", "api-gateway", "succeeded", 121, "2025-01-12T10:00:00Z", "a70b001"},
	{"deploy_7002", "api-gateway", "failed", 254, "2025-02-08T15:30:00Z", "a70b002"},
	{"deploy_7003", "api-gateway", "succeeded", 118, "2025-03-15T09:45:00Z", "a70b003"},
	{"deploy_7004", "api-gateway", "rolled_back", 377, "2025-04-19T18:20:00Z", "a70b004"},
	{"deploy_7005", "api-gateway", "succeeded", 134, "2025-05-21T12:10:00Z", "a70b005"},
	{"deploy_7006", "api-gateway", "canceled", 39, "2025-06-11T07:35:00Z", "a70b006"},
	{"deploy_7007", "api-gateway", "running", 0, "2025-07-16T14:50:00Z", "a70b007"},
	{"deploy_7008", "api-gateway", "succeeded", 127, "2025-08-09T11:25:00Z", "a70b008"},

	// data-pipeline
	{"deploy_8001", "data-pipeline", "succeeded", 842, "2025-01-20T02:30:00Z", "b80c001"},
	{"deploy_8002", "data-pipeline", "failed", 1203, "2025-02-14T23:15:00Z", "b80c002"},
	{"deploy_8003", "data-pipeline", "succeeded", 778, "2025-03-23T04:40:00Z", "b80c003"},
	{"deploy_8004", "data-pipeline", "succeeded", 805, "2025-04-26T05:55:00Z", "b80c004"},
	{"deploy_8005", "data-pipeline", "rolled_back", 1450, "2025-05-30T21:05:00Z", "b80c005"},
	{"deploy_8006", "data-pipeline", "running", 0, "2025-06-14T19:20:00Z", "b80c006"},
	{"deploy_8007", "data-pipeline", "queued", 0, "2025-07-25T16:00:00Z", "b80c007"},
	{"deploy_8008", "data-pipeline", "succeeded", 769, "2025-08-18T03:10:00Z", "b80c008"},

	// ml-inference
	{"deploy_9001", "ml-inference", "succeeded", 268, "2025-01-26T11:40:00Z", "c90d001"},
	{"deploy_9002", "ml-inference", "canceled", 55, "2025-02-22T17:50:00Z", "c90d002"},
	{"deploy_9003", "ml-inference", "failed", 396, "2025-03-28T08:05:00Z", "c90d003"},
	{"deploy_9004", "ml-inference", "succeeded", 241, "2025-04-30T13:35:00Z", "c90d004"},
	{"deploy_9005", "ml-inference", "succeeded", 259, "2025-05-27T10:25:00Z", "c90d005"},
	{"deploy_9006", "ml-inference", "rolled_back", 482, "2025-06-13T15:15:00Z", "c90d006"},
	{"deploy_9007", "ml-inference", "running", 0, "2025-07-11T09:00:00Z", "c90d007"},
	{"deploy_9008", "ml-inference", "succeeded", 233, "2025-08-21T12:40:00Z", "c90d008"},
}
