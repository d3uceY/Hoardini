package apperror

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func testApp() *fiber.App {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	app := fiber.New(fiber.Config{ErrorHandler: Handler(logger)})
	app.Get("/missing", func(fiber.Ctx) error { return NotFound("User not found") })
	app.Get("/validation", func(fiber.Ctx) error {
		return Validation(map[string]string{"email": "email is required"})
	})
	app.Get("/boom", func(fiber.Ctx) error { return errors.New("database password is secret") })
	return app
}

func doRequest(t *testing.T, app *fiber.App, path string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	res, err := app.Test(req, fiber.TestConfig{Timeout: 5e9})
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer res.Body.Close()
	body := new(strings.Builder)
	if _, err := io.Copy(body, res.Body); err != nil {
		t.Fatalf("read body: %v", err)
	}
	return res, body.String()
}

func TestHandlerMapsApplicationErrors(t *testing.T) {
	app := testApp()
	res, body := doRequest(t, app, "/missing")
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if !strings.Contains(body, "NOT_FOUND") || !strings.Contains(body, "User not found") {
		t.Fatalf("body = %s", body)
	}
}

func TestHandlerIncludesValidationFields(t *testing.T) {
	app := testApp()
	res, body := doRequest(t, app, "/validation")
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if !strings.Contains(body, "email is required") || !strings.Contains(body, "fields") {
		t.Fatalf("body = %s", body)
	}
}

func TestHandlerDoesNotLeakInternalErrors(t *testing.T) {
	app := testApp()
	res, body := doRequest(t, app, "/boom")
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if strings.Contains(body, "database password") {
		t.Fatalf("internal error leaked: %s", body)
	}
	if !strings.Contains(body, "An unexpected error occurred") {
		t.Fatalf("body = %s", body)
	}
}

func TestHandlerMapsUnknownRoute(t *testing.T) {
	app := testApp()
	res, body := doRequest(t, app, "/does-not-exist")
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if !strings.Contains(body, "NOT_FOUND") {
		t.Fatalf("body = %s", body)
	}
}
