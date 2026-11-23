package http

import (
	"net/http"

	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/pkg/monitoring"
	"github.com/OshanDAS/collina-api/pkg/response"
	"github.com/OshanDAS/collina-api/usecases"
)

// HttpTransport implements endpoint.ServerInterface (generated from the OpenAPI spec).
// Each module adds its handlers in its own <module>-http-transport-interface.go file.
type HttpTransport struct{}

var systemUsecase = usecases.SystemUsecase{}

// GET Health
// (GET /health)
func (h *HttpTransport) GetHealth(w http.ResponseWriter, r *http.Request) {
	performance := monitoring.StartTracking("GetHealth")
	defer monitoring.EndTracking(performance)

	ctx := r.Context()

	res, healthy := systemUsecase.GetHealth(ctx)

	baseRes := populateResponse(&res.ResourceId, &res.Code, &res.Message, &res.Result)
	status := http.StatusOK
	if !healthy {
		status = http.StatusServiceUnavailable
	}
	response.ProcessResponseWithStatus(ctx, w, status, &baseRes)
}

// populateResponse maps a usecase CommonResponse into the HTTP envelope.
func populateResponse(resourceId *string, code *string, message *string, data *interface{}) response.Response {
	res := response.Response{Data: *data, Code: *code, Message: *message}
	if resourceId != nil && *resourceId != "" {
		res.ResourceId = resourceId
	}
	if res.Code == "" {
		res.Code = codes.OK
	}
	return res
}
