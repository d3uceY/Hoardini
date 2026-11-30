# Hoardini API

A modular-monolith Go backend built with Fiber v3, PostgreSQL, pgx, sqlc, and Goose.
The repository is laid out for a React/TypeScript frontend in a sibling `frontend/`
directory; the API deploys independently.

## What is included

- Layered feature modules: routes, handlers, services, repositories, models, DTOs.
- Fiber v3 with request IDs, structured `slog` access logs, panic recovery,
  security headers, CORS, body limits, and rate limiting.
- PostgreSQL via `pgxpool`, with SQL migrations and generated, type-safe queries.
- Email/password authentication with short-lived JWT access tokens, rotating opaque
  refresh tokens, email verification, and password reset.
- Role-aware authorization (`user`, `admin`) and ownership checks.
- Validated environment configuration that fails fast on malformed or unsafe values.
- Graceful shutdown, health/readiness probes, and optional Redis-backed rate limiting.
- Test suite written with the Go standard library's `testing` package only. No testify.

## Layout

```
backend/
├── cmd/api/main.go                 # process entry point and graceful shutdown
├── internal/
│   ├── app/                        # composition root and route table
│   ├── config/                     # environment loading + validation
│   ├── database/
│   │   ├── postgres.go             # pgxpool connection
│   │   └── generated/              # sqlc output (committed)
│   ├── middleware/                 # auth, CORS, logging, rate limiting, security
│   ├── modules/
│   │   ├── auth/                   # register/login/refresh/reset/verification
│   │   └── users/                  # profiles, admin listing, deletion
│   ├── platform/                   # apperror, authn, mailer, password, request,
│   │                               # response, validator
│   └── shared/                     # reserved for cross-module domain utilities
├── db/
│   ├── migrations/                 # Goose migrations
│   └── queries/                    # SQL consumed by sqlc
├── docs/openapi.yaml               # API contract
├── tests/integration/              # PostgreSQL-backed end-to-end test
├── compose.yaml                    # local PostgreSQL + Redis
├── Dockerfile
└── Makefile
```

A request flows **route → handler → service → repository → PostgreSQL**. Handlers
only deal with HTTP and validation. Services do not import Fiber. Repositories do not
know about HTTP. The composition root constructs every dependency once.

## Quick start

Prerequisites: Go 1.26+, PostgreSQL 14+, and optionally Docker, sqlc, and Goose.

```bash
cd backend

# Start local infrastructure (PostgreSQL is exposed on 5433, not 5432).
docker compose up -d

# A local .env is already present and ignored by Git. To recreate it:
cp .env.example .env
# Replace JWT_SECRET with: openssl rand -base64 48

# Put tools installed by "go install" on PATH (bash; adjust for your shell).
export PATH="$(go env GOPATH)/bin:$PATH"

# One-time tooling and schema setup.
make tools
make migrate-up

# Run the API.
make dev
```

If `make` is not installed, run the commands directly:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
go install github.com/pressly/goose/v3/cmd/goose@latest

goose -dir db/migrations postgres "$DATABASE_URL" up
go run ./cmd/api
```

Then check:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

The API listens on `http://localhost:8080`. Versioned endpoints are under
`/api/v1`. In development, verification and reset links are printed to the structured
log instead of being emailed.

### First admin

Registration always creates a `user`. Promote a trusted account deliberately:

```sql
UPDATE users SET role = 'admin' WHERE email = 'you@example.com';
```

The role is carried in newly issued access tokens, so sign in again after changing it.

## API

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| GET | `/health` | public | Liveness (does not touch dependencies) |
| GET | `/ready` | public | Readiness (pings PostgreSQL) |
| POST | `/api/v1/auth/register` | public, 5/min | Create account, start session, queue verification email |
| POST | `/api/v1/auth/login` | public, 5/min | Email/password login |
| POST | `/api/v1/auth/refresh` | public, 5/min | Rotate refresh token |
| POST | `/api/v1/auth/logout` | public | Revoke a refresh token (idempotent) |
| POST | `/api/v1/auth/forgot-password` | public, 3/min | Queue reset email; never discloses account existence |
| POST | `/api/v1/auth/reset-password` | public, 3/min | Change password and revoke all refresh tokens |
| POST | `/api/v1/auth/verify-email` | public, 5/min | Consume a single-use verification token |
| GET | `/api/v1/auth/me` | bearer | Current auth account |
| POST | `/api/v1/auth/resend-verification` | bearer, 5/min | Replace and resend verification token |
| GET | `/api/v1/users` | admin | Paginated user list |
| GET | `/api/v1/users/me` | bearer | Current profile |
| PATCH | `/api/v1/users/me` | bearer | Update own display name |
| GET | `/api/v1/users/{id}` | self or admin | Read a profile |
| DELETE | `/api/v1/users/{id}` | admin | Delete a user and their tokens |

The complete contract, including schemas and error responses, is in
[`docs/openapi.yaml`](docs/openapi.yaml).

### Response envelope

