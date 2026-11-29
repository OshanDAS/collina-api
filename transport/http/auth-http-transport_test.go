package http

import (
	"net/http"
	"testing"

	"github.com/OshanDAS/collina-api/constant"
	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/repositories/domain"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"
)

var csrf = map[string]string{"X-CSRF-Token": "1"}

// These tests run without MySQL or Redis: they cover what is decided before the database is used.

func TestLoginWithoutCSRFHeaderIsForbidden(t *testing.T) {
	rec, body := doBody(t, newTestRouter(t), http.MethodPost, "/v1/admin/auth/login", nil, `{"email":"a@b.lk","password":"x"}`)
	if rec.Code != http.StatusForbidden || body.Code != codes.CSRFFailed {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
}

func TestLoginMissingPasswordFailsSpecValidation(t *testing.T) {
	rec, body := doBody(t, newTestRouter(t), http.MethodPost, "/v1/admin/auth/login", csrf, `{"email":"a@b.lk"}`)
	if rec.Code != http.StatusBadRequest || body.Code != codes.ApiRouteFailed {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
}

func TestLoginUnknownFieldRejected(t *testing.T) {
	rec, _ := doBody(t, newTestRouter(t), http.MethodPost, "/v1/admin/auth/login", csrf, `{"email":"a@b.lk","password":"x","admin":true}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestLoginInvalidEmailIs422(t *testing.T) {
	rec, body := doBody(t, newTestRouter(t), http.MethodPost, "/v1/admin/auth/login", csrf, `{"email":"not-an-email","password":"x"}`)
	if rec.Code != http.StatusUnprocessableEntity || body.Fields["email"] == "" {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
}

func TestMeWithoutCookieIs401(t *testing.T) {
	rec, body := do(t, newTestRouter(t), http.MethodGet, "/v1/admin/auth/me", nil)
	if rec.Code != http.StatusUnauthorized || body.Code != codes.Unauthorized {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
}

func TestMeWithMalformedCookieIs401(t *testing.T) {
	rec, _ := do(t, newTestRouter(t), http.MethodGet, "/v1/admin/auth/me", map[string]string{"Cookie": "__Host-collina_session=garbage"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestLogoutWithoutCookieIs401(t *testing.T) {
	rec, _ := do(t, newTestRouter(t), http.MethodPost, "/v1/admin/auth/logout", csrf)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestAcceptInviteWeakPasswordIs422(t *testing.T) {
	rec, body := doBody(t, newTestRouter(t), http.MethodPost, "/v1/admin/auth/invite/sometoken", csrf, `{"name":"Jane","password":"weak"}`)
	if rec.Code != http.StatusUnprocessableEntity || body.Fields["password"] == "" {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
}

func TestAcceptInviteMalformedTokenIsLinkExpired(t *testing.T) {
	rec, body := doBody(t, newTestRouter(t), http.MethodPost, "/v1/admin/auth/invite/not-a-real-token", csrf, `{"name":"Jane","password":"Good-Pass1"}`)
	if rec.Code != http.StatusNotFound || body.Code != codes.LinkExpired {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
}

func TestCheckTokenMalformedIsLinkExpired(t *testing.T) {
	rec, body := do(t, newTestRouter(t), http.MethodGet, "/v1/admin/auth/token/abc", nil)
	if rec.Code != http.StatusNotFound || body.Code != codes.LinkExpired {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
}

func TestPermissionCheck(t *testing.T) {
	route := func(perm string) *routers.Route {
		op := openapi3.NewOperation()
		if perm != "" {
			op.Extensions = map[string]any{PermissionExtension: perm}
		}
		return &routers.Route{Operation: op}
	}
	member := func(role string) *authState { return &authState{member: &domain.Member{Role: role}} }

	cases := []struct {
		name  string
		state *authState
		perm  string
		want  bool
	}{
		{"no permission needed", nil, "", true},
		{"anonymous never passes a declared permission", &authState{}, "catalogue.view", false},
		{"editor edits catalogue", member(constant.RoleEditor), "catalogue.edit", true},
		{"sales can't edit catalogue", member(constant.RoleSales), "catalogue.edit", false},
		{"sales can't delete enquiries", member(constant.RoleSales), "enquiries.delete", false},
		{"editor can't see enquiries", member(constant.RoleEditor), "enquiries.view", false},
		{"admin edits settings", member(constant.RoleAdmin), "settings.edit", true},
	}
	for _, c := range cases {
		if got := allowed(c.state, requiredPermission(route(c.perm))); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRedactPath(t *testing.T) {
	cases := map[string]string{
		"/v1/admin/auth/invite/abcDEF123": "/v1/admin/auth/invite/[redacted]",
		"/v1/admin/auth/token/abcDEF123":  "/v1/admin/auth/token/[redacted]",
		"/v1/admin/auth/me":               "/v1/admin/auth/me",
	}
	for in, want := range cases {
		if got := redactPath(in); got != want {
			t.Errorf("redactPath(%q) = %q", in, got)
		}
	}
}
