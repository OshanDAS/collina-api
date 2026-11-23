// Package request holds request-scoped helpers: request ID and JSON body decoding.
package request

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/OshanDAS/collina-api/pkg/codes"
	error_handler "github.com/OshanDAS/collina-api/pkg/error_handler"
)

type ctxKey struct{}

// MaxJSONBodyBytes caps JSON bodies (file uploads use multipart and have their own limit).
const MaxJSONBodyBytes = 1 << 20 // 1 MB

// WithContext stores the request ID in the context.
func WithContext(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, ctxKey{}, requestID)
}

// GetRequestID returns the request ID stored by WithContext, or "".
func GetRequestID(ctx context.Context) string {
	if v, ok := ctx.Value(ctxKey{}).(string); ok {
		return v
	}
	return ""
}

// ReadRequestJSONBody decodes the JSON body into target.
// allowUnknownFields=false rejects fields that are not in the target struct.
func ReadRequestJSONBody(r *http.Request, target interface{}, allowUnknownFields bool) error {
	if r.Body == nil {
		return error_handler.NewBadRequestError("Request body is required", codes.BadRequest, "nil body")
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, MaxJSONBodyBytes))
	if !allowUnknownFields {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return error_handler.NewBadRequestError("Request body is required", codes.BadRequest, err.Error())
		}
		return error_handler.NewBadRequestError("Request body is not valid JSON", codes.BadRequest, err.Error())
	}
	return nil
}
