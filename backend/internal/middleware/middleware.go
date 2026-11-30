// Package middleware contains cross-cutting HTTP concerns shared by modules.
package middleware

import (
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"github.com/d3uceY/Hoardini/backend/internal/config"
	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
)

// Register installs application-wide middleware. Order matters: request IDs are
// assigned before logging and recovery so every log line can be correlated.
func Register(app *fiber.App, cfg config.Config, logger *slog.Logger, storage fiber.Storage) {
	app.Use(requestid.New())
	app.Use(RequestLogger(logger))
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		PanicHandler: func(_ fiber.Ctx, recovered any) error {
			return apperror.Internal(fmt.Errorf("panic: %v", recovered))
		},
		StackTraceHandler: func(c fiber.Ctx, recovered any) {
			logger.ErrorContext(c.Context(), "panic recovered",
				"request_id", requestid.FromContext(c),
				"panic", recovered,
			)
		},
	}))
	app.Use(SecurityHeaders(cfg.App.Env == "production"))
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORS.AllowedOrigins,
		AllowMethods: []string{
			fiber.MethodGet, fiber.MethodHead, fiber.MethodPost,
			fiber.MethodPut, fiber.MethodPatch, fiber.MethodDelete, fiber.MethodOptions,
		},
		AllowHeaders: []string{
			fiber.HeaderOrigin, fiber.HeaderContentType, fiber.HeaderAccept,
			fiber.HeaderAuthorization, fiber.HeaderXRequestID,
		},
		ExposeHeaders: []string{
			fiber.HeaderXRequestID, "X-RateLimit-Limit", "X-RateLimit-Remaining",
			"X-RateLimit-Reset", fiber.HeaderRetryAfter,
		},
		MaxAge: cfg.CORS.MaxAge,
	}))
	app.Use(RateLimit(storage, "global", cfg.RateLimit.Max, cfg.RateLimit.Window, func(c fiber.Ctx) bool {
		path := c.Path()
		return path == "/health" || path == "/ready"
	}))
}
