package http

import (
	"errors"
	"net/http"
	"strings"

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
			if failure := validateRequest(r, router, options); failure != nil {
				logger.From(r.Context()).Info("Validation Failed", logger.SetInt("status", failure.status), logger.SetError(failure.cause))
				response.WriteError(r.Context(), w, failure.status, failure.code, failure.message)
				return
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

// validateRequest returns nil when the request matches the spec.
func validateRequest(r *http.Request, router routers.Router, options *Options) *validationFailure {
	// Find route
	route, pathParams, err := router.FindRoute(r)
	if err != nil {
		switch {
		case errors.Is(err, routers.ErrPathNotFound):
			return &validationFailure{http.StatusNotFound, codes.NotFound, "Route not found", err}
		case errors.Is(err, routers.ErrMethodNotAllowed):
			return &validationFailure{http.StatusMethodNotAllowed, codes.MethodNotAllowed, "Method not allowed", err}
		default:
			return &validationFailure{http.StatusBadRequest, codes.ApiRouteFailed, err.Error(), err}
		}
	}
	if shouldBypassRequest(r) {
		return nil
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
			return &validationFailure{http.StatusUnauthorized, codes.Unauthorized, "Sign in required", err}
		case errors.As(err, &reqErr):
			// openapi errors are multi-line with a decent message on the first line
			return &validationFailure{http.StatusBadRequest, codes.ApiRouteFailed, strings.Split(reqErr.Error(), "\n")[0], err}
		default:
			return &validationFailure{http.StatusInternalServerError, codes.InternalError, "Something went wrong", err}
		}
	}
	return nil
}
