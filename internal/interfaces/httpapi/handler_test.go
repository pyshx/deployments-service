package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/pyshx/deployments-service/internal/application"
	"github.com/pyshx/deployments-service/internal/infrastructure/auth"
	"github.com/pyshx/deployments-service/internal/infrastructure/sqlite"
	"github.com/pyshx/deployments-service/internal/interfaces/httpapi"
)

const testSecret = "test-secret"

// newTestStack builds the full read path against a fresh, seeded SQLite database
// in a temp dir, so the handler tests exercise real queries end to end.
func newTestStack(t *testing.T) (http.Handler, string) {
	t.Helper()

	pool, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	ctx := context.Background()
	if err := sqlite.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := sqlite.Seed(ctx, pool); err != nil {
		t.Fatalf("seed: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	tokens := auth.NewTokenService(testSecret)
	service := application.NewDeploymentService(sqlite.NewRepository(pool))
	router := httpapi.NewRouter(httpapi.NewHandler(service, logger), tokens, logger)

	token, err := tokens.Issue("test", time.Hour)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	return router, token
}

func do(t *testing.T, h http.Handler, method, target, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestList_RequiresAuth(t *testing.T) {
	router, _ := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/deployments", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	assertErrorCode(t, rec.Body.Bytes(), "unauthorized")
}

func TestList_ReturnsAllSeeded(t *testing.T) {
	router, token := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/deployments", token)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body struct {
		Data  []map[string]any `json:"data"`
		Count int              `json:"count"`
	}
	decode(t, rec.Body.Bytes(), &body)

	// Assert behaviour, not an exact fixture size: the envelope count matches the
	// rows returned, and the whole seeded set comes back (well past the brief's
	// minimum of 30). This stays green when seed data grows.
	if body.Count != len(body.Data) {
		t.Fatalf("count %d does not match returned rows %d", body.Count, len(body.Data))
	}
	if body.Count < 30 {
		t.Fatalf("expected the full seed set (>= 30), got %d", body.Count)
	}
	// Newest first: the first item should sort at or after the last by timestamp.
	if len(body.Data) >= 2 {
		first := body.Data[0]["timestamp"].(string)
		last := body.Data[len(body.Data)-1]["timestamp"].(string)
		if first < last {
			t.Fatalf("results not newest-first: first %s < last %s", first, last)
		}
	}
}

func TestList_FiltersByServiceAndStatus(t *testing.T) {
	router, token := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/deployments?service=billing-api&status=failed", token)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body struct {
		Data  []map[string]any `json:"data"`
		Count int              `json:"count"`
	}
	decode(t, rec.Body.Bytes(), &body)

	if body.Count == 0 {
		t.Fatal("expected at least one billing-api/failed deployment")
	}
	for _, d := range body.Data {
		if d["service"] != "billing-api" || d["status"] != "failed" {
			t.Fatalf("filter leaked a row: %+v", d)
		}
	}
}

func TestList_RespectsLimit(t *testing.T) {
	router, token := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/deployments?limit=5", token)

	var body struct {
		Count int `json:"count"`
	}
	decode(t, rec.Body.Bytes(), &body)
	if body.Count != 5 {
		t.Fatalf("count = %d, want 5", body.Count)
	}
}

func TestList_InvalidStatusIs400(t *testing.T) {
	router, token := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/deployments?status=nonsense", token)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	assertErrorCode(t, rec.Body.Bytes(), "invalid_status")
}

func TestList_InvalidLimitIs400(t *testing.T) {
	router, token := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/deployments?limit=-3", token)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	assertErrorCode(t, rec.Body.Bytes(), "invalid_limit")
}

func TestGet_ReturnsOne(t *testing.T) {
	router, token := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/deployments/deploy_1002", token)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body struct {
		Data map[string]any `json:"data"`
	}
	decode(t, rec.Body.Bytes(), &body)
	if body.Data["id"] != "deploy_1002" {
		t.Fatalf("id = %v, want deploy_1002", body.Data["id"])
	}
	if body.Data["commit_sha"] != "b2c3d4e" {
		t.Fatalf("commit_sha = %v, want b2c3d4e", body.Data["commit_sha"])
	}
}

func TestGet_UnknownIDIs404(t *testing.T) {
	router, token := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/deployments/deploy_does_not_exist", token)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	assertErrorCode(t, rec.Body.Bytes(), "not_found")
}

func TestGet_RequiresAuth(t *testing.T) {
	router, _ := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/deployments/deploy_1002", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestHealth_IsOpen(t *testing.T) {
	router, _ := newTestStack(t)

	rec := do(t, router, http.MethodGet, "/healthz", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func decode(t *testing.T, raw []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("decode body %q: %v", raw, err)
	}
}

func assertErrorCode(t *testing.T, raw []byte, want string) {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	decode(t, raw, &body)
	if body.Error.Code != want {
		t.Fatalf("error code = %q, want %q", body.Error.Code, want)
	}
}
