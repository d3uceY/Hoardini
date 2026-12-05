-- name: CreateOrganization :one
INSERT INTO organizations (name)
VALUES (sqlc.arg(name))
RETURNING id, name, created_at, updated_at;

-- name: GetOrganizationByID :one
SELECT id, name, created_at, updated_at
FROM organizations
WHERE id = sqlc.arg(id);
