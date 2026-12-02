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

	"github.com/gin-gonic/gin"
)

const (
	_shutdownPeriod      = 15 * time.Second
	_shutdownHardPeriod  = 3 * time.Second
	_readinessDrainDelay = 0 * time.Second
)

var _isShuttingDown atomic.Bool

func main() {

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

	route.SetTrustedProxies(nil)

	ongoingCtx, stopOngoingGracefully := context.WithCancel(context.Background())

	s := http.Server{
		Addr:              ":8080",
		Handler:           route,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		MaxHeaderBytes:    1 << 20,
		IdleTimeout:       20 * time.Second,
		BaseContext: func(_ net.Listener) context.Context {
			return ongoingCtx
		},
	}

	servErr := make(chan error, 1)

	go func() {
		log.Println("Server Starting on :8080")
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

	time.Sleep(_readinessDrainDelay)
	log.Println("Readiness check propagated, now waiting for ongoing request finish")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), _shutdownPeriod)
	defer cancel()

	err := s.Shutdown(shutdownCtx)
	stopOngoingGracefully()
	if err != nil {
		log.Println("Server forced to shutdown.")
		time.Sleep(_shutdownHardPeriod)
	}

	log.Println("Server shutdown gracefully.")

}
