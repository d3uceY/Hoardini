package middleware

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authz"
)

const permissionsLocal = "authn.permissions"

// PermissionResolver resolves the permissions a user actually holds: their role's
// grants plus any per-user extras. authz.Resolver provides the production
// implementation.
type PermissionResolver interface {
	Effective(ctx context.Context, userID uuid.UUID, role string) (authz.PermissionSet, error)
}

// PermissionsFrom returns the permission set the guard resolved for this request,
// so handlers can inspect further keys without another lookup.
func PermissionsFrom(c fiber.Ctx) (authz.PermissionSet, bool) {
	set, ok := c.Locals(permissionsLocal).(authz.PermissionSet)
	return set, ok
}

// RequirePermission allows the request when the caller holds at least one of the
// listed permissions, counting both role grants and per-user extras. It is "any
// of", so a route can list the permissions that each mean the same thing for it.
// Run it after AuthRequired.
func RequirePermission(resolver PermissionResolver, permissions ...string) fiber.Handler {
	if resolver == nil {
		panic("middleware: RequirePermission needs a permission resolver")
	}
	if len(permissions) == 0 {
		panic("middleware: RequirePermission needs at least one permission")
	}
	for _, permission := range permissions {
		if !authz.IsValid(permission) {
			panic("middleware: unknown permission: " + permission)
		}
	}
	return func(c fiber.Ctx) error {
		principal, ok := PrincipalFrom(c)
		if !ok {
			return apperror.Unauthorized("Authentication is required")
		}
		granted, err := resolver.Effective(c.Context(), principal.UserID, principal.Role)
		if err != nil {
			return apperror.Internal(err)
		}
		c.Locals(permissionsLocal, granted)
		for _, permission := range permissions {
			if granted.Has(permission) {
				return c.Next()
			}
		}
		return apperror.Forbidden("You do not have permission to perform this action")
	}
}

// RequireAccess is the mixed guard: each rule is either a role name or a
// permission key, and the request is allowed when the caller's role is one of the
// listed roles or the caller holds one of the listed permissions. Use it when a
// route is legitimately open to a role that the permission catalogue does not
// describe.
func RequireAccess(resolver PermissionResolver, rules ...string) fiber.Handler {
	if resolver == nil {
		panic("middleware: RequireAccess needs a permission resolver")
	}
	if len(rules) == 0 {
		panic("middleware: RequireAccess needs at least one role or permission")
	}
	roles := make(map[string]struct{}, len(rules))
	permissions := make([]string, 0, len(rules))
	for _, rule := range rules {
		switch {
		case authn.ValidRole(rule):
			roles[rule] = struct{}{}
		case authz.IsValid(rule):
			permissions = append(permissions, rule)
		default:
			panic("middleware: unknown role or permission: " + rule)
		}
	}
	return func(c fiber.Ctx) error {
		principal, ok := PrincipalFrom(c)
		if !ok {
			return apperror.Unauthorized("Authentication is required")
		}
		if _, allowed := roles[principal.Role]; allowed {
			return c.Next()
		}
		if len(permissions) > 0 {
			granted, err := resolver.Effective(c.Context(), principal.UserID, principal.Role)
			if err != nil {
				return apperror.Internal(err)
			}
			c.Locals(permissionsLocal, granted)
			for _, permission := range permissions {
				if granted.Has(permission) {
					return c.Next()
				}
			}
		}
		return apperror.Forbidden("You do not have permission to perform this action")
	}
}

// DenyRole blocks the listed roles outright, for the rare route that must be
// closed to a role even though its permissions would otherwise open it.
func DenyRole(roles ...string) fiber.Handler {
	if len(roles) == 0 {
		panic("middleware: DenyRole needs at least one role")
	}
	denied := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		if !authn.ValidRole(role) {
			panic("middleware: unknown role: " + role)
		}
		denied[role] = struct{}{}
	}
	return func(c fiber.Ctx) error {
		principal, ok := PrincipalFrom(c)
		if !ok {
			return apperror.Unauthorized("Authentication is required")
		}
		if _, blocked := denied[principal.Role]; blocked {
			return apperror.Forbidden("Your role is not allowed to access this resource")
		}
		return c.Next()
	}
}
