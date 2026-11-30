package request

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
)

type payload struct {
	Name string `json:"name"`
}

func decodeTestApp() *fiber.App {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	app := fiber.New(fiber.Config{ErrorHandler: apperror.Handler(logger)})
	app.Post("/decode", func(c fiber.Ctx) error {
		var value payload
		if err := DecodeJSON(c, &value); err != nil {
			return err
		}
		return c.SendString(value.Name)
	})
	return app
}

func post(t *testing.T, app *fiber.App, contentType, body string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/decode", strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := app.Test(req, fiber.TestConfig{Timeout: 5e9})
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

func TestDecodeJSONAcceptsValidBody(t *testing.T) {
	if status := post(t, decodeTestApp(), "application/json", `{"name":"Ada"}`); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
}

func TestDecodeJSONRejectsWrongContentType(t *testing.T) {
	if status := post(t, decodeTestApp(), "text/plain", `{"name":"Ada"}`); status != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d", status)
	}
}

func TestDecodeJSONRejectsUnknownFields(t *testing.T) {
	if status := post(t, decodeTestApp(), "application/json", `{"name":"Ada","admin":true}`); status != http.StatusBadRequest {
		t.Fatalf("status = %d", status)
	}
}

func TestDecodeJSONRejectsMultipleValues(t *testing.T) {
	if status := post(t, decodeTestApp(), "application/json", `{"name":"Ada"}{"name":"Grace"}`); status != http.StatusBadRequest {
		t.Fatalf("status = %d", status)
	}
}

func TestDecodeJSONRejectsEmptyBody(t *testing.T) {
	if status := post(t, decodeTestApp(), "application/json", "   "); status != http.StatusBadRequest {
		t.Fatalf("status = %d", status)
	}
}
