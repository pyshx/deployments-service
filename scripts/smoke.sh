#!/usr/bin/env bash
# Local end-to-end smoke test: build, boot, exercise every endpoint, tear down.
set -euo pipefail
cd "$(dirname "$0")/.."

rm -f data/deployments.db data/deployments.db-shm data/deployments.db-wal
go build -o /tmp/deployments-server ./cmd/server

/tmp/deployments-server >/tmp/deployments-server.log 2>&1 &
SERVER_PID=$!
trap 'kill "$SERVER_PID" 2>/dev/null || true' EXIT

# Wait for the server to answer the open health endpoint.
for _ in $(seq 1 50); do
  if curl -fsS http://localhost:8080/healthz >/dev/null 2>&1; then break; fi
  sleep 0.1
done

TOKEN=$(go run ./cmd/token)
AUTH="Authorization: Bearer $TOKEN"
BASE=http://localhost:8080

echo "== health (no auth) =="
curl -fsS -o /dev/null -w "status=%{http_code}\n" "$BASE/healthz"

echo "== list without token (expect 401) =="
curl -sS -o /dev/null -w "status=%{http_code}\n" "$BASE/deployments"

echo "== list all (count) =="
curl -fsS -H "$AUTH" "$BASE/deployments" | python3 -c 'import sys,json; d=json.load(sys.stdin); print("count=", d["count"]); print("first=", d["data"][0]["id"], d["data"][0]["timestamp"])'

echo "== filter service=billing-api status=failed =="
curl -fsS -H "$AUTH" "$BASE/deployments?service=billing-api&status=failed" | python3 -c 'import sys,json; d=json.load(sys.stdin); print("count=", d["count"]); [print(" ", x["id"], x["service"], x["status"]) for x in d["data"]]'

echo "== limit=3 =="
curl -fsS -H "$AUTH" "$BASE/deployments?limit=3" | python3 -c 'import sys,json; print("count=", json.load(sys.stdin)["count"])'

echo "== invalid status (expect 400) =="
curl -sS -o /tmp/body -w "status=%{http_code} " "$BASE/deployments?status=nope" -H "$AUTH"; cat /tmp/body; echo

echo "== get one =="
curl -fsS -H "$AUTH" "$BASE/deployments/deploy_1002" | python3 -c 'import sys,json; print(json.dumps(json.load(sys.stdin), indent=2))'

echo "== get missing (expect 404) =="
curl -sS -o /tmp/body -w "status=%{http_code} " "$BASE/deployments/nope" -H "$AUTH"; cat /tmp/body; echo

echo "== bad method POST /deployments (expect 405) =="
curl -sS -o /dev/null -w "status=%{http_code}\n" -X POST "$BASE/deployments" -H "$AUTH"

echo "ALL DONE"
