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
	"github.com/de2z/go-starter/core/database"
	"github.com/de2z/go-starter/core/httpserver"
	"github.com/de2z/go-starter/core/logger"
	"github.com/de2z/go-starter/templates/gin/internal/app"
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

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stop()

	pool, err := database.Connect(ctx, database.Options{
		Host:           cfg.DB.Host,
		Port:           cfg.DB.Port,
		Name:           cfg.DB.Name,
		User:           cfg.DB.Username,
		Password:       cfg.DB.Password,
		SSLMode:        cfg.DB.SSLMode,
		MaxConns:       cfg.DB.MaxConns,
		ConnectTimeout: cfg.DB.ConnectTimeout,
	})

	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	defer pool.Close()

	log.Info("database connected", "host", cfg.DB.Host, "name", cfg.DB.Name)

	application, err := app.New(cfg, pool, log)

	if err != nil {
		return fmt.Errorf("build app: %w", err)
	}

	r, err := router.New(router.Options{
		TrustedProxies: cfg.HTTP.TrustedProxies,
		Health:         application.Health,
		Modules:        application.Modules,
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
		OnShutdown:        application.Health.MarkShuttingDown,
	})

	workerCtx, cancelWorkers := context.WithCancel(ctx)
	waitWorkers := application.StartWorkers(workerCtx)

	err = srv.Run(ctx)

	cancelWorkers()
	waitWorkers()

	return err

}
