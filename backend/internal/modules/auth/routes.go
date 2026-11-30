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
		middleware.RateLimit(storage, "auth:register", rateConfig.RegisterMax, rateConfig.Window, nil),
		handler.Register,
	)
	group.Post("/login",
		middleware.RateLimit(storage, "auth:login", rateConfig.LoginMax, rateConfig.Window, nil),
		handler.Login,
	)
	group.Post("/refresh",
		middleware.RateLimit(storage, "auth:refresh", rateConfig.VerificationMax, rateConfig.Window, nil),
		handler.Refresh,
	)
	group.Post("/logout", handler.Logout)
	group.Post("/forgot-password",
		middleware.RateLimit(storage, "auth:forgot", rateConfig.PasswordResetMax, rateConfig.Window, nil),
		handler.ForgotPassword,
	)
	group.Post("/reset-password",
		middleware.RateLimit(storage, "auth:reset", rateConfig.PasswordResetMax, rateConfig.Window, nil),
		handler.ResetPassword,
	)
	group.Post("/verify-email",
		middleware.RateLimit(storage, "auth:verify", rateConfig.VerificationMax, rateConfig.Window, nil),
		handler.VerifyEmail,
	)

	group.Get("/me", authMiddleware, handler.Me)
	group.Post("/resend-verification",
		authMiddleware,
		middleware.RateLimit(storage, "auth:resend", rateConfig.VerificationMax, rateConfig.Window, nil),
		handler.ResendVerification,
	)
}
