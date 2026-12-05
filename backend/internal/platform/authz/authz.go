// Package authz is the authorization catalogue: roles, permissions and the
// default grants between them live here in code. The database is a projection of
// this package — Sync reconciles it on boot — so changing who can do what is a
// code change plus a restart, never a migration.
package authz

import (
	"strings"

	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
)

// Permission is one capability. Keys are "<domain>:<action>" and Domain is
// derived from the key, so the two cannot drift apart.
type Permission struct {
	Key          string
	Label        string
	Description  string
	Domain       string
	DefaultRoles []string
}

// Role is a row in the roles table.
type Role struct {
	Name        string
	Description string
}

// Roles is the role catalogue. Names come from authn so the token claim,
// middleware and database cannot disagree.
var Roles = []Role{
	{Name: authn.RoleOwner, Description: "Full control of the organization: sites, users, settings and billing."},
	{Name: authn.RoleAdmin, Description: "Manages sites, users and settings, and all stock data."},
	{Name: authn.RoleManager, Description: "Runs purchasing, stock levels, suppliers and reports."},
	{Name: authn.RoleStaff, Description: "Records stock movements and handles day-to-day operations."},
	{Name: authn.RoleViewer, Description: "Read-only access to stock, movements and reports."},
}

// Role groups shared by the default grants in the per-domain files.
// They are treated as immutable.
var (
	allRoles        = []string{authn.RoleOwner, authn.RoleAdmin, authn.RoleManager, authn.RoleStaff, authn.RoleViewer}
	managementRoles = []string{authn.RoleOwner, authn.RoleAdmin, authn.RoleManager}
	operationRoles  = []string{authn.RoleOwner, authn.RoleAdmin, authn.RoleManager, authn.RoleStaff}
	adminRoles      = []string{authn.RoleOwner, authn.RoleAdmin}
	ownerRoles      = []string{authn.RoleOwner}
)

// modules is the catalogue, grouped one entry per domain file.
var modules = [][]Permission{
	itemPermissions,
	stockMovementPermissions,
	locationPermissions,
	categoryPermissions,
	supplierPermissions,
	purchaseOrderPermissions,
	reportPermissions,
	userPermissions,
	rolePermissions,
	sitePermissions,
	settingsPermissions,
	auditLogPermissions,
}

var (
	definitions []Permission
	byKey       map[string]Permission
	roleGrants  map[string]map[string]struct{}
)

// init fails loudly on a malformed key, a duplicate key, or a grant naming a role
// that does not exist in the catalogue. Those are programming errors and would
// otherwise be silently swallowed by the lookup map.
func init() {
	definitions = make([]Permission, 0, 64)
	byKey = make(map[string]Permission, 64)
	roleGrants = make(map[string]map[string]struct{}, len(Roles))
	knownRoles := make(map[string]struct{}, len(Roles))
	for _, role := range Roles {
		knownRoles[role.Name] = struct{}{}
	}
	for _, module := range modules {
		for _, permission := range module {
			domain, action, ok := strings.Cut(permission.Key, ":")
			if !ok || domain == "" || action == "" {
				panic("authz: permission key must be <domain>:<action>: " + permission.Key)
			}
			if _, duplicate := byKey[permission.Key]; duplicate {
				panic("authz: duplicate permission key: " + permission.Key)
			}
			if len(permission.DefaultRoles) == 0 {
				panic("authz: permission has no default roles: " + permission.Key)
			}
			for _, role := range permission.DefaultRoles {
				if _, ok := knownRoles[role]; !ok {
					panic("authz: permission " + permission.Key + " grants unknown role: " + role)
				}
			}
			permission.Domain = domain
			definitions = append(definitions, permission)
			byKey[permission.Key] = permission
			for _, role := range permission.DefaultRoles {
				granted, ok := roleGrants[role]
				if !ok {
					granted = make(map[string]struct{}, 16)
					roleGrants[role] = granted
				}
				granted[permission.Key] = struct{}{}
			}
		}
	}
}

// Definitions returns every permission, in catalogue order. Treat it as
// read-only.
func Definitions() []Permission {
	return definitions
}

// Lookup returns the permission with the given key.
func Lookup(key string) (Permission, bool) {
	permission, ok := byKey[key]
	return permission, ok
}

// IsValid reports whether key is a permission in the catalogue.
func IsValid(key string) bool {
	_, ok := byKey[key]
	return ok
}

// RoleHasPermission reports whether role's default grants include key.
func RoleHasPermission(role, key string) bool {
	granted, ok := roleGrants[role]
	if !ok {
		return false
	}
	_, ok = granted[key]
	return ok
}

// RoleNames returns every role name, in catalogue order.
func RoleNames() []string {
	names := make([]string, 0, len(Roles))
	for _, role := range Roles {
		names = append(names, role.Name)
	}
	return names
}

// PermissionsForRole returns the keys granted to role by default, in catalogue
// order.
func PermissionsForRole(role string) []string {
	keys := make([]string, 0, 16)
	for _, permission := range definitions {
		for _, granted := range permission.DefaultRoles {
			if granted == role {
				keys = append(keys, permission.Key)
				break
			}
		}
	}
	return keys
}
