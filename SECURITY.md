# Security policy

## Reporting a vulnerability

Please report security issues privately rather than opening a public issue. Email
the maintainers with a description, reproduction steps, and the impact you see.
We'll acknowledge within a few business days and keep you posted on the fix.

Don't run automated scanners or load tests against shared environments without
prior agreement.

## How auth works

- Every `/deployments` endpoint requires a valid HS256 JWT in the
  `Authorization: Bearer <token>` header. `/healthz` is intentionally open for
  liveness probes.
- Tokens are signed and verified with the `JWT_SECRET`. Verification rejects any
  algorithm other than HS256 and checks the issuer and expiry.

## Secrets

- `JWT_SECRET` is the only secret. It comes from the environment (`.env` locally,
  real env vars in deployment). `.env` is git-ignored and must never be committed.
- The value in `.env.example` is a placeholder for local use only. Generate a
  strong secret for anything else: `openssl rand -hex 32`.
- Rotating the secret invalidates all existing tokens, which is the intended way
  to revoke access.

## Handling deployment data

The seed data is fictional. If you point this at real deployment records, treat
service names, commit SHAs, and timestamps as internal information and restrict
who can read the API accordingly.

## Dependencies

Keep modules current and run `go vet ./...` as part of any change. `govulncheck
./...` is a good extra gate before releasing.
