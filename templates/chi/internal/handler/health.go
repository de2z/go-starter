package handler

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/de2z/go-starter/core/response"
	"github.com/de2z/go-starter/templates/chi/internal/respond"
)

type HealthHandler struct {
	shuttingDown atomic.Bool
	db           Pinger
}

type Pinger interface {
	Ping(ctx context.Context) error
}

func NewHealthHandler(db Pinger) *HealthHandler {
	return &HealthHandler{
		db: db,
	}
}

func (h *HealthHandler) LivenessCheck(w http.ResponseWriter, r *http.Request) {
	respond.OK(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func (h *HealthHandler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	if h.shuttingDown.Load() {
		respond.Error(w, r, http.StatusServiceUnavailable, response.CodeUnavailable, "service is shutting down")
		return
	}

	if h.db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		err := h.db.Ping(ctx)

		if err != nil {
			respond.Error(w, r, http.StatusServiceUnavailable, response.CodeUnavailable, "database unavailable")
			return
		}
	}

	respond.OK(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *HealthHandler) MarkShuttingDown() {
	h.shuttingDown.Store(true)
}
