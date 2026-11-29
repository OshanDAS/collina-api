package http

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/OshanDAS/collina-api/keys"
	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/pkg/response"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

// Options to customize request validation, openapi3filter specified options will be passed through.
type Options struct {
	Options openapi3filter.Options
}

// OapiRequestValidator creates middleware that validates every request against the OpenAPI spec
// and runs the security scheme check (session cookie) for operations that require it.
func OapiRequestValidator(swagger *openapi3.T) func(next http.Handler) http.Handler {
	options := Options{
		openapi3filter.Options{
			AuthenticationFunc: NewAuthenticator(),
		},
	}
	return OapiRequestValidatorWithOptions(swagger, &options)
}

// OapiRequestValidatorWithOptions creates middleware to validate requests against the spec.
func OapiRequestValidatorWithOptions(swagger *openapi3.T, options *Options) func(next http.Handler) http.Handler {
	router, err := gorillamux.NewRouter(swagger)
	if err != nil {
		panic(err)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The session authenticator (called inside validation) records the member here.
			ctx, state := withAuthState(r.Context())
			r = r.WithContext(ctx)

			route, failure := validateRequest(r, router, options)
			if failure != nil {
				logger.From(r.Context()).Info("Validation Failed", logger.SetInt("status", failure.status), logger.SetError(failure.cause))
				response.WriteError(r.Context(), w, failure.status, failure.code, failure.message)
				return
			}

			// Role check: x-permission on the operation vs. the member's role (NFR-06).
			if perm := requiredPermission(route); !allowed(state, perm) {
				logger.From(r.Context()).Info("Permission denied", logger.SetString("permission", string(perm)))
				response.WriteError(r.Context(), w, http.StatusForbidden, codes.Forbidden, "You don't have permission to do this")
				return
			}

			if state.member != nil {
				ctx = context.WithValue(r.Context(), keys.Member, state.member)
				ctx = context.WithValue(ctx, keys.Session, state.session)
				ctx = logger.With(ctx, logger.From(ctx).With(logger.SetString("memberId", state.member.ID)))
				r = r.WithContext(ctx)
				if state.refreshed && state.session.Remember {
					refreshSessionCookie(w, r, state.session)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// validationFailure describes why a request was rejected; message is safe to show to clients.
type validationFailure struct {
	status  int
	code    string
	message string
	cause   error
}

// validateRequest returns the matched route, or a failure when the request doesn't match the spec.
func validateRequest(r *http.Request, router routers.Router, options *Options) (*routers.Route, *validationFailure) {
	// Find route
	route, pathParams, err := router.FindRoute(r)
	if err != nil {
		switch {
		case errors.Is(err, routers.ErrPathNotFound):
			return nil, &validationFailure{http.StatusNotFound, codes.NotFound, "Route not found", err}
		case errors.Is(err, routers.ErrMethodNotAllowed):
			return nil, &validationFailure{http.StatusMethodNotAllowed, codes.MethodNotAllowed, "Method not allowed", err}
		default:
			return nil, &validationFailure{http.StatusBadRequest, codes.ApiRouteFailed, err.Error(), err}
		}
	}
	if shouldBypassRequest(r) {
		return route, nil
	}

	// Validate request
	requestValidationInput := &openapi3filter.RequestValidationInput{
		Request:    r,
		PathParams: pathParams,
		Route:      route,
	}
	if options != nil {
		opts := options.Options
		// To avoid unknown-field errors certain routes skip body validation
		if allowUnknownFields(r) {
			opts.ExcludeRequestBody = true
		}
		requestValidationInput.Options = &opts
	}

	if err := openapi3filter.ValidateRequest(r.Context(), requestValidationInput); err != nil {
		var reqErr *openapi3filter.RequestError
		var secErr *openapi3filter.SecurityRequirementsError
		switch {
		case errors.As(err, &secErr):
			return route, &validationFailure{http.StatusUnauthorized, codes.Unauthorized, "Sign in required", err}
		case errors.As(err, &reqErr):
			// openapi errors are multi-line with a decent message on the first line
			return route, &validationFailure{http.StatusBadRequest, codes.ApiRouteFailed, strings.Split(reqErr.Error(), "\n")[0], err}
		default:
			return route, &validationFailure{http.StatusInternalServerError, codes.InternalError, "Something went wrong", err}
		}
	}
	return route, nil
}
