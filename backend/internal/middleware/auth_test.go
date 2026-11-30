package middleware

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
)

func testTokenManager(t *testing.T) *authn.Manager {
	t.Helper()
	manager, err := authn.NewManager(strings.Repeat("k", 32), "test", time.Minute)
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}
	return manager
}

func request(t *testing.T, app *fiber.App, path, authorization string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	res, err := app.Test(req, fiber.TestConfig{Timeout: 5e9})
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

func TestAuthRequired(t *testing.T) {
	manager := testTokenManager(t)
	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler()})
	app.Get("/private", AuthRequired(manager), func(c fiber.Ctx) error {
		principal, ok := PrincipalFrom(c)
		if !ok {
			return fiber.ErrUnauthorized
		}
		return c.SendString(principal.UserID.String())
	})

	if status := request(t, app, "/private", ""); status != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d", status)
	}
	if status := request(t, app, "/private", "Bearer not-a-token"); status != http.StatusUnauthorized {
		t.Fatalf("invalid token status = %d", status)
	}

	userID := uuid.New()
	token, err := manager.Issue(userID, authn.RoleUser)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if status := request(t, app, "/private", "Bearer "+token.Value); status != http.StatusOK {
		t.Fatalf("valid token status = %d", status)
	}
}

func TestRequireRole(t *testing.T) {
	manager := testTokenManager(t)
	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler()})
	app.Get("/admin", AuthRequired(manager), RequireRole(authn.RoleAdmin), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusNoContent)
	})

	userToken, _ := manager.Issue(uuid.New(), authn.RoleUser)
	if status := request(t, app, "/admin", "Bearer "+userToken.Value); status != http.StatusForbidden {
		t.Fatalf("user status = %d", status)
	}

	adminToken, _ := manager.Issue(uuid.New(), authn.RoleAdmin)
	if status := request(t, app, "/admin", "Bearer "+adminToken.Value); status != http.StatusNoContent {
		t.Fatalf("admin status = %d", status)
	}
}

func TestRateLimitRejectsAfterMax(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler()})
	app.Get("/limited", RateLimit(nil, "test", 1, time.Minute, nil), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusNoContent)
	})

	if status := request(t, app, "/limited", ""); status != http.StatusNoContent {
		t.Fatalf("first request status = %d", status)
	}
	if status := request(t, app, "/limited", ""); status != http.StatusTooManyRequests {
		t.Fatalf("second request status = %d", status)
	}
}

func testErrorHandler() fiber.ErrorHandler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return apperror.Handler(logger)
}
