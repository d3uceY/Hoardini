package authz

// Item catalogue permissions.
const (
	PermItemRead   = "item:read"
	PermItemCreate = "item:create"
	PermItemUpdate = "item:update"
	PermItemDelete = "item:delete"
)

var itemPermissions = []Permission{
	{Key: PermItemRead, Label: "View items", Description: "See items and their current stock levels.", DefaultRoles: allRoles},
	{Key: PermItemCreate, Label: "Add items", Description: "Create new items in the catalog.", DefaultRoles: managementRoles},
	{Key: PermItemUpdate, Label: "Edit items", Description: "Change item details, units and reorder levels.", DefaultRoles: managementRoles},
	{Key: PermItemDelete, Label: "Delete items", Description: "Remove items from the catalog.", DefaultRoles: managementRoles},
}
