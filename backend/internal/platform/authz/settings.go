package authz

// Site settings permissions.
const (
	PermSettingsRead   = "settings:read"
	PermSettingsUpdate = "settings:update"
)

var settingsPermissions = []Permission{
	{Key: PermSettingsRead, Label: "View settings", Description: "See currency, timezone and stock settings.", DefaultRoles: managementRoles},
	{Key: PermSettingsUpdate, Label: "Change settings", Description: "Change currency, timezone and stock settings.", DefaultRoles: adminRoles},
}
