package authz

// Purchase order permissions.
const (
	PermPurchaseOrderRead    = "purchase_order:read"
	PermPurchaseOrderCreate  = "purchase_order:create"
	PermPurchaseOrderUpdate  = "purchase_order:update"
	PermPurchaseOrderDelete  = "purchase_order:delete"
	PermPurchaseOrderApprove = "purchase_order:approve"
)

var purchaseOrderPermissions = []Permission{
	{Key: PermPurchaseOrderRead, Label: "View purchase orders", Description: "See purchase orders and their status.", DefaultRoles: allRoles},
	{Key: PermPurchaseOrderCreate, Label: "Create purchase orders", Description: "Raise purchase orders with a supplier.", DefaultRoles: managementRoles},
	{Key: PermPurchaseOrderUpdate, Label: "Edit purchase orders", Description: "Change an open purchase order.", DefaultRoles: managementRoles},
	{Key: PermPurchaseOrderDelete, Label: "Delete purchase orders", Description: "Remove a purchase order.", DefaultRoles: managementRoles},
	{Key: PermPurchaseOrderApprove, Label: "Approve purchase orders", Description: "Approve or reject a purchase order.", DefaultRoles: managementRoles},
}
