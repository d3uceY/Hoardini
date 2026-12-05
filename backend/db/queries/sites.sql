-- name: CreateSite :one
INSERT INTO sites (organization_id, name)
VALUES (sqlc.arg(organization_id), sqlc.arg(name))
RETURNING id, name, created_at, updated_at, organization_id;

-- name: GetSiteByID :one
SELECT id, name, created_at, updated_at, organization_id
FROM sites
WHERE id = sqlc.arg(id);

-- name: ListSites :many
SELECT id, name, created_at, updated_at, organization_id
FROM sites
ORDER BY created_at DESC, id DESC
LIMIT $1 OFFSET $2;

-- name: ListSitesByOrganization :many
SELECT id, name, created_at, updated_at, organization_id
FROM sites
WHERE organization_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2 OFFSET $3;

-- name: GetSiteSettings :one
SELECT site_id, currency, timezone, low_stock_threshold, created_at, updated_at
FROM site_settings
WHERE site_id = sqlc.arg(site_id);

-- name: UpdateSiteSettings :one
UPDATE site_settings
SET currency = sqlc.arg(currency),
    timezone = sqlc.arg(timezone),
    low_stock_threshold = sqlc.arg(low_stock_threshold)
WHERE site_id = sqlc.arg(site_id)
RETURNING site_id, currency, timezone, low_stock_threshold, created_at, updated_at;
