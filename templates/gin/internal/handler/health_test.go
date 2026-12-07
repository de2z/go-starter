package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/de2z/go-starter/core/response"
	"github.com/gin-gonic/gin"
)

func TestLiveness_ShuttingDown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHealthHandler()
	r := gin.New()

	r.GET("/healthz", h.LivenessCheck)

	h.MarkShuttingDown()

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = 200", w.Code)
	}
}

func TestReadiness_ShuttingDown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHealthHandler()
	r := gin.New()

	r.GET("/readyz", h.ReadinessCheck)

	h.MarkShuttingDown()

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() err = %v", err)
	}

	if res.Error == nil {
		t.Fatalf("Error was nill")
	}

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want = 503", w.Code)
	}

	if res.Error.Code != response.CodeUnavailable {
		t.Errorf("code got = %s, want = %s", res.Error.Code, response.CodeUnavailable)
	}
}

func TestLiveness_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHealthHandler()
	r := gin.New()

	r.GET("/healthz", h.LivenessCheck)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = 200", w.Code)
	}

	if w.Body.String() != `{"data":{"status":"healthy"}}` {
		t.Errorf("response got = %s, want = %s", w.Body.String(), `{"data":{"status":"healthy"}}`)
	}
}

func TestReadiness_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHealthHandler()
	r := gin.New()

	r.GET("/readyz", h.ReadinessCheck)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = 200", w.Code)
	}
}
