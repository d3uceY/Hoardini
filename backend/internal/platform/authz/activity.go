package authz

// Activity log types. Format: "<resource>:<action>", past tense, matching the
// permission vocabulary's resources. These are plain string constants — nothing
// writes or persists them yet, and no table or enum backs them.
const (
	ActivityUserRegistered    = "user:registered"
	ActivityUserInvited       = "user:invited"
	ActivityUserUpdated       = "user:updated"
	ActivityUserDeleted       = "user:deleted"
	ActivityUserLogin         = "user:login"
	ActivityUserLogout        = "user:logout"
	ActivityUserPasswordReset = "user:password_reset"
	ActivityUserRoleChanged   = "user:role_changed"

	ActivitySiteCreated = "site:created"
	ActivitySiteUpdated = "site:updated"
	ActivitySiteDeleted = "site:deleted"

	ActivityItemCreated = "item:created"
	ActivityItemUpdated = "item:updated"
	ActivityItemDeleted = "item:deleted"

	ActivityStockMovementRecorded = "stock_movement:recorded"
	ActivityStockMovementDeleted  = "stock_movement:deleted"

	ActivityLocationCreated = "location:created"
	ActivityLocationUpdated = "location:updated"
	ActivityLocationDeleted = "location:deleted"

	ActivityCategoryCreated = "category:created"
	ActivityCategoryUpdated = "category:updated"
	ActivityCategoryDeleted = "category:deleted"

	ActivitySupplierCreated = "supplier:created"
	ActivitySupplierUpdated = "supplier:updated"
	ActivitySupplierDeleted = "supplier:deleted"

	ActivityPurchaseOrderCreated  = "purchase_order:created"
	ActivityPurchaseOrderUpdated  = "purchase_order:updated"
	ActivityPurchaseOrderApproved = "purchase_order:approved"
	ActivityPurchaseOrderReceived = "purchase_order:received"
	ActivityPurchaseOrderCanceled = "purchase_order:canceled"
	ActivityPurchaseOrderDeleted  = "purchase_order:deleted"

	ActivitySettingsUpdated = "settings:updated"
	ActivityRoleUpdated     = "role:updated"
	ActivityReportExported  = "report:exported"
)

// ActivityTypes returns every activity type. Treat it as read-only.
func ActivityTypes() []string {
	return []string{
		ActivityUserRegistered,
		ActivityUserInvited,
		ActivityUserUpdated,
		ActivityUserDeleted,
		ActivityUserLogin,
		ActivityUserLogout,
		ActivityUserPasswordReset,
		ActivityUserRoleChanged,
		ActivitySiteCreated,
		ActivitySiteUpdated,
		ActivitySiteDeleted,
		ActivityItemCreated,
		ActivityItemUpdated,
		ActivityItemDeleted,
		ActivityStockMovementRecorded,
		ActivityStockMovementDeleted,
		ActivityLocationCreated,
		ActivityLocationUpdated,
		ActivityLocationDeleted,
		ActivityCategoryCreated,
		ActivityCategoryUpdated,
		ActivityCategoryDeleted,
		ActivitySupplierCreated,
		ActivitySupplierUpdated,
		ActivitySupplierDeleted,
		ActivityPurchaseOrderCreated,
		ActivityPurchaseOrderUpdated,
		ActivityPurchaseOrderApproved,
		ActivityPurchaseOrderReceived,
		ActivityPurchaseOrderCanceled,
		ActivityPurchaseOrderDeleted,
		ActivitySettingsUpdated,
		ActivityRoleUpdated,
		ActivityReportExported,
	}
}
