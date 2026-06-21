# Agent & contributor guide

Conventions and a map of the codebase for anyone — human or AI — working in this
repo. Keep it current when the structure or workflow changes.

## What this is

A small read-only HTTP service over deployment events. SQLite for storage, sqlc
for typed queries, Atlas for migrations, fx for dependency injection, JWT for
auth. The point is a clean, well-layered foundation, not feature breadth.

## Layout (Domain-Driven Design)

Dependencies point inward. The domain knows nothing about HTTP, SQL, or fx.

| Path | Layer | Responsibility |
| --- | --- | --- |
| `internal/domain/deployment` | Domain | Entity, `Status` value object, `Repository` port, domain errors. No imports outside the standard library. |
| `internal/application` | Application | Use cases (`List`, `Get`), input validation. Depends only on the domain. |
| `internal/infrastructure/sqlite` | Infrastructure | Connection, embedded migrator, seeder, and the `Repository` implementation over sqlc code. |
| `internal/infrastructure/auth` | Infrastructure | JWT issuing and verification. |
| `internal/infrastructure/config` | Infrastructure | Typed config loaded from the environment. |
| `internal/interfaces/httpapi` | Interface | Handlers, router, response envelopes, error-to-status mapping, middleware. |
| `internal/app` | Composition root | The fx module that wires everything and manages lifecycles. |
| `cmd/server` | Entry point | Runs the service. |
| `cmd/token` | Entry point | Mints a dev JWT. |

Adding a feature usually means touching a layer at a time, outward from the
domain. Don't let an inner layer import an outer one.

## Database workflow

`internal/infrastructure/sqlite/schema.sql` is the source of truth. It feeds both
tools:

- **sqlc** reads it (plus `queries/`) to generate `db/`. Re-run `make sqlc` after
  changing the schema or queries.
- **Atlas** diffs it to author versioned migrations under `migrations/`. Run
  `make migrate-new name=<change>` to generate one, `make migrate-lint` to check
  it.

At runtime the app applies the embedded migration files itself (tracked in a
`schema_migrations` table) so booting never needs the Atlas binary. Atlas is the
authoring and validation tool, not the runtime applier — don't `atlas migrate
apply` against a database the running app also manages, or the two trackers will
disagree.

## Common tasks

Run `make help` for the full list. The ones you'll reach for:

- `make run` — start the server (migrates and seeds on first boot)
- `make dev` — live reload via air
- `make test` — run the suite
- `make token` — print a JWT for calling the API
- `make smoke` — boot and exercise every endpoint

## Code style

- Match the surrounding code; keep packages small and single-purpose.
- Comments explain *why*, in a plain, human voice. Skip comments that just restate
  the code, and avoid filler or marketing tone.
- Handle errors close to where they happen; wrap with context (`fmt.Errorf("...:
  %w", err)`). Map errors to HTTP status codes only in `httpapi/errors.go`.
- Every change keeps `go build ./...`, `go vet ./...`, and `go test ./...` green.

## Commits

- Write commit messages in a plain, human voice — what changed and why, no
  generated-sounding filler.
- Do not add `Co-Authored-By` trailers.
