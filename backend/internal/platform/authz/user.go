package authz

// User account permissions, scoped to the caller's site.
const (
	PermUserRead   = "user:read"
	PermUserInvite = "user:invite"
	PermUserUpdate = "user:update"
	PermUserDelete = "user:delete"
)

var userPermissions = []Permission{
	{Key: PermUserRead, Label: "View users", Description: "See the users of the site.", DefaultRoles: managementRoles},
	{Key: PermUserInvite, Label: "Invite users", Description: "Invite people to join the site.", DefaultRoles: adminRoles},
	{Key: PermUserUpdate, Label: "Edit users", Description: "Change a user's name, role or site.", DefaultRoles: adminRoles},
	{Key: PermUserDelete, Label: "Remove users", Description: "Remove a user from the site.", DefaultRoles: adminRoles},
}
