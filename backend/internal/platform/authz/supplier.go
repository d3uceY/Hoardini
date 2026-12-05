package authz

// Supplier permissions.
const (
	PermSupplierRead   = "supplier:read"
	PermSupplierCreate = "supplier:create"
	PermSupplierUpdate = "supplier:update"
	PermSupplierDelete = "supplier:delete"
)

var supplierPermissions = []Permission{
	{Key: PermSupplierRead, Label: "View suppliers", Description: "See suppliers and their contacts.", DefaultRoles: allRoles},
	{Key: PermSupplierCreate, Label: "Add suppliers", Description: "Create suppliers.", DefaultRoles: managementRoles},
	{Key: PermSupplierUpdate, Label: "Edit suppliers", Description: "Change supplier details.", DefaultRoles: managementRoles},
	{Key: PermSupplierDelete, Label: "Delete suppliers", Description: "Remove suppliers.", DefaultRoles: managementRoles},
}
