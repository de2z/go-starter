package handler

import (
	"net/http"
	"sync/atomic"

	"github.com/de2z/go-starter/core/response"
	"github.com/de2z/go-starter/templates/gin/internal/respond"
	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	shuttingDown atomic.Bool
}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) LivenessCheck(c *gin.Context) {
	respond.OK(c, http.StatusOK, gin.H{"status": "healthy"})
}

func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	if h.shuttingDown.Load() {
		respond.Error(c, http.StatusServiceUnavailable, response.CodeUnavailable, "service is shutting down")
		return
	}

	respond.OK(c, http.StatusOK, gin.H{"status": "ready"})
}

func (h *HealthHandler) MarkShuttingDown() {
	h.shuttingDown.Store(true)
}
