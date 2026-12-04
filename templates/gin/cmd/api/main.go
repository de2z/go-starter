package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/de2z/go-starter/core/config"
	"github.com/de2z/go-starter/core/httpserver"
	"github.com/de2z/go-starter/core/logger"
	"github.com/de2z/go-starter/templates/gin/internal/handler"
	"github.com/de2z/go-starter/templates/gin/internal/router"
	"github.com/gin-gonic/gin"
)

func main() {

	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}

}

func run() error {
	cfg, err := config.Load()

	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if cfg.App.Env != "development" {
		gin.SetMode(gin.ReleaseMode)
	}

	log := logger.New(os.Stdout, logger.Options{
		Level:   cfg.Log.Level,
		Format:  cfg.Log.Format,
		AppName: cfg.App.Name,
		Env:     cfg.App.Env,
	})

	slog.SetDefault(log)

	handlerHealth := handler.NewHealthHandler()

	r, err := router.New(router.Options{
		TrustedProxies: cfg.HTTP.TrustedProxies,
		Health:         handlerHealth,
		Logger:         log,
	})

	if err != nil {
		return fmt.Errorf("build router: %w", err)
	}

	srv := httpserver.New(httpserver.Options{
		Addr:              net.JoinHostPort("", cfg.HTTP.Port),
		Handler:           r,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		MaxHeaderBytes:    cfg.HTTP.MaxHeaderBytes,
		ShutdownTimeout:   cfg.Shutdown.Period,
		HardPeriod:        cfg.Shutdown.HardPeriod,
		DrainDelay:        cfg.Shutdown.DrainDelay,
		Logger:            log,
		OnShutdown:        handlerHealth.MarkShuttingDown,
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return srv.Run(ctx)

}
