package authz

import (
	"strings"
	"testing"

	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
)

func TestCatalogueInvariants(t *testing.T) {
	seen := make(map[string]struct{}, len(Definitions()))
	for _, permission := range Definitions() {
		if permission.Key == "" || permission.Label == "" || permission.Description == "" {
			t.Errorf("permission %q has an empty key, label or description", permission.Key)
		}
		if permission.Domain == "" || !strings.HasPrefix(permission.Key, permission.Domain+":") {
			t.Errorf("permission %q domain = %q, want the key prefix", permission.Key, permission.Domain)
		}
		if _, duplicate := seen[permission.Key]; duplicate {
			t.Errorf("duplicate permission key %q", permission.Key)
		}
		seen[permission.Key] = struct{}{}
		if len(permission.DefaultRoles) == 0 {
			t.Errorf("permission %q has no default roles", permission.Key)
		}
		for _, role := range permission.DefaultRoles {
			if !authn.ValidRole(role) {
				t.Errorf("permission %q grants unknown role %q", permission.Key, role)
			}
		}
	}
	if len(RoleNames()) != len(Roles) {
		t.Errorf("RoleNames() = %d entries, want %d", len(RoleNames()), len(Roles))
	}
}

func TestDefaultGrants(t *testing.T) {
	contains := func(role, key string) bool {
		for _, granted := range PermissionsForRole(role) {
			if granted == key {
				return true
			}
		}
		return false
	}

	if got, want := len(PermissionsForRole(authn.RoleOwner)), len(Definitions()); got != want {
		t.Errorf("owner has %d permissions, want all %d", got, want)
	}

	if !contains(authn.RoleAdmin, PermSiteRead) || !contains(authn.RoleAdmin, PermSiteUpdate) {
		// Admin is everything except creating and deleting sites.
		t.Error("admin should keep site:read and site:update")
	}
	if contains(authn.RoleAdmin, PermSiteCreate) || contains(authn.RoleAdmin, PermSiteDelete) {
		t.Error("admin must not create or delete sites")
	}

	if !contains(authn.RoleManager, PermPurchaseOrderApprove) {
		t.Error("manager should approve purchase orders")
	}
	if contains(authn.RoleManager, PermUserDelete) {
		t.Error("manager must not remove users")
	}

	if !contains(authn.RoleStaff, PermStockMovementCreate) {
		t.Error("staff should record stock movements")
	}
	if contains(authn.RoleStaff, PermItemDelete) {
		t.Error("staff must not delete items")
	}

	if !contains(authn.RoleViewer, PermItemRead) {
		t.Error("viewer should read items")
	}
	if contains(authn.RoleViewer, PermItemCreate) || contains(authn.RoleViewer, PermSettingsRead) {
		t.Error("viewer must not write, and must not read admin settings")
	}

	if !RoleHasPermission(authn.RoleOwner, PermSiteDelete) {
		t.Error("owner should be able to delete sites")
	}
	if RoleHasPermission(authn.RoleViewer, PermSiteDelete) || RoleHasPermission("unknown", PermItemRead) {
		t.Error("RoleHasPermission should be false for viewer site:delete and unknown roles")
	}
}

func TestActivityTypesAreUniqueAndWellFormed(t *testing.T) {
	seen := make(map[string]struct{})
	for _, activity := range ActivityTypes() {
		domain, action, ok := strings.Cut(activity, ":")
		if !ok || domain == "" || action == "" {
			t.Errorf("activity type %q is not <resource>:<action>", activity)
		}
		if _, duplicate := seen[activity]; duplicate {
			t.Errorf("duplicate activity type %q", activity)
		}
		seen[activity] = struct{}{}
	}
}
