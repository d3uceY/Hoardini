package auth

import (
	"github.com/gofiber/fiber/v3"

	"github.com/d3uceY/Hoardini/backend/internal/config"
	"github.com/d3uceY/Hoardini/backend/internal/middleware"
)

func RegisterRoutes(
	router fiber.Router,
	handler *Handler,
	authMiddleware fiber.Handler,
	rateConfig config.RateLimitConfig,
	storage fiber.Storage,
) {
	group := router.Group("/auth")
	group.Use(middleware.NoStore)

	group.Post("/register",
		middleware.RouteRateLimit(storage, "auth:register", rateConfig.RegisterMax, rateConfig.Window),
		handler.Register,
	)
	group.Post("/login",
		middleware.RouteRateLimit(storage, "auth:login", rateConfig.LoginMax, rateConfig.Window),
		handler.Login,
	)
	group.Post("/refresh",
		middleware.RouteRateLimit(storage, "auth:refresh", rateConfig.VerificationMax, rateConfig.Window),
		handler.Refresh,
	)
	group.Post("/logout", handler.Logout)
	group.Post("/forgot-password",
		middleware.RouteRateLimit(storage, "auth:forgot", rateConfig.PasswordResetMax, rateConfig.Window),
		handler.ForgotPassword,
	)
	group.Post("/reset-password",
		middleware.RouteRateLimit(storage, "auth:reset", rateConfig.PasswordResetMax, rateConfig.Window),
		handler.ResetPassword,
	)
	group.Post("/verify-email",
		middleware.RouteRateLimit(storage, "auth:verify", rateConfig.VerificationMax, rateConfig.Window),
		handler.VerifyEmail,
	)

	group.Get("/me", authMiddleware, handler.Me)
	group.Post("/resend-verification",
		authMiddleware,
		middleware.RouteRateLimit(storage, "auth:resend", rateConfig.VerificationMax, rateConfig.Window),
		handler.ResendVerification,
	)
}
