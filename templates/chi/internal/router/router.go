package router

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/de2z/go-starter/core/response"
	"github.com/de2z/go-starter/templates/chi/internal/handler"
	"github.com/de2z/go-starter/templates/chi/internal/middleware"
	"github.com/de2z/go-starter/templates/chi/internal/respond"
	"github.com/go-chi/chi/v5"
)

type Module interface {
	RegisterRoutes(r chi.Router)
}

type Options struct {
	Health  *handler.HealthHandler
	Logger  *slog.Logger
	Modules []Module
}

func New(opts Options) (http.Handler, error) {
	if opts.Health == nil {
		return nil, fmt.Errorf("router: health handler is required")
	}

	for i, m := range opts.Modules {
		if m == nil {
			return nil, fmt.Errorf("router: module %d is nil", i)
		}
	}

	mux := chi.NewRouter()

	mux.Use(middleware.RequestID, middleware.Logger(opts.Logger, "/healthz", "/readyz"), middleware.Recoverer(opts.Logger))

	mux.NotFound(func(w http.ResponseWriter, r *http.Request) {
		respond.Error(w, r, http.StatusNotFound, response.CodeNotFound, "route not found")
	})

	mux.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		respond.Error(w, r, http.StatusMethodNotAllowed, response.CodeMethodNotAllowed, "method not allowed")
	})

	mux.Get("/healthz", opts.Health.LivenessCheck)
	mux.Get("/readyz", opts.Health.ReadinessCheck)

	for _, m := range opts.Modules {
		m.RegisterRoutes(mux)
	}

	return mux, nil
}
