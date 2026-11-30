package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
)

const principalLocal = "authn.principal"

// AuthRequired validates a Bearer access token and stores the authenticated
// principal in the request locals.
func AuthRequired(manager *authn.Manager) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get(fiber.HeaderAuthorization)
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			return apperror.Unauthorized("A valid Bearer access token is required")
		}
		principal, err := manager.Parse(parts[1])
		if err != nil {
			return apperror.Unauthorized("The access token is invalid or has expired")
		}
		c.Locals(principalLocal, principal)
		return c.Next()
	}
}

func PrincipalFrom(c fiber.Ctx) (authn.Principal, bool) {
	principal, ok := c.Locals(principalLocal).(authn.Principal)
	return principal, ok
}

func RequireRole(roles ...string) fiber.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(c fiber.Ctx) error {
		principal, ok := PrincipalFrom(c)
		if !ok {
			return apperror.Unauthorized("Authentication is required")
		}
		if _, ok := allowed[principal.Role]; !ok {
			return apperror.Forbidden("You do not have permission to perform this action")
		}
		return c.Next()
	}
}
