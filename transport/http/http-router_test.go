package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	appConfig "github.com/OshanDAS/collina-api/config"
	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/pkg/response"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	appConfig.AppConfig.Service.AdminURL = "http://admin.test"
	h, err := NewRouter()
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func do(t *testing.T, h http.Handler, method, path string, headers map[string]string) (*httptest.ResponseRecorder, response.Response) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var body response.Response
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("response is not the JSON envelope: %v (%s)", err, rec.Body.String())
		}
	}
	return rec, body
}

func TestUnknownRouteReturns404Envelope(t *testing.T) {
	rec, body := do(t, newTestRouter(t), http.MethodGet, "/v1/nope", nil)
	if rec.Code != http.StatusNotFound || body.Code != codes.NotFound {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
	if rec.Header().Get("X-Request-Id") == "" || body.RequestId == "" {
		t.Fatal("request id missing from header or body")
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security headers missing")
	}
}

func TestWrongMethodReturns405(t *testing.T) {
	rec, body := do(t, newTestRouter(t), http.MethodPost, "/health", nil)
	if rec.Code != http.StatusMethodNotAllowed || body.Code != codes.MethodNotAllowed {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
}

// Without MySQL/Redis initialised, health must still answer — with 503 and both checks down.
func TestHealthReportsDownDependencies(t *testing.T) {
	rec, body := do(t, newTestRouter(t), http.MethodGet, "/health", nil)
	if rec.Code != http.StatusServiceUnavailable || body.Code != codes.ServiceDegraded {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
	data, _ := body.Data.(map[string]interface{})
	checks, _ := data["checks"].(map[string]interface{})
	if checks["database"] != "down" || checks["redis"] != "down" {
		t.Fatalf("checks = %v", checks)
	}
}

func TestCORSAllowsOnlyAdminOrigin(t *testing.T) {
	h := newTestRouter(t)
	preflight := map[string]string{"Origin": "http://admin.test", "Access-Control-Request-Method": "GET"}

	req := httptest.NewRequest(http.MethodOptions, "/health", nil)
	for k, v := range preflight {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://admin.test" || rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("admin origin not allowed: %v", rec.Header())
	}

	req = httptest.NewRequest(http.MethodOptions, "/health", nil)
	req.Header.Set("Origin", "http://evil.test")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("foreign origin must not be allowed")
	}
}
