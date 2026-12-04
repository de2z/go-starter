package router

import (
	"fmt"
	"log/slog"

	"github.com/de2z/go-starter/templates/gin/internal/handler"
	"github.com/de2z/go-starter/templates/gin/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Options struct {
	TrustedProxies []string
	Health         *handler.HealthHandler
	Logger         *slog.Logger
}

func New(opts Options) (*gin.Engine, error) {
	route := gin.New()
	route.Use(middleware.RequestID(), middleware.Logger(opts.Logger, "/healthz", "/readyz"), gin.Recovery())

	if opts.Health == nil {
		return nil, fmt.Errorf("router: health handler is required")
	}

	route.GET("/healthz", opts.Health.LivenessCheck)

	route.GET("/readyz", opts.Health.ReadinessCheck)

	err := route.SetTrustedProxies(opts.TrustedProxies)

	if err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}

	return route, nil
}
