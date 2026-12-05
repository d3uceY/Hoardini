-- name: CreateUser :one
INSERT INTO users (name, email, password_hash, role, site_id)
VALUES (sqlc.arg(name), LOWER(sqlc.arg(email)), sqlc.arg(password_hash), sqlc.arg(role), sqlc.arg(site_id))
RETURNING id, site_id, name, email, password_hash, role, email_verified_at, created_at, updated_at;

-- name: GetUserByID :one
SELECT id, site_id, name, email, password_hash, role, email_verified_at, created_at, updated_at
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, site_id, name, email, password_hash, role, email_verified_at, created_at, updated_at
FROM users
WHERE LOWER(email) = LOWER(sqlc.arg(email));

-- name: ListUsers :many
SELECT id, site_id, name, email, password_hash, role, email_verified_at, created_at, updated_at
FROM users
ORDER BY created_at DESC, id DESC
LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: UpdateUser :one
UPDATE users
SET name = $2
WHERE id = $1
RETURNING id, site_id, name, email, password_hash, role, email_verified_at, created_at, updated_at;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2
WHERE id = $1;

-- name: MarkEmailVerified :exec
UPDATE users
SET email_verified_at = COALESCE(email_verified_at, NOW())
WHERE id = $1;

-- name: DeleteUser :execrows
DELETE FROM users
WHERE id = $1;
