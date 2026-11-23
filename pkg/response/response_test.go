package response

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/OshanDAS/collina-api/pkg/codes"
	error_handler "github.com/OshanDAS/collina-api/pkg/error_handler"
	"github.com/OshanDAS/collina-api/pkg/request"
)

func decode(t *testing.T, rec *httptest.ResponseRecorder) Response {
	t.Helper()
	var r Response
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatalf("invalid JSON: %v (%s)", err, rec.Body.String())
	}
	return r
}

func TestProcessResponseEnvelope(t *testing.T) {
	ctx := request.WithContext(context.Background(), "req-1")
	rec := httptest.NewRecorder()
	id := "abc"
	ProcessResponse(ctx, rec, &Response{Data: map[string]string{"x": "y"}, ResourceId: &id})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	r := decode(t, rec)
	if r.Code != codes.OK || r.RequestId != "req-1" || *r.ResourceId != "abc" {
		t.Fatalf("unexpected envelope: %+v", r)
	}
}

func TestHandleErrorKeepsAppErrorStatusAndFields(t *testing.T) {
	rec := httptest.NewRecorder()
	HandleError(context.Background(), error_handler.NewValidationError("Invalid input", map[string]string{"email": "invalid"}), rec)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", rec.Code)
	}
	r := decode(t, rec)
	if r.Code != codes.ValidationFailed || r.Fields["email"] != "invalid" {
		t.Fatalf("unexpected envelope: %+v", r)
	}
}

func TestHandleErrorHidesUnknownErrors(t *testing.T) {
	rec := httptest.NewRecorder()
	HandleError(context.Background(), errors.New("sql: connection refused"), rec)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	r := decode(t, rec)
	if r.Message != "Something went wrong" || r.Debug != nil {
		t.Fatalf("internal detail leaked: %+v", r)
	}
}
