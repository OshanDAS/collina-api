package http

import (
	"context"
	"errors"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3filter"
)

// SessionSchemeName must match components.securitySchemes in the OpenAPI spec.
const SessionSchemeName = "session"

var errSessionNotAvailable = errors.New("session authentication is not available yet")

// NewAuthenticator returns the hook kin-openapi calls for every operation that requires the
// `session` security scheme (i.e. every /v1/admin route except login/forgot/reset/invite).
//
// M2 replaces the body with: read the __Host- session cookie → look up the SHA-256 hash in
// `sessions` → reject expired sessions and suspended members → put the member in the context
// (keys.Member) → check the operation's x-permission against constant.RolePermissions.
func NewAuthenticator() openapi3filter.AuthenticationFunc {
	return func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
		if input.SecuritySchemeName != SessionSchemeName {
			return fmt.Errorf("security scheme %s != %q", input.SecuritySchemeName, SessionSchemeName)
		}
		return errSessionNotAvailable
	}
}
