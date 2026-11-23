package http

import (
	"net/http"
	"regexp"
)

// To handle routes that may have unknown fields we define them here.
// The route just requires the HTTP method and path pattern.
//
// Public vs. authenticated routes are NOT listed here: that is declared per operation in the
// OpenAPI spec (`security: []` = public), so the spec stays the single source of truth.
var (
	// These routes have the potential to have payloads with unknown fields and we need to avoid validation errors
	allowUnknownFieldsRoutes = []route{
		// Example: newRoute("POST", "/v1/admin/settings/[a-z_]+"),
	}

	// These routes skip OpenAPI request validation entirely (e.g. multipart uploads validated in code)
	bypassValidationRoutes = []route{
		// Example: newRoute("POST", "/v1/admin/images"),
	}
)

//lint:ignore U1000 used as soon as a route is added to the lists above
func newRoute(method, pattern string) route {
	return route{method, regexp.MustCompile("^" + pattern + "$")}
}

type route struct {
	method string
	regex  *regexp.Regexp
}

func allowUnknownFields(r *http.Request) bool {
	return matchRoute(allowUnknownFieldsRoutes, r)
}

func shouldBypassRequest(r *http.Request) bool {
	return matchRoute(bypassValidationRoutes, r)
}

func matchRoute(routes []route, r *http.Request) bool {
	for _, route := range routes {
		if r.Method == route.method && route.regex.MatchString(r.URL.Path) {
			return true
		}
	}
	return false
}
