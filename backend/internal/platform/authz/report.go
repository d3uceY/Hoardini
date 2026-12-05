package authz

// Reporting permissions.
const (
	PermReportRead   = "report:read"
	PermReportExport = "report:export"
)

var reportPermissions = []Permission{
	{Key: PermReportRead, Label: "View reports", Description: "See stock, movement and purchasing reports.", DefaultRoles: allRoles},
	{Key: PermReportExport, Label: "Export reports", Description: "Download reports as CSV.", DefaultRoles: managementRoles},
}
