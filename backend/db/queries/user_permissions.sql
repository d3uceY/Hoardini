-- name: ListPermissionKeysForUser :many
SELECT p.key
FROM user_permissions up
JOIN permissions p ON p.id = up.permission_id
WHERE up.user_id = $1
ORDER BY p.key;

-- name: GrantUserPermission :execrows
INSERT INTO user_permissions (user_id, permission_id)
SELECT sqlc.arg(user_id), id FROM permissions WHERE key = sqlc.arg(permission_key)
ON CONFLICT (user_id, permission_id) DO NOTHING;

-- name: RevokeUserPermission :execrows
DELETE FROM user_permissions up
USING permissions p
WHERE up.permission_id = p.id
  AND up.user_id = sqlc.arg(user_id)
  AND p.key = sqlc.arg(permission_key);