```json
{
  "success": true,
  "data": { "id": "...", "name": "Ada" }
}
```

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Request validation failed",
    "fields": { "email": "email must be a valid email address" }
  }
}
```

Internal SQL errors, stack traces, and secrets are never returned to clients.

## Authentication model

- Access tokens are HS256 JWTs with a 15-minute default lifetime (`sub`, `role`,
  `typ=access`, `iss`, `iat`, `exp`, `jti`).
- Refresh tokens are 256-bit random opaque values. Only SHA-256 hashes are stored.
  Refreshing atomically revokes the old token (rotation), so replay fails.
- Email verification and password reset tokens are opaque, single-use, expiring, and
  stored only as hashes. Re-issuing a token deletes the user's previous unused token.
- Passwords are bcrypt-hashed with a configurable cost (12 by default). The API accepts
  12–72 bytes, matching bcrypt's limit.
- Password reset revokes every active refresh token for the account.
- Logout revokes the presented refresh token. A still-valid access token remains usable
  until its short expiry (15 minutes by default); this is the usual stateless-JWT
  tradeoff. For immediate access revocation, add a token deny-list or a per-user token
  version check.
- Tokens are returned in JSON and sent as `Authorization: Bearer ...`; cookies are not
  used, so CSRF is not applicable to this API. Do not put tokens in URLs or logs.
- Email verification is exposed and tracked but login is not blocked on it by default.
  Add an `email_verified_at IS NOT NULL` check in the auth service if your product
  requires verified-only access.

## Configuration

All settings are environment variables; see [`.env.example`](.env.example). `config.Load`
returns an error for missing secrets, malformed durations, invalid ports/URLs, unsafe
production CORS, invalid proxy entries, or a production deployment configured to log
emails instead of sending them.

Notes:

- `DATABASE_URL` is required.
- `JWT_SECRET` must be at least 32 characters.
- `REDIS_URL` is optional. When set, all rate limiters share Redis storage, which is
  required for consistent limits across multiple API instances. Without it, Fiber's
  in-memory limiter applies per process.
- Set `TRUSTED_PROXIES` to the exact proxy IPs/CIDRs that terminate TLS. This enables
  trusted `X-Forwarded-For` handling and IP validation for rate limiting. Never trust
  arbitrary forwarded headers.
- `MAIL_DRIVER=log` is rejected in production. Configure `MAIL_DRIVER=smtp` plus
  `SMTP_HOST`, `SMTP_PORT`, `MAIL_FROM`, and credentials. SMTP uses STARTTLS when the
  server advertises it; `SMTP_TLS=true` requires it.
- `APP_FRONTEND_URL` is the base for verification and password-reset links.

## Database workflow

The schema is migration-first:

```bash
make migrate-create name=add_projects
# edit db/migrations/<version>_add_projects.sql
make migrate-up
make sqlc
```

- Migrations use Goose annotations. Wrap PL/pgSQL functions in
  `-- +goose StatementBegin` / `-- +goose StatementEnd`.
- Queries live in `db/queries/`; `sqlc.yaml` generates
  `internal/database/generated/`. Generated files are committed so builds do not
  require sqlc.
- The initial migration enables `pgcrypto` for `gen_random_uuid()`, creates a
  case-insensitive unique index on email, token tables with cascade deletes, and an
  `updated_at` trigger.

## Tests

```bash
# Unit/service/middleware tests; integration test skips without a database URL.
go test ./...

# Race detector and static checks.
go test -race ./...
go vet ./...
```

Integration tests require a disposable database with the migrations applied:

```bash
export TEST_DATABASE_URL='postgres://user:pass@localhost:5432/hoardini_test?sslmode=disable'
go test ./tests/integration -count=1 -v
```

The test truncates `users` (and cascaded token rows) first. Never point it at a database
whose data you care about. The integration test covers health/readiness, registration,
duplicate email, validation, login, bearer auth, ownership, role enforcement, refresh
rotation/replay, logout, admin listing, and deletion.

Tests use only `testing`, `net/http/httptest`, and Fiber's `app.Test`; there is no
testify dependency. The CI workflow in
[`../.github/workflows/backend-ci.yml`](../.github/workflows/backend-ci.yml) verifies
sqlc output, applies migrations to PostgreSQL 18, vets, runs the race detector, runs the
integration test, and builds the binary.

## Docker and deployment

Build the API image:

```bash
docker build -t hoardini-api:local .
```

The image is a static binary on distroless. The process reads environment variables and
expects migrations to be applied as a separate deployment step (for example, a CI job
running `goose -dir db/migrations postgres "$DATABASE_URL" up`). Do not run migrations
from every API replica at startup.

Production checklist:

1. Use a random 32+ character `JWT_SECRET` from a secret manager.
2. Use managed PostgreSQL with TLS; tune `DB_MAX_CONNS` to the database limit.
3. Set `REDIS_URL` so rate limits are shared by all replicas.
4. Set `TRUSTED_PROXIES` to the actual load balancer addresses.
5. Restrict `CORS_ALLOWED_ORIGINS` to exact production origins (wildcards are rejected).
6. Configure SMTP and a verified sender; never use `MAIL_DRIVER=log` in production.
7. Terminate TLS at the proxy and forward `X-Forwarded-Proto`.
8. Run migrations in CI/CD before rolling out the new image.
9. Monitor `/health`, `/ready`, 5xx rates, and rate-limit responses.
10. Add database backups, retention, and alerting.

## Deliberate scope

This is a foundation, not every product feature. It intentionally avoids an ORM,
microservices, and interfaces for every struct. The next modules (`projects`,
`notifications`, etc.) follow the same route/handler/service/repository shape and are
registered in [`internal/app/routes.go`](internal/app/routes.go).

Useful next steps: audit logging for privileged actions, refresh-token family
compromise detection, email-change flows, OpenAPI request validation tests, and a
production migration job.
