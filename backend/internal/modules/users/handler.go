package users

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/d3uceY/Hoardini/backend/internal/middleware"
	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/request"
	"github.com/d3uceY/Hoardini/backend/internal/platform/response"
	"github.com/d3uceY/Hoardini/backend/internal/platform/validator"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c fiber.Ctx) error {
	page, err := queryInt(c, "page", 1, 1, 1_000_000)
	if err != nil {
		return err
	}
	limit, err := queryInt(c, "limit", 20, 1, 100)
	if err != nil {
		return err
	}

	users, meta, err := h.service.List(c.Context(), page, limit)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(response.Envelope{Success: true, Data: users, Meta: meta})
}

func (h *Handler) Get(c fiber.Ctx) error {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		return apperror.Unauthorized("Authentication is required")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperror.BadRequest("User ID must be a valid UUID")
	}
	user, err := h.service.Get(c.Context(), id, principal.UserID, principal.Role)
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, user)
}

func (h *Handler) UpdateMe(c fiber.Ctx) error {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		return apperror.Unauthorized("Authentication is required")
	}

	var req UpdateUserRequest
	if err := request.DecodeJSON(c, &req); err != nil {
		return err
	}
	if err := validator.Struct(req); err != nil {
		return err
	}

	user, err := h.service.UpdateProfile(c.Context(), principal.UserID, req)
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, user)
}

func (h *Handler) Me(c fiber.Ctx) error {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		return apperror.Unauthorized("Authentication is required")
	}
	user, err := h.service.Get(c.Context(), principal.UserID, principal.UserID, principal.Role)
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, user)
}

func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperror.BadRequest("User ID must be a valid UUID")
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return err
	}
	return response.NoContent(c)
}

func queryInt(c fiber.Ctx, key string, fallback, minimum, maximum int) (int, error) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minimum || value > maximum {
		return 0, apperror.Validation(map[string]string{
			key: key + " must be an integer between " + strconv.Itoa(minimum) + " and " + strconv.Itoa(maximum),
		})
	}
	return value, nil
}
