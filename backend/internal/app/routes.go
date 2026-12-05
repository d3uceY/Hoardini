package app

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/d3uceY/Hoardini/backend/internal/config"
	"github.com/d3uceY/Hoardini/backend/internal/modules/auth"
	"github.com/d3uceY/Hoardini/backend/internal/modules/users"
	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/response"
)

type routeDependencies struct {
	authHandler  *auth.Handler
	usersHandler *users.Handler
	authRequired fiber.Handler
	userRead     fiber.Handler
	userDelete   fiber.Handler
	rateLimit    config.RateLimitConfig
	storage      fiber.Storage
	dbPing       func(context.Context) error
}

func registerRoutes(app *fiber.App, deps routeDependencies) {
	app.Get("/health", func(c fiber.Ctx) error {
		return response.JSON(c, fiber.StatusOK, fiber.Map{"status": "ok"})
	})
	app.Get("/ready", func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if err := deps.dbPing(ctx); err != nil {
			return apperror.ServiceUnavailable("Dependencies are not ready")
		}
		return response.JSON(c, fiber.StatusOK, fiber.Map{"status": "ready"})
	})

	api := app.Group("/api/v1")
	auth.RegisterRoutes(api, deps.authHandler, deps.authRequired, deps.rateLimit, deps.storage)
	users.RegisterRoutes(api, deps.usersHandler, deps.authRequired, deps.userRead, deps.userDelete)
}
