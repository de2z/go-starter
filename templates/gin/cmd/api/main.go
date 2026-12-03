package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/de2z/go-starter/core/config"
	"github.com/gin-gonic/gin"
)

var _isShuttingDown atomic.Bool

func main() {

	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if cfg.App.Env != "development" {
		gin.SetMode(gin.ReleaseMode)
	}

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
		log.Fatalf("Failed to set trusted proxies: %v", err)
	}

	ongoingCtx, stopOngoingGracefully := context.WithCancel(context.Background())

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
		log.Println("Server Starting on " + cfg.HTTP.Port)
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			servErr <- err
		}
	}()

	select {
	case err := <-servErr:
		log.Fatalf("Server failed to start: %v", err)
	case <-rootCtx.Done():
		stop()
	}

	_isShuttingDown.Store(true)
	log.Println("Received shutdown signal, shutting down")

	time.Sleep(cfg.Shutdown.DrainDelay)
	log.Println("Readiness check propagated, now waiting for ongoing request finish")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Shutdown.Period)

	defer cancel()

	err = s.Shutdown(shutdownCtx)
	stopOngoingGracefully()
	if err != nil {
		log.Println("Server forced to shutdown.")
		time.Sleep(cfg.Shutdown.HardPeriod)
		return
	}

	log.Println("Server shutdown gracefully.")

}
