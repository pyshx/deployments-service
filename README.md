# Deployments service

A small Go service that stores deployment events and serves them over a read-only
HTTP API. It's built as a clean foundation: Domain-Driven layering, dependency
injection with [fx](https://github.com/uber-go/fx), SQLite through
[sqlc](https://sqlc.dev), versioned migrations with [Atlas](https://atlasgo.io),
and JWT-protected endpoints.

## Requirements

- **Go 1.25+** — that's all you need to run it.
- Optional, for development only: [`sqlc`](https://docs.sqlc.dev/en/latest/overview/install.html)
  (regenerate query code), [`atlas`](https://atlasgo.io/getting-started#installation)
  (author migrations), [`air`](https://github.com/air-verse/air) (live reload),
  and Docker.

## Quickstart (under 2 minutes)

```bash
git clone https://github.com/pyshx/deployments-service.git
cd deployments-service
cp .env.example .env       # local config; the dev JWT secret is already filled in
make run                   # builds, migrates, seeds, and serves on :8080
```

On first boot it creates the SQLite database, applies migrations, and seeds the
sample data (72 deployments across nine services). You'll see `http server
listening addr=:8080`.

In a second terminal, mint a token and call the API:

```bash
export TOKEN=$(make token)
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/deployments
```

That's it. `make smoke` runs the same flow end to end if you'd rather not do it by
hand.

## Authentication

Every `/deployments` endpoint requires a JWT in the `Authorization` header;
`/healthz` is open. `make token` prints a token signed with the `JWT_SECRET` from
your `.env`:

```bash
make token                      # default subject, 24h expiry
go run ./cmd/token -sub ci -ttl 1h
```

Calls without a valid token get a `401`.

## API

| Method & path | Description | Auth |
| --- | --- | --- |
| `GET /deployments` | List deployments, newest first | required |
| `GET /deployments/{id}` | Fetch one deployment | required |
| `GET /healthz` | Liveness check | open |

### `GET /deployments`

Query parameters (all optional):

| Param | Meaning |
| --- | --- |
| `service` | Only this service, e.g. `billing-api` |
| `status` | Only this status: `queued`, `running`, `succeeded`, `failed`, `rolled_back`, `canceled` |
| `limit` | Cap the number of results (non-negative integer) |

```bash
# everything
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/deployments

# failed billing-api deploys
curl -s -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/deployments?service=billing-api&status=failed"

# five most recent
curl -s -H "Authorization: Bearer $TOKEN" "http://localhost:8080/deployments?limit=5"
```

Response:

```json
{
  "data": [
    {
      "id": "deploy_1002",
      "service": "billing-api",
      "status": "failed",
      "duration": 320,
      "timestamp": "2025-03-19T14:32:00Z",
      "commit_sha": "b2c3d4e"
    }
  ],
  "count": 1
}
```

### `GET /deployments/{id}`

```bash
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/deployments/deploy_1002
```

```json
{
  "data": {
    "id": "deploy_1002",
    "service": "billing-api",
    "status": "failed",
    "duration": 320,
    "timestamp": "2025-03-19T14:32:00Z",
    "commit_sha": "b2c3d4e"
  }
}
```

### Status codes & errors

| Code | When |
| --- | --- |
| `200` | Success |
| `400` | Unknown `status` value or a negative `limit` |
| `401` | Missing or invalid token on a protected route |
| `404` | No deployment with that id |
| `405` | Wrong method on a known path |
| `500` | Unexpected server error (logged; generic message returned) |

Errors share one envelope:

```json
{ "error": { "code": "not_found", "message": "deployment not found" } }
```

## Configuration

All settings come from the environment (with `.env` loaded for convenience). Real
environment variables override the file.

| Variable | Default | Purpose |
| --- | --- | --- |
| `HTTP_ADDR` | `:8080` | Address the server binds to |
| `DB_PATH` | `data/deployments.db` | SQLite file location |
| `JWT_SECRET` | _(required)_ | HS256 signing secret |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |

## Project layout

```
cmd/server                 entry point (fx app)
cmd/token                  dev JWT generator
internal/
  domain/deployment        entity, Status value object, Repository port, errors
  application              use cases + validation
  infrastructure/
    sqlite                 connection, migrator, seeder, repository, sqlc output
    auth                   JWT issue/verify
    config                 env-based config
  interfaces/httpapi       handlers, router, envelopes, error mapping, middleware
  app                      fx wiring + lifecycle
migrations                 Atlas-managed versioned migrations (embedded)
```

The layering is Domain-Driven: dependencies point inward and the domain has no
knowledge of HTTP, SQL, or fx. See [`AGENTS.md`](AGENTS.md) for the full tour.

## Database & migrations

`internal/infrastructure/sqlite/schema.sql` is the source of truth, shared by
both tools:

```bash
make sqlc                      # regenerate query code after editing schema/queries
make migrate-new name=add_x    # author a versioned migration with Atlas
make migrate-lint              # check the latest migration
make migrate-status            # inspect applied vs pending
```

The app embeds the `migrations/` files and applies any pending ones on startup,
so running the service never requires the Atlas binary.

## Development

```bash
make dev      # live reload (needs air)
make test     # unit + handler tests against an in-memory database
make smoke    # build, boot, hit every endpoint, tear down
```

## Docker

```bash
make docker-up     # build the image and run with a persistent volume
make docker-down
```

The image is a multi-stage build to a distroless base; the pure-Go SQLite driver
means no CGO and a static binary.

## License

See repository terms.
