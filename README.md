# Hoardini

Hoardini is organized as a modular monolith with an independently deployable Go API.
The backend foundation is in [`backend/`](backend/README.md).

## Backend

- Go 1.26, Fiber v3, PostgreSQL, pgx v5, sqlc, Goose
- Feature modules for auth and users, layered route → handler → service → repository
- JWT access tokens with rotating opaque refresh tokens
- Environment-driven configuration, structured logs, graceful shutdown
- Standard-library tests, including a PostgreSQL integration test

Start here: [backend/README.md](backend/README.md)

## Frontend

The `frontend/` React + TypeScript application can be added beside `backend/` and point
at `http://localhost:8080/api/v1`. The API is CORS-allowlisted by origin and deploys
separately.
