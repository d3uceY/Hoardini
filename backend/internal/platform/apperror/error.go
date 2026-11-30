// Package apperror defines the API's transport-safe error type and maps
// infrastructure errors to deliberate HTTP responses.
package apperror

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"github.com/d3uceY/Hoardini/backend/internal/platform/response"
)

var (
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("resource already exists")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrInvalidInput = errors.New("invalid input")
)

// Error is an error that carries a safe public message and HTTP status.
type Error struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func Wrap(err error, status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message, Err: err}
}

func Validation(fields map[string]string) *Error {
	return &Error{
		Status:  http.StatusBadRequest,
		Code:    "VALIDATION_FAILED",
		Message: "Request validation failed",
		Fields:  fields,
	}
}

func BadRequest(message string) *Error {
	return New(http.StatusBadRequest, "BAD_REQUEST", message)
}

func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, "UNAUTHORIZED", message)
}

func Forbidden(message string) *Error {
	return New(http.StatusForbidden, "FORBIDDEN", message)
}

func NotFound(message string) *Error {
	return New(http.StatusNotFound, "NOT_FOUND", message)
}

func Conflict(message string) *Error {
	return New(http.StatusConflict, "CONFLICT", message)
}

func TooManyRequests() *Error {
	return New(http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests; please retry later")
}

func Internal(err error) *Error {
	return Wrap(err, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
}

func ServiceUnavailable(message string) *Error {
	return New(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", message)
}

// StatusOf returns the status the error will produce without logging it.
func StatusOf(err error) int {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr.Status
	}
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return fiberErr.Code
	}
	return http.StatusInternalServerError
}

// Handler is installed on the Fiber app. It logs server-side details and only
// exposes deliberate, safe messages to clients.
func Handler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		var appErr *Error
		if errors.As(err, &appErr) {
			if appErr.Status >= http.StatusInternalServerError {
				logger.ErrorContext(c.Context(), "request failed",
					"request_id", requestid.FromContext(c),
					"method", c.Method(),
					"path", c.Path(),
					"error", appErr.Error(),
				)
			}
			return response.Error(c, appErr.Status, appErr.Code, appErr.Message, appErr.Fields)
		}

		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			message := http.StatusText(fiberErr.Code)
			code := "HTTP_ERROR"
			switch fiberErr.Code {
			case http.StatusNotFound:
				code = "NOT_FOUND"
				message = "The requested resource was not found"
			case http.StatusMethodNotAllowed:
				code = "METHOD_NOT_ALLOWED"
				message = "The request method is not allowed for this resource"
			case http.StatusRequestEntityTooLarge:
				code = "PAYLOAD_TOO_LARGE"
				message = "The request body is too large"
			}
			return response.Error(c, fiberErr.Code, code, message, nil)
		}

		logger.ErrorContext(c.Context(), "unhandled request error",
			"request_id", requestid.FromContext(c),
			"method", c.Method(),
			"path", c.Path(),
			"error", err,
		)
		return response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred", nil)
	}
}
