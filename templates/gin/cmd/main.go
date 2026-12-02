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
	_shutdownPeriode     = 15 * time.Second
	_shutdownHardPeriode = 3 * time.Second
	_readinessDrainDelay = 0 * time.Second
)

var _isShuttingDown atomic.Bool

func main() {

	route := gin.Default()

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	route.GET("healthz", func(c *gin.Context) {
		if _isShuttingDown.Load() {
			c.Errors = append(c.Errors, &gin.Error{
				Err:  errors.New("server is shutting down"),
				Type: gin.ErrorTypePublic,
			})
			c.AbortWithStatus(http.StatusServiceUnavailable)
		}

		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	route.GET("readyz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	ongoingCtx, stopOngoingGracefully := context.WithCancel(rootCtx)

	s := http.Server{
		Addr:           ":8080",
		Handler:        route,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
		IdleTimeout:    20 * time.Second,
		BaseContext: func(_ net.Listener) context.Context {
			return ongoingCtx
		},
	}

	go func() {
		log.Println("Server Starting on :8080")
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}
	}()

	<-rootCtx.Done()
	stop()
	_isShuttingDown.Store(true)
	log.Fatalf("Recived shutdown signal, shuting down")

	time.Sleep(_readinessDrainDelay)
	log.Fatalf("Readiness check propagated, now waiting for ongoing request finish")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), _shutdownPeriode)
	defer cancel()

	err := s.Shutdown(shutdownCtx)
	stopOngoingGracefully()
	if err != nil {
		log.Println("Failed to wait for ongoing request finish, force shutdown")
		time.Sleep(_shutdownHardPeriode)
	}

	log.Println("Server shutdown gracefully.")

}
