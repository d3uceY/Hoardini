<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/hoardini-mark-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/hoardini-mark.svg">
  <img src="assets/hoardini-mark.svg" alt="Hoardini" width="96">
</picture>

# Hoardini

Hoardini is a stock management system.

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

The `frontend/` app is built with Vite, React, TypeScript, the React Compiler, and
Tailwind CSS v4. It lives beside `backend/` and will use the API at
`http://localhost:8080/api/v1`. The API is CORS-allowlisted by origin and deploys
separately.

```bash
cd frontend
npm install
npm run dev
```

Useful commands: `npm run build`, `npm run lint`, and `npm run preview`.
