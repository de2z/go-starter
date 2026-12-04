package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/de2z/go-starter/templates/gin/internal/handler"
	"github.com/de2z/go-starter/templates/gin/internal/middleware"
)

func TestNew_HealthzRoute(t *testing.T) {
	r, err := New(Options{
		TrustedProxies: nil,
		Health:         handler.NewHealthHandler(),
	})

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	w := httptest.NewRecorder()

	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("GET /healthz status = %d, want = %d", w.Code, http.StatusOK)
	}
}

func TestNew_ReadyzRoute(t *testing.T) {
	r, err := New(Options{
		TrustedProxies: nil,
		Health:         handler.NewHealthHandler(),
	})

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	w := httptest.NewRecorder()

	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("GET /readyz status = %d, want = %d", w.Code, http.StatusOK)
	}
}

func TestNew_UnknownRoute(t *testing.T) {
	r, err := New(Options{
		TrustedProxies: nil,
		Health:         handler.NewHealthHandler(),
	})

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	w := httptest.NewRecorder()

	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/unknown", nil))

	if w.Code != http.StatusNotFound {
		t.Errorf("GET /unknown status = %d, want 404", w.Code)
	}
}

func TestNew_InvalidTrustedProxy(t *testing.T) {
	_, err := New(Options{
		TrustedProxies: []string{"invalid"},
		Health:         handler.NewHealthHandler(),
	})

	if err == nil {
		t.Fatal("New() error = nil, want error for invalid trusted proxy")
	}
}

func TestNew_NilHealth(t *testing.T) {
	r, err := New(Options{
		TrustedProxies: nil,
		Health:         nil,
	})

	if err == nil {
		t.Fatal("New() error = nil, want error for nil health handler")
	}
	if !strings.Contains(err.Error(), "health handler") {
		t.Errorf("New() error = %v, want mention of health handler", err)
	}
	if r != nil {
		t.Errorf("New() router = %v, want nil", r)
	}
}

func TestNew_SetsRequestIDHeader(t *testing.T) {
	r, err := New(Options{
		TrustedProxies: nil,
		Health:         handler.NewHealthHandler(),
	})

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	w := httptest.NewRecorder()

	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Header().Get(middleware.HeaderRequestID) == "" {
		t.Fatalf("X-Request-ID header is empty, want Request ID middleware to set it")
	}
}
