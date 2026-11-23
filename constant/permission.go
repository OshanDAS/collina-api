package constant

// Permission is a single capability checked by the API on every admin request.
// Each admin operation in the OpenAPI spec declares the permission it needs (x-permission).
type Permission string

const (
	PermCatalogueView Permission = "catalogue.view" // products, categories, brands, badges
	PermCatalogueEdit Permission = "catalogue.edit"

	PermEnquiriesView   Permission = "enquiries.view" // enquiries and contact messages
	PermEnquiriesEdit   Permission = "enquiries.edit"
	PermEnquiriesDelete Permission = "enquiries.delete"

	PermSettingsEdit Permission = "settings.edit"

	// Later phase — defined now so the role table matches the SRS.
	PermMembersManage     Permission = "members.manage"
	PermSuperAdminManage  Permission = "superadmin.manage"
	PermMaintenanceView   Permission = "maintenance.view"
	PermMaintenanceManage Permission = "maintenance.manage"
	PermDashboardView     Permission = "dashboard.view"
	PermContentEdit       Permission = "content.edit" // SEO, content and media
	PermActivityView      Permission = "activity.view"
)

// RolePermissions mirrors the SRS §5 "Roles and permissions" table. Roles are fixed (not editable).
var RolePermissions = map[string][]Permission{
	RoleSuperAdmin: {
		PermCatalogueView, PermCatalogueEdit,
		PermEnquiriesView, PermEnquiriesEdit, PermEnquiriesDelete,
		PermSettingsEdit,
		PermMembersManage, PermSuperAdminManage,
		PermMaintenanceView, PermMaintenanceManage,
		PermDashboardView, PermContentEdit, PermActivityView,
	},
	RoleAdmin: {
		PermCatalogueView, PermCatalogueEdit,
		PermEnquiriesView, PermEnquiriesEdit, PermEnquiriesDelete,
		PermSettingsEdit,
		PermMembersManage, // not Super Admin accounts
		PermMaintenanceView,
		PermDashboardView, PermContentEdit, PermActivityView,
	},
	RoleEditor: {
		PermCatalogueView, PermCatalogueEdit,
		PermDashboardView, PermContentEdit,
	},
	RoleSales: {
		PermCatalogueView,                    // read-only catalogue
		PermEnquiriesView, PermEnquiriesEdit, // view and edit, no delete
		PermDashboardView,
	},
}

// HasPermission reports whether a role grants a permission.
func HasPermission(role string, p Permission) bool {
	for _, granted := range RolePermissions[role] {
		if granted == p {
			return true
		}
	}
	return false
}

// IsValidRole reports whether role is one of the four fixed roles.
func IsValidRole(role string) bool {
	_, ok := RolePermissions[role]
	return ok
}
