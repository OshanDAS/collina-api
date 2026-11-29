package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	appConfig "github.com/OshanDAS/collina-api/config"
	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/pkg/config"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/pkg/response"
	"github.com/OshanDAS/collina-api/transport/http/endpoint"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// NewRouter builds the chi router with the full middleware chain. Split out from
// ListenAndServe so tests can exercise the real router with httptest.
func NewRouter() (http.Handler, error) {
	swagger, err := endpoint.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI spec: %w", err)
	}
	// Clear out the servers array in the swagger spec, that skips validating
	// that server names match. We don't know how this thing will be run.
	swagger.Servers = nil

	// Create an instance of our handler which satisfies the generated interface
	handler := &HttpTransport{}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(requestContext)
	r.Use(clientIP)
	r.Use(recoverer)
	r.Use(accessLog)
	r.Use(securityHeaders)
	r.Use(getCors().Handler)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.WriteError(r.Context(), w, http.StatusNotFound, codes.NotFound, "Route not found")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.WriteError(r.Context(), w, http.StatusMethodNotAllowed, codes.MethodNotAllowed, "Method not allowed")
	})

	// The raw spec, for importing into Postman/Bruno. Disabled in production.
	if appConfig.AppConfig.Service.ExposeSpec {
		r.Get("/openapi.json", serveSpec)
	}

	// Every route defined in the spec goes through OpenAPI validation (params, body, security).
	r.Group(func(g chi.Router) {
		g.Use(csrfCheck)
		g.Use(OapiRequestValidator(swagger))
		// We now register our handler for the interface
		endpoint.HandlerFromMux(handler, g)
	})

	return r, nil
}

// ListenAndServe runs the HTTP server until ctx is cancelled, then shuts down gracefully.
func ListenAndServe(ctx context.Context) error {
	l := logger.Base()

	router, err := NewRouter()
	if err != nil {
		return err
	}

	s := &http.Server{
		Handler:           router,
		Addr:              fmt.Sprintf("0.0.0.0:%d", config.AppConf.Port),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		l.Info("Collina API HTTP service is starting", logger.SetString("addr", s.Addr), logger.SetString("mode", config.AppConf.Mode))
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		l.Info("Shutting down HTTP server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return s.Shutdown(shutdownCtx)
	}
}

func getCors() *cors.Cors {
	return cors.New(cors.Options{
		AllowedOrigins:   appConfig.AllowedOrigins(),
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "X-Request-Id", "X-CSRF-Token"},
		ExposedHeaders:   []string{"X-Request-Id", "Content-Disposition"},
		AllowCredentials: true, // the admin session cookie
		MaxAge:           300,
	})
}

func serveSpec(w http.ResponseWriter, r *http.Request) {
	swagger, err := endpoint.GetSpec()
	if err != nil {
		response.HandleError(r.Context(), err, w)
		return
	}
	data, err := swagger.MarshalJSON()
	if err != nil {
		response.HandleError(r.Context(), err, w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}
