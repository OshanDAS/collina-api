package http

import (
	"context"
	"errors"
	"fmt"

	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/repositories/domain"
	"github.com/getkin/kin-openapi/openapi3filter"
)

// SessionSchemeName must match components.securitySchemes in the OpenAPI spec.
const SessionSchemeName = "session"

var errNoSessionCookie = errors.New("no session cookie")

// authState carries the authentication result out of kin-openapi's AuthenticationFunc.
// That hook can't change the request, so the validation middleware puts an empty authState in
// the context first, the hook fills it, and the middleware then copies the member into the
// request context for the handler.
type authState struct {
	member    *domain.Member
	session   *domain.Session
	refreshed bool // the session expiry moved; re-send a "Remember me" cookie
}

type authStateKey struct{}

func withAuthState(ctx context.Context) (context.Context, *authState) {
	state := &authState{}
	return context.WithValue(ctx, authStateKey{}, state), state
}

// NewAuthenticator returns the hook kin-openapi calls for every operation that requires the
// `session` security scheme (every /v1/admin route except login, forgot, reset and the link
// routes). It reads the session cookie, loads the session and member (AuthUsecase.Authenticate)
// and records them in the authState. Any error becomes 401 "Sign in required".
func NewAuthenticator() openapi3filter.AuthenticationFunc {
	return func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
		if input.SecuritySchemeName != SessionSchemeName {
			return fmt.Errorf("security scheme %s != %q", input.SecuritySchemeName, SessionSchemeName)
		}
		raw := readSessionCookie(input.RequestValidationInput.Request)
		if raw == "" {
			return errNoSessionCookie
		}
		member, session, refreshed, err := authUsecase.Authenticate(ctx, raw)
		if err != nil {
			logger.From(ctx).Info("Session rejected", logger.SetError(err))
			return err
		}
		if state, ok := ctx.Value(authStateKey{}).(*authState); ok {
			state.member, state.session, state.refreshed = member, session, refreshed
		}
		return nil
	}
}
