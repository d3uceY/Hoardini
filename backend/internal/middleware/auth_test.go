package middleware

import (
	"context"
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
	"github.com/d3uceY/Hoardini/backend/internal/platform/authz"
)

// fakeResolver mirrors authz.Resolver: role grants from the catalogue plus any
// per-user extras registered by a test.
type fakeResolver struct {
	extras map[uuid.UUID][]string
	err    error
}

func (f fakeResolver) Effective(_ context.Context, userID uuid.UUID, role string) (authz.PermissionSet, error) {
	if f.err != nil {
		return nil, f.err
	}
	set := make(authz.PermissionSet)
	for _, key := range authz.PermissionsForRole(role) {
		set[key] = struct{}{}
	}
	for _, key := range f.extras[userID] {
		set[key] = struct{}{}
	}
	return set, nil
}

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
	token, err := manager.Issue(userID, authn.RoleStaff)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if status := request(t, app, "/private", "Bearer "+token); status != http.StatusOK {
		t.Fatalf("valid token status = %d", status)
	}
}

func TestRequireRole(t *testing.T) {
	manager := testTokenManager(t)
	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler()})
	app.Get("/admin", AuthRequired(manager), RequireRole(authn.RoleOwner, authn.RoleAdmin), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusNoContent)
	})

	staffToken, _ := manager.Issue(uuid.New(), authn.RoleStaff)
	if status := request(t, app, "/admin", "Bearer "+staffToken); status != http.StatusForbidden {
		t.Fatalf("staff status = %d", status)
	}

	adminToken, _ := manager.Issue(uuid.New(), authn.RoleAdmin)
	if status := request(t, app, "/admin", "Bearer "+adminToken); status != http.StatusNoContent {
		t.Fatalf("admin status = %d", status)
	}

	ownerToken, _ := manager.Issue(uuid.New(), authn.RoleOwner)
	if status := request(t, app, "/admin", "Bearer "+ownerToken); status != http.StatusNoContent {
		t.Fatalf("owner status = %d", status)
	}
}

func TestRequirePermission(t *testing.T) {
	manager := testTokenManager(t)
	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler()})
	app.Get("/items", AuthRequired(manager), RequirePermission(fakeResolver{}, authz.PermItemCreate), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusNoContent)
	})

	if status := request(t, app, "/items", ""); status != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d", status)
	}

	viewerToken, _ := manager.Issue(uuid.New(), authn.RoleViewer)
	if status := request(t, app, "/items", "Bearer "+viewerToken); status != http.StatusForbidden {
		t.Fatalf("viewer status = %d", status)
	}

	staffToken, _ := manager.Issue(uuid.New(), authn.RoleStaff)
	if status := request(t, app, "/items", "Bearer "+staffToken); status != http.StatusForbidden {
		t.Fatalf("staff status = %d", status)
	}

	managerToken, _ := manager.Issue(uuid.New(), authn.RoleManager)
	if status := request(t, app, "/items", "Bearer "+managerToken); status != http.StatusNoContent {
		t.Fatalf("manager status = %d", status)
	}
}

func TestRequirePermissionAcceptsAnyOf(t *testing.T) {
	manager := testTokenManager(t)
	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler()})
	app.Get("/either", AuthRequired(manager), RequirePermission(fakeResolver{}, authz.PermStockMovementCreate, authz.PermItemDelete), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusNoContent)
	})

	staffToken, _ := manager.Issue(uuid.New(), authn.RoleStaff)
	if status := request(t, app, "/either", "Bearer "+staffToken); status != http.StatusNoContent {
		t.Fatalf("staff status = %d", status)
	}

	viewerToken, _ := manager.Issue(uuid.New(), authn.RoleViewer)
	if status := request(t, app, "/either", "Bearer "+viewerToken); status != http.StatusForbidden {
		t.Fatalf("viewer status = %d", status)
	}
}

func TestRequireAccessAcceptsRolesOrPermissions(t *testing.T) {
	manager := testTokenManager(t)
	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler()})
	app.Get("/reports", AuthRequired(manager), RequireAccess(fakeResolver{}, authn.RoleStaff, authz.PermReportExport), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusNoContent)
	})

	staffToken, _ := manager.Issue(uuid.New(), authn.RoleStaff)
	if status := request(t, app, "/reports", "Bearer "+staffToken); status != http.StatusNoContent {
		t.Fatalf("staff by role status = %d", status)
	}

	managerToken, _ := manager.Issue(uuid.New(), authn.RoleManager)
	if status := request(t, app, "/reports", "Bearer "+managerToken); status != http.StatusNoContent {
		t.Fatalf("manager by permission status = %d", status)
	}

	viewerToken, _ := manager.Issue(uuid.New(), authn.RoleViewer)
	if status := request(t, app, "/reports", "Bearer "+viewerToken); status != http.StatusForbidden {
		t.Fatalf("viewer status = %d", status)
	}
}

func TestDenyRole(t *testing.T) {
	manager := testTokenManager(t)
	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler()})
	app.Get("/locked", AuthRequired(manager), DenyRole(authn.RoleViewer, authn.RoleStaff), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusNoContent)
	})

	viewerToken, _ := manager.Issue(uuid.New(), authn.RoleViewer)
	if status := request(t, app, "/locked", "Bearer "+viewerToken); status != http.StatusForbidden {
		t.Fatalf("viewer status = %d", status)
	}

	staffToken, _ := manager.Issue(uuid.New(), authn.RoleStaff)
	if status := request(t, app, "/locked", "Bearer "+staffToken); status != http.StatusForbidden {
		t.Fatalf("staff status = %d", status)
	}

	managerToken, _ := manager.Issue(uuid.New(), authn.RoleManager)
	if status := request(t, app, "/locked", "Bearer "+managerToken); status != http.StatusNoContent {
		t.Fatalf("manager status = %d", status)
	}
}

func TestRequirePermissionIncludesUserExtras(t *testing.T) {
	manager := testTokenManager(t)
	grantedUser := uuid.New()
	resolver := fakeResolver{extras: map[uuid.UUID][]string{
		grantedUser: {authz.PermItemCreate},
	}}
	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler()})
	app.Get("/items", AuthRequired(manager), RequirePermission(resolver, authz.PermItemCreate), func(c fiber.Ctx) error {
		if _, ok := PermissionsFrom(c); !ok {
			t.Error("expected the resolved permission set on the request")
		}
		return c.SendStatus(http.StatusNoContent)
	})

	// A viewer's role does not grant item:create, but the extra grant does.
	grantedToken, _ := manager.Issue(grantedUser, authn.RoleViewer)
	if status := request(t, app, "/items", "Bearer "+grantedToken); status != http.StatusNoContent {
		t.Fatalf("granted viewer status = %d", status)
	}

	plainToken, _ := manager.Issue(uuid.New(), authn.RoleViewer)
	if status := request(t, app, "/items", "Bearer "+plainToken); status != http.StatusForbidden {
		t.Fatalf("plain viewer status = %d", status)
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
