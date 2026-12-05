package authz

// Stock movement permissions: stock in, stock out and adjustments.
const (
	PermStockMovementRead   = "stock_movement:read"
	PermStockMovementCreate = "stock_movement:create"
	PermStockMovementDelete = "stock_movement:delete"
)

var stockMovementPermissions = []Permission{
	{Key: PermStockMovementRead, Label: "View stock movements", Description: "See stock in, stock out and adjustments.", DefaultRoles: allRoles},
	{Key: PermStockMovementCreate, Label: "Record stock movements", Description: "Record stock in, stock out and adjustments.", DefaultRoles: operationRoles},
	{Key: PermStockMovementDelete, Label: "Delete stock movements", Description: "Remove a recorded stock movement.", DefaultRoles: managementRoles},
}
