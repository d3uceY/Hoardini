package auth

import (
	"github.com/gofiber/fiber/v3"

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

func (h *Handler) Register(c fiber.Ctx) error {
	var req RegisterRequest
	if err := request.DecodeJSON(c, &req); err != nil {
		return err
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	result, err := h.service.Register(c.Context(), req)
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusCreated, result)
}

func (h *Handler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := request.DecodeJSON(c, &req); err != nil {
		return err
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	result, err := h.service.Login(c.Context(), req)
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, result)
}

func (h *Handler) Refresh(c fiber.Ctx) error {
	var req RefreshRequest
	if err := request.DecodeJSON(c, &req); err != nil {
		return err
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	result, err := h.service.Refresh(c.Context(), req)
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, result)
}

func (h *Handler) Logout(c fiber.Ctx) error {
	var req LogoutRequest
	if err := request.DecodeJSON(c, &req); err != nil {
		return err
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	if err := h.service.Logout(c.Context(), req); err != nil {
		return err
	}
	return response.NoContent(c)
}

func (h *Handler) ForgotPassword(c fiber.Ctx) error {
	var req ForgotPasswordRequest
	if err := request.DecodeJSON(c, &req); err != nil {
		return err
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	if err := h.service.ForgotPassword(c.Context(), req); err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusAccepted, MessageResponse{
		Message: "If an account exists for that email address, a password reset link has been sent",
	})
}

func (h *Handler) ResetPassword(c fiber.Ctx) error {
	var req ResetPasswordRequest
	if err := request.DecodeJSON(c, &req); err != nil {
		return err
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	if err := h.service.ResetPassword(c.Context(), req); err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, MessageResponse{Message: "Password updated"})
}

func (h *Handler) VerifyEmail(c fiber.Ctx) error {
	var req VerifyEmailRequest
	if err := request.DecodeJSON(c, &req); err != nil {
		return err
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	if err := h.service.VerifyEmail(c.Context(), req); err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, MessageResponse{Message: "Email verified"})
}

func (h *Handler) ResendVerification(c fiber.Ctx) error {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		return apperror.Unauthorized("Authentication is required")
	}
	if err := h.service.ResendVerification(c.Context(), principal.UserID.String()); err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusAccepted, MessageResponse{
		Message: "A new verification email has been sent",
	})
}

func (h *Handler) Me(c fiber.Ctx) error {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		return apperror.Unauthorized("Authentication is required")
	}
	account, err := h.service.Me(c.Context(), principal.UserID.String())
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, account)
}
