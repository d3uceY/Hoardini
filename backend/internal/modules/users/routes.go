package users

import (
	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(
	router fiber.Router,
	handler *Handler,
	authMiddleware fiber.Handler,
	userReadMiddleware fiber.Handler,
	userDeleteMiddleware fiber.Handler,
) {
	group := router.Group("/users")
	group.Use(authMiddleware)

	group.Get("/me", handler.Me)
	group.Patch("/me", handler.UpdateMe)
	group.Get("/", userReadMiddleware, handler.List)
	group.Get("/:id", handler.Get)
	group.Delete("/:id", userDeleteMiddleware, handler.Delete)
}
