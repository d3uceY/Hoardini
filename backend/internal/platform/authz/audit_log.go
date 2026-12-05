package authz

// Audit trail permissions.
const (
	PermAuditLogRead = "audit_log:read"
)

var auditLogPermissions = []Permission{
	{Key: PermAuditLogRead, Label: "View audit log", Description: "See who changed what and when.", DefaultRoles: managementRoles},
}
