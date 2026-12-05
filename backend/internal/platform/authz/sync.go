package authz

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Sync makes the database match this package: roles and the permission catalogue
// are upserted, permission rows whose keys no longer exist are removed, and each
// role's grants are replaced with its DefaultRoles. It runs on boot, so a
// permission or grant change takes effect on restart.
func Sync(ctx context.Context, db *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		for _, role := range Roles {
			if _, err := tx.Exec(ctx, `
				INSERT INTO roles (name, description)
				VALUES ($1, $2)
				ON CONFLICT (name) DO UPDATE SET description = EXCLUDED.description
			`, role.Name, role.Description); err != nil {
				return fmt.Errorf("upsert role %q: %w", role.Name, err)
			}
		}

		keys := make([]string, 0, len(definitions))
		for _, permission := range definitions {
			keys = append(keys, permission.Key)
			if _, err := tx.Exec(ctx, `
				INSERT INTO permissions (key, label, description, domain)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (key) DO UPDATE
				SET label = EXCLUDED.label,
				    description = EXCLUDED.description,
				    domain = EXCLUDED.domain
			`, permission.Key, permission.Label, permission.Description, permission.Domain); err != nil {
				return fmt.Errorf("upsert permission %q: %w", permission.Key, err)
			}
		}

		if _, err := tx.Exec(ctx,
			`DELETE FROM permissions WHERE NOT (key = ANY($1::text[]))`, keys); err != nil {
			return fmt.Errorf("remove retired permissions: %w", err)
		}

		for _, role := range Roles {
			var roleID int32
			if err := tx.QueryRow(ctx, `SELECT id FROM roles WHERE name = $1`, role.Name).Scan(&roleID); err != nil {
				return fmt.Errorf("load role %q: %w", role.Name, err)
			}
			granted := PermissionsForRole(role.Name)
			if _, err := tx.Exec(ctx, `
				DELETE FROM role_permissions
				WHERE role_id = $1
				  AND permission_id NOT IN (SELECT id FROM permissions WHERE key = ANY($2::text[]))
			`, roleID, granted); err != nil {
				return fmt.Errorf("revoke stale grants for %q: %w", role.Name, err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO role_permissions (role_id, permission_id)
				SELECT $1, id FROM permissions WHERE key = ANY($2::text[])
				ON CONFLICT (role_id, permission_id) DO NOTHING
			`, roleID, granted); err != nil {
				return fmt.Errorf("grant permissions for %q: %w", role.Name, err)
			}
		}
		return nil
	})
}
