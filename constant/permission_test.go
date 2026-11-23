package constant

import "testing"

// These cases are the SRS §5 permission table, row by row.
func TestRolePermissionsMatchSRS(t *testing.T) {
	cases := []struct {
		role string
		perm Permission
		want bool
	}{
		{RoleSuperAdmin, PermMaintenanceManage, true},
		{RoleAdmin, PermMaintenanceManage, false},
		{RoleAdmin, PermMaintenanceView, true},
		{RoleAdmin, PermSuperAdminManage, false},
		{RoleEditor, PermCatalogueEdit, true},
		{RoleEditor, PermEnquiriesView, false},
		{RoleEditor, PermSettingsEdit, false},
		{RoleSales, PermCatalogueView, true},
		{RoleSales, PermCatalogueEdit, false},
		{RoleSales, PermEnquiriesEdit, true},
		{RoleSales, PermEnquiriesDelete, false},
		{RoleSales, PermContentEdit, false},
		{RoleEditor, PermActivityView, false},
		{"unknown", PermCatalogueView, false},
	}
	for _, c := range cases {
		if got := HasPermission(c.role, c.perm); got != c.want {
			t.Errorf("HasPermission(%s, %s) = %v, want %v", c.role, c.perm, got, c.want)
		}
	}
}
