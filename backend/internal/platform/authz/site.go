package authz

// Site management permissions. Sites are org-level, so creating and deleting one
// stays with the owner.
const (
	PermSiteRead   = "site:read"
	PermSiteCreate = "site:create"
	PermSiteUpdate = "site:update"
	PermSiteDelete = "site:delete"
)

var sitePermissions = []Permission{
	{Key: PermSiteRead, Label: "View sites", Description: "See the sites of the organization.", DefaultRoles: adminRoles},
	{Key: PermSiteCreate, Label: "Add sites", Description: "Add a site to the organization.", DefaultRoles: ownerRoles},
	{Key: PermSiteUpdate, Label: "Edit sites", Description: "Rename or reconfigure a site.", DefaultRoles: adminRoles},
	{Key: PermSiteDelete, Label: "Delete sites", Description: "Remove a site and its stock data.", DefaultRoles: ownerRoles},
}
