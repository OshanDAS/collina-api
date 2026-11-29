// Package codes holds the machine-readable codes returned in the `code` field of every response.
package codes

const (
	OK      = "OK"
	Created = "CREATED"

	// Generic failures by operation (used in usecase default responses).
	CreateFailed = "CREATE_FAILED"
	FindFailed   = "FIND_FAILED"
	UpdateFailed = "UPDATE_FAILED"
	DeleteFailed = "DELETE_FAILED"

	// Request / transport failures.
	ApiRouteFailed   = "API_ROUTE_FAILED" // request does not match the OpenAPI spec
	BadRequest       = "BAD_REQUEST"
	ValidationFailed = "VALIDATION_FAILED" // business validation; `fields` holds per-field messages
	Unauthorized     = "UNAUTHORIZED"
	Forbidden        = "FORBIDDEN"
	NotFound         = "NOT_FOUND"
	MethodNotAllowed = "METHOD_NOT_ALLOWED"
	Conflict         = "CONFLICT"
	TooManyRequests  = "TOO_MANY_REQUESTS"
	InternalError    = "INTERNAL_ERROR"
	ServiceDegraded  = "SERVICE_DEGRADED"

	// Auth (M2).
	InvalidCredentials = "INVALID_CREDENTIALS" // wrong email or password, or the account can't sign in
	LinkExpired        = "LINK_EXPIRED"        // invite/reset link invalid, used or expired (FR-AUTH-07)
	CSRFFailed         = "CSRF_FAILED"         // state-changing admin request without the CSRF header
)
