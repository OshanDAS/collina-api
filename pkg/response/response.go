// Package response writes every API response in one envelope:
//
//	{ "data": ..., "code": "OK", "message": "OK", "resourceId": "...", "requestId": "..." }
//
// Errors use the same envelope, with `fields` for per-field validation messages.
package response

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/pkg/config"
	error_handler "github.com/OshanDAS/collina-api/pkg/error_handler"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/pkg/request"
)

// Response is the envelope returned by every endpoint.
type Response struct {
	Data       interface{}            `json:"data"`
	Code       string                 `json:"code"`
	Message    string                 `json:"message"`
	ResourceId *string                `json:"resourceId,omitempty"`
	RequestId  string                 `json:"requestId"`
	Fields     map[string]string      `json:"fields,omitempty"`
	Debug      map[string]interface{} `json:"debug,omitempty"` // only when log level is debug and mode is not production
}

type timeKey struct{}

// SetRequestTime records when the request started (used for timing logs).
func SetRequestTime(ctx context.Context) context.Context {
	return context.WithValue(ctx, timeKey{}, time.Now())
}

// GetProcessTime returns milliseconds since SetRequestTime, or 0.
func GetProcessTime(ctx context.Context) int64 {
	if t, ok := ctx.Value(timeKey{}).(time.Time); ok {
		return time.Since(t).Milliseconds()
	}
	return 0
}

// ProcessResponse writes a 200 response.
func ProcessResponse(ctx context.Context, w http.ResponseWriter, res *Response) {
	ProcessResponseWithStatus(ctx, w, http.StatusOK, res)
}

// ProcessResponseWithStatus writes a success response with the given status (e.g. 201).
func ProcessResponseWithStatus(ctx context.Context, w http.ResponseWriter, status int, res *Response) {
	if res.Data == nil {
		res.Data = map[string]interface{}{}
	}
	res.RequestId = request.GetRequestID(ctx)
	write(w, status, res)
}

// HandleError turns err into an error envelope. *error_handler.AppError keeps its status and
// message; anything else is logged and returned as a generic 500.
func HandleError(ctx context.Context, err error, w http.ResponseWriter) {
	l := logger.From(ctx)
	appErr, ok := error_handler.As(err)
	if !ok {
		appErr = error_handler.NewInternalError(err.Error())
	}

	if appErr.Status >= http.StatusInternalServerError {
		l.Error("Request failed", logger.SetInt("status", appErr.Status), logger.SetError(err))
	} else {
		l.Info("Request rejected", logger.SetInt("status", appErr.Status), logger.SetString("code", appErr.Code), logger.SetString("detail", appErr.Detail))
	}

	res := &Response{
		Data:      map[string]interface{}{},
		Code:      appErr.Code,
		Message:   appErr.Message,
		RequestId: request.GetRequestID(ctx),
		Fields:    appErr.Fields,
	}
	if appErr.RetryAfter > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(appErr.RetryAfter.Seconds()))))
	}
	if config.LogConf.Level == "debug" && !config.IsProduction() && appErr.Detail != "" {
		res.Debug = map[string]interface{}{"error": appErr.Detail}
	}
	write(w, appErr.Status, res)
}

// WriteError writes an error envelope directly (used by middleware before handlers run).
func WriteError(ctx context.Context, w http.ResponseWriter, status int, code, message string) {
	HandleError(ctx, &error_handler.AppError{Status: status, Code: code, Message: message}, w)
}

// Paginated is the `data` shape for list endpoints.
type Paginated struct {
	Result  interface{} `json:"result"`
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"perPage"`
}

func write(w http.ResponseWriter, status int, res *Response) {
	if res.Code == "" {
		res.Code = codes.OK
	}
	if res.Message == "" {
		res.Message = res.Code
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(res)
}
