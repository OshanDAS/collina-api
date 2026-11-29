package http

import (
	"net/http"

	"github.com/OshanDAS/collina-api/pkg/monitoring"
	"github.com/OshanDAS/collina-api/pkg/request"
	"github.com/OshanDAS/collina-api/pkg/response"
	"github.com/OshanDAS/collina-api/transport/http/endpoint"
	"github.com/OshanDAS/collina-api/usecases"
)

var authUsecase = usecases.AuthUsecase{}

// POST Sign in
// (POST /v1/admin/auth/login)
func (h *HttpTransport) AdminLogin(w http.ResponseWriter, r *http.Request) {
	performance := monitoring.StartTracking("AdminLogin")
	defer monitoring.EndTracking(performance)

	ctx := r.Context()

	var body endpoint.AdminLoginJSONRequestBody
	if err := request.ReadRequestJSONBody(r, &body, allowUnknownFields(r)); err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	res, session, err := authUsecase.Login(ctx, body, clientInfo(r))
	if err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	setSessionCookie(w, session)
	baseRes := populateResponse(&res.ResourceId, &res.Code, &res.Message, &res.Result)
	response.ProcessResponse(ctx, w, &baseRes)
}

// POST Sign out
// (POST /v1/admin/auth/logout)
func (h *HttpTransport) AdminLogout(w http.ResponseWriter, r *http.Request) {
	performance := monitoring.StartTracking("AdminLogout")
	defer monitoring.EndTracking(performance)

	ctx := r.Context()

	res, err := authUsecase.Logout(ctx)
	if err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	clearSessionCookie(w)
	baseRes := populateResponse(&res.ResourceId, &res.Code, &res.Message, &res.Result)
	response.ProcessResponse(ctx, w, &baseRes)
}

// GET Current member
// (GET /v1/admin/auth/me)
func (h *HttpTransport) AdminGetMe(w http.ResponseWriter, r *http.Request) {
	performance := monitoring.StartTracking("AdminGetMe")
	defer monitoring.EndTracking(performance)

	ctx := r.Context()

	res, err := authUsecase.Me(ctx)
	if err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	baseRes := populateResponse(&res.ResourceId, &res.Code, &res.Message, &res.Result)
	response.ProcessResponse(ctx, w, &baseRes)
}

// POST Request a password reset link
// (POST /v1/admin/auth/forgot)
func (h *HttpTransport) AdminForgotPassword(w http.ResponseWriter, r *http.Request) {
	performance := monitoring.StartTracking("AdminForgotPassword")
	defer monitoring.EndTracking(performance)

	ctx := r.Context()

	var body endpoint.AdminForgotPasswordJSONRequestBody
	if err := request.ReadRequestJSONBody(r, &body, allowUnknownFields(r)); err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	res, err := authUsecase.ForgotPassword(ctx, body, clientInfo(r))
	if err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	baseRes := populateResponse(&res.ResourceId, &res.Code, &res.Message, &res.Result)
	response.ProcessResponse(ctx, w, &baseRes)
}

// POST Set a new password from a reset link
// (POST /v1/admin/auth/reset)
func (h *HttpTransport) AdminResetPassword(w http.ResponseWriter, r *http.Request) {
	performance := monitoring.StartTracking("AdminResetPassword")
	defer monitoring.EndTracking(performance)

	ctx := r.Context()

	var body endpoint.AdminResetPasswordJSONRequestBody
	if err := request.ReadRequestJSONBody(r, &body, allowUnknownFields(r)); err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	res, session, err := authUsecase.ResetPassword(ctx, body, clientInfo(r))
	if err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	setSessionCookie(w, session)
	baseRes := populateResponse(&res.ResourceId, &res.Code, &res.Message, &res.Result)
	response.ProcessResponse(ctx, w, &baseRes)
}

// GET Check an emailed link
// (GET /v1/admin/auth/token/{token})
func (h *HttpTransport) AdminCheckToken(w http.ResponseWriter, r *http.Request, token string) {
	performance := monitoring.StartTracking("AdminCheckToken")
	defer monitoring.EndTracking(performance)

	ctx := r.Context()

	res, err := authUsecase.CheckToken(ctx, token, clientInfo(r))
	if err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	baseRes := populateResponse(&res.ResourceId, &res.Code, &res.Message, &res.Result)
	response.ProcessResponse(ctx, w, &baseRes)
}

// GET Invitation details
// (GET /v1/admin/auth/invite/{token})
func (h *HttpTransport) AdminGetInvite(w http.ResponseWriter, r *http.Request, token string) {
	performance := monitoring.StartTracking("AdminGetInvite")
	defer monitoring.EndTracking(performance)

	ctx := r.Context()

	res, err := authUsecase.GetInvite(ctx, token, clientInfo(r))
	if err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	baseRes := populateResponse(&res.ResourceId, &res.Code, &res.Message, &res.Result)
	response.ProcessResponse(ctx, w, &baseRes)
}

// POST Accept an invitation
// (POST /v1/admin/auth/invite/{token})
func (h *HttpTransport) AdminAcceptInvite(w http.ResponseWriter, r *http.Request, token string) {
	performance := monitoring.StartTracking("AdminAcceptInvite")
	defer monitoring.EndTracking(performance)

	ctx := r.Context()

	var body endpoint.AdminAcceptInviteJSONRequestBody
	if err := request.ReadRequestJSONBody(r, &body, allowUnknownFields(r)); err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	res, session, err := authUsecase.AcceptInvite(ctx, token, body, clientInfo(r))
	if err != nil {
		response.HandleError(ctx, err, w)
		return
	}

	setSessionCookie(w, session)
	baseRes := populateResponse(&res.ResourceId, &res.Code, &res.Message, &res.Result)
	response.ProcessResponse(ctx, w, &baseRes)
}
