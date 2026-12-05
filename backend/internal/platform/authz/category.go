package authz

// Item category permissions.
const (
	PermCategoryRead   = "category:read"
	PermCategoryCreate = "category:create"
	PermCategoryUpdate = "category:update"
	PermCategoryDelete = "category:delete"
)

var categoryPermissions = []Permission{
	{Key: PermCategoryRead, Label: "View categories", Description: "See item categories.", DefaultRoles: allRoles},
	{Key: PermCategoryCreate, Label: "Add categories", Description: "Create item categories.", DefaultRoles: managementRoles},
	{Key: PermCategoryUpdate, Label: "Edit categories", Description: "Rename item categories.", DefaultRoles: managementRoles},
	{Key: PermCategoryDelete, Label: "Delete categories", Description: "Remove item categories.", DefaultRoles: managementRoles},
}
