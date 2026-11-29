// Package error_handler defines typed application errors. Usecases return them and
// response.HandleError turns them into the right HTTP status and envelope.
package error_handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/OshanDAS/collina-api/pkg/codes"
)

// AppError is an error that carries an HTTP status and a client-safe message.
type AppError struct {
	Status  int               // HTTP status code
	Code    string            // value of the `code` field
	Message string            // client-safe message
	Detail  string            // internal detail; logged, never sent to the client
	Fields  map[string]string // per-field validation messages (422)

	RetryAfter time.Duration // 429 only: sent as the Retry-After header
}

func (e *AppError) Error() string {
	if e.Detail != "" {
		return e.Message + ": " + e.Detail
	}
	return e.Message
}

// As extracts an *AppError from err, if there is one.
func As(err error) (*AppError, bool) {
	var appErr *AppError
	ok := errors.As(err, &appErr)
	return appErr, ok
}

func newError(status int, message, code, detail string) *AppError {
	return &AppError{Status: status, Code: code, Message: message, Detail: detail}
}

// NewBadRequestError — 400, malformed input.
func NewBadRequestError(message, code, detail string) *AppError {
	return newError(http.StatusBadRequest, message, orDefault(code, codes.BadRequest), detail)
}

// NewValidationError — 422, input is well-formed but breaks a rule. fields maps field name → message.
func NewValidationError(message string, fields map[string]string) *AppError {
	e := newError(http.StatusUnprocessableEntity, message, codes.ValidationFailed, "")
	e.Fields = fields
	return e
}

// NewDomainError — 422, the action is not allowed in the current state (e.g. invalid status change).
func NewDomainError(message, code, detail string) *AppError {
	return newError(http.StatusUnprocessableEntity, message, orDefault(code, codes.ValidationFailed), detail)
}

// NewAuthenticationError — 401, not signed in or session invalid.
func NewAuthenticationError(message, detail string) *AppError {
	return newError(http.StatusUnauthorized, message, codes.Unauthorized, detail)
}

// NewAuthenticationErrorCode — 401 with a specific code, e.g. INVALID_CREDENTIALS on a failed login.
func NewAuthenticationErrorCode(message, code, detail string) *AppError {
	return newError(http.StatusUnauthorized, message, orDefault(code, codes.Unauthorized), detail)
}

// NewForbiddenError — 403, signed in but the role lacks permission.
func NewForbiddenError(message, detail string) *AppError {
	return newError(http.StatusForbidden, message, codes.Forbidden, detail)
}

// NewNotFoundError — 404.
func NewNotFoundError(message, code, detail string) *AppError {
	return newError(http.StatusNotFound, message, orDefault(code, codes.NotFound), detail)
}

// NewConflictError — 409, e.g. duplicate slug or SKU.
func NewConflictError(message, code, detail string) *AppError {
	return newError(http.StatusConflict, message, orDefault(code, codes.Conflict), detail)
}

// NewTooManyRequestsError — 429, rate limit or login lockout.
func NewTooManyRequestsError(message, detail string) *AppError {
	return newError(http.StatusTooManyRequests, message, codes.TooManyRequests, detail)
}

// NewTooManyRequestsErrorRetry — 429 with a Retry-After header telling the client how long to wait.
func NewTooManyRequestsErrorRetry(message string, retryAfter time.Duration, detail string) *AppError {
	e := newError(http.StatusTooManyRequests, message, codes.TooManyRequests, detail)
	e.RetryAfter = retryAfter
	return e
}

// NewInternalError — 500. The message shown to clients is always generic.
func NewInternalError(detail string) *AppError {
	return newError(http.StatusInternalServerError, "Something went wrong", codes.InternalError, detail)
}

func orDefault(code, fallback string) string {
	if code == "" {
		return fallback
	}
	return code
}
