-- name: ListPermissions :many
SELECT id, key, label, description, domain, created_at
FROM permissions
ORDER BY domain, key;

-- name: ListPermissionsForRole :many
SELECT p.id, p.key, p.label, p.description, p.domain, p.created_at
FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
JOIN roles r ON r.id = rp.role_id
WHERE r.name = sqlc.arg(role_name)
ORDER BY p.domain, p.key;
