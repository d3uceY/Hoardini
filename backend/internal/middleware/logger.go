package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
)

func RequestLogger(logger *slog.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		started := time.Now()
		err := c.Next()

		status := c.Response().StatusCode()
		if err != nil {
			status = apperror.StatusOf(err)
		}
		attrs := []any{
			"request_id", requestid.FromContext(c),
			"method", c.Method(),
			"path", c.Path(),
			"status", status,
			"latency_ms", time.Since(started).Milliseconds(),
			"ip", c.IP(),
			"bytes", len(c.Response().Body()),
		}
		switch {
		case status >= fiber.StatusInternalServerError:
			logger.ErrorContext(c.Context(), "http request", attrs...)
		case status >= fiber.StatusBadRequest:
			logger.WarnContext(c.Context(), "http request", attrs...)
		default:
			logger.InfoContext(c.Context(), "http request", attrs...)
		}
		return err
	}
}
