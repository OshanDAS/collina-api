package http

import (
	"github.com/OshanDAS/collina-api/constant"
	"github.com/getkin/kin-openapi/routers"
)

// PermissionExtension is the OpenAPI operation extension naming the permission a route needs,
// e.g. "x-permission": "catalogue.edit". Values come from constant/permission.go.
const PermissionExtension = "x-permission"

// requiredPermission returns the operation's x-permission, or "" when any signed-in member may call it.
func requiredPermission(route *routers.Route) constant.Permission {
	if route == nil || route.Operation == nil {
		return ""
	}
	if v, ok := route.Operation.Extensions[PermissionExtension].(string); ok {
		return constant.Permission(v)
	}
	return ""
}

// allowed reports whether the member's role grants the route's permission (NFR-06).
// A route that declares a permission is never open to an anonymous caller.
func allowed(state *authState, perm constant.Permission) bool {
	if perm == "" {
		return true
	}
	if state == nil || state.member == nil {
		return false
	}
	return constant.HasPermission(state.member.Role, perm)
}
