package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/de2z/go-starter/core/config"
	"github.com/de2z/go-starter/core/logger"
	"github.com/gin-gonic/gin"
)

var _isShuttingDown atomic.Bool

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

	route := gin.New()

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stop()

	route.Use(gin.Logger(), gin.Recovery())

	route.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	route.GET("/readyz", func(c *gin.Context) {
		if _isShuttingDown.Load() {
			c.Errors = append(c.Errors, &gin.Error{
				Err:  errors.New("server is shutting down"),
				Type: gin.ErrorTypePublic,
			})
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	err = route.SetTrustedProxies(cfg.HTTP.TrustedProxies)

	if err != nil {
		return fmt.Errorf("set trusted proxies: %w", err)
	}

	ongoingCtx, stopOngoingGracefully := context.WithCancel(context.Background())
	defer stopOngoingGracefully()

	s := http.Server{
		Addr:              net.JoinHostPort("", cfg.HTTP.Port),
		Handler:           route,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		MaxHeaderBytes:    cfg.HTTP.MaxHeaderBytes,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		BaseContext: func(_ net.Listener) context.Context {
			return ongoingCtx
		},
	}

	servErr := make(chan error, 1)

	go func() {
		slog.Info("server starting", "addr", s.Addr)
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			servErr <- err
		}
	}()

	select {
	case err := <-servErr:
		return fmt.Errorf("start server: %w", err)
	case <-rootCtx.Done():
		stop()
	}

	_isShuttingDown.Store(true)
	slog.Info("received shutdown signal, shutting down")

	time.Sleep(cfg.Shutdown.DrainDelay)
	slog.Info("readiness check propagated, now waiting for ongoing request finish")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Shutdown.Period)

	defer cancel()

	err = s.Shutdown(shutdownCtx)
	stopOngoingGracefully()
	if err != nil {
		time.Sleep(cfg.Shutdown.HardPeriod)
		return fmt.Errorf("forced shutdown: %w", err)
	}

	slog.Info("server stopped")

	return nil
}
