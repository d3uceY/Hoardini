package authz

// Storage location permissions.
const (
	PermLocationRead   = "location:read"
	PermLocationCreate = "location:create"
	PermLocationUpdate = "location:update"
	PermLocationDelete = "location:delete"
)

var locationPermissions = []Permission{
	{Key: PermLocationRead, Label: "View locations", Description: "See storage locations and shelves.", DefaultRoles: allRoles},
	{Key: PermLocationCreate, Label: "Add locations", Description: "Create storage locations and shelves.", DefaultRoles: managementRoles},
	{Key: PermLocationUpdate, Label: "Edit locations", Description: "Rename or reorganise storage locations.", DefaultRoles: managementRoles},
	{Key: PermLocationDelete, Label: "Delete locations", Description: "Remove storage locations.", DefaultRoles: managementRoles},
}
