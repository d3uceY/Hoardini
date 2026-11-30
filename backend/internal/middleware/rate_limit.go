package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
)

// RateLimit creates an isolated limiter. Prefixes keep unrelated route limits
// from sharing the same key when a shared Redis storage is configured.
func RateLimit(storage fiber.Storage, prefix string, maxRequests int, window time.Duration, next func(fiber.Ctx) bool) fiber.Handler {
	retryAfter := strconv.Itoa(max(1, int(window.Seconds())))
	return limiter.New(limiter.Config{
		Storage:    storage,
		Max:        maxRequests,
		Expiration: window,
		Next:       next,
		KeyGenerator: func(c fiber.Ctx) string {
			return prefix + ":" + c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			c.Set(fiber.HeaderRetryAfter, retryAfter)
			return apperror.TooManyRequests()
		},
	})
}

// RouteRateLimit is the common case for auth endpoints.
func RouteRateLimit(storage fiber.Storage, prefix string, max int, window time.Duration) fiber.Handler {
	return RateLimit(storage, prefix, max, window, nil)
}
