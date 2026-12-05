package authz

// Role administration permissions.
const (
	PermRoleRead   = "role:read"
	PermRoleUpdate = "role:update"
)

var rolePermissions = []Permission{
	{Key: PermRoleRead, Label: "View roles", Description: "See roles and their permissions.", DefaultRoles: adminRoles},
	{Key: PermRoleUpdate, Label: "Manage roles", Description: "Change which permissions a role grants.", DefaultRoles: adminRoles},
}
