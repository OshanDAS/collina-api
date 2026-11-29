package http

import (
	"net/http"
	"runtime/debug"

	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/pkg/config"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/pkg/request"
	"github.com/OshanDAS/collina-api/pkg/response"
	"github.com/go-chi/chi/v5/middleware"
)

// requestContext puts the request ID, start time and a request-scoped logger into the context,
// and echoes the request ID back in X-Request-Id so errors can be traced (TD §9).
func requestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := middleware.GetReqID(r.Context())
		w.Header().Set("X-Request-Id", reqID)

		ctx := request.WithContext(r.Context(), reqID)
		ctx = response.SetRequestTime(ctx)

		// Create logger to keep the request details with logger
		l := logger.Base().With(
			logger.SetString("requestId", reqID),
			logger.SetString("requestMethod", r.Method),
			logger.SetString("requestPath", redactPath(r.URL.Path)))

		// the logger is associated with the request context here, so that it may be retrieved in subsequent `http.Handlers`
		next.ServeHTTP(w, r.WithContext(logger.With(ctx, l)))
	})
}

// accessLog writes one line per request with status and duration.
func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		if r.URL.Path == "/health" && ww.Status() == http.StatusOK {
			return // keep uptime pings out of the logs
		}
		logger.From(r.Context()).Info("request",
			logger.SetInt("status", ww.Status()),
			logger.SetInt("bytes", ww.BytesWritten()),
			logger.SetInt64("timeTaken", response.GetProcessTime(r.Context())))
	})
}

// recoverer turns a panic into a 500 envelope instead of a dropped connection.
func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				logger.From(r.Context()).Error("panic recovered",
					logger.SetData("panic", rec),
					logger.SetString("stack", string(debug.Stack())))
				response.WriteError(r.Context(), w, http.StatusInternalServerError, codes.InternalError, "Something went wrong")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// securityHeaders sets the headers required by TD §9 for a JSON API.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if config.IsProduction() {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}
