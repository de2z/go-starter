package router

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/de2z/go-starter/core/response"
	"github.com/de2z/go-starter/templates/gin/internal/handler"
	"github.com/de2z/go-starter/templates/gin/internal/middleware"
	"github.com/de2z/go-starter/templates/gin/internal/respond"
	"github.com/gin-gonic/gin"
)

type Module interface {
	RegisterRoutes(r gin.IRouter)
}

type Options struct {
	TrustedProxies []string
	Health         *handler.HealthHandler
	Logger         *slog.Logger
	Modules        []Module
}

func New(opts Options) (*gin.Engine, error) {
	route := gin.New()

	if opts.Health == nil {
		return nil, fmt.Errorf("router: health handler is required")
	}

	for i, m := range opts.Modules {
		if m == nil {
			return nil, fmt.Errorf("router: module %d is nil", i)
		}
	}

	route.Use(middleware.RequestID(), middleware.Logger(opts.Logger, "/healthz", "/readyz"), gin.CustomRecovery(func(c *gin.Context, err any) {
		respond.Error(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
	}))

	// Without this, a known path with the wrong method (e.g. PUT /healthz)
	// falls through to NoRoute and returns 404 instead of 405.
	route.HandleMethodNotAllowed = true

	route.NoMethod(func(c *gin.Context) {
		respond.Error(c, http.StatusMethodNotAllowed, response.CodeMethodNotAllowed, "method not allowed")
	})

	route.NoRoute(func(c *gin.Context) {
		respond.Error(c, http.StatusNotFound, response.CodeNotFound, "route not found")
	})

	route.GET("/healthz", opts.Health.LivenessCheck)

	route.GET("/readyz", opts.Health.ReadinessCheck)

	for _, m := range opts.Modules {
		m.RegisterRoutes(route)
	}

	err := route.SetTrustedProxies(opts.TrustedProxies)

	if err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}

	return route, nil
}
