package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/de2z/go-starter/core/response"
)

type fakePinger struct {
	err error
}

func (f fakePinger) Ping(ctx context.Context) error {
	return f.err
}

func TestLiveness_ShuttingDown(t *testing.T) {

	h := NewHealthHandler(nil)
	h.MarkShuttingDown()
	w := httptest.NewRecorder()
	h.LivenessCheck(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = 200", w.Code)
	}
}

func TestReadiness_ShuttingDown(t *testing.T) {

	h := NewHealthHandler(nil)

	h.MarkShuttingDown()

	w := httptest.NewRecorder()
	h.ReadinessCheck(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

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

	h := NewHealthHandler(nil)

	w := httptest.NewRecorder()
	h.LivenessCheck(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = 200", w.Code)
	}

	bodyTrim := strings.TrimSpace(w.Body.String())

	if bodyTrim != `{"data":{"status":"healthy"}}` {
		t.Errorf("response got = %s, want = %s", w.Body.String(), `{"data":{"status":"healthy"}}`)
	}
}

func TestReadiness_OK(t *testing.T) {

	h := NewHealthHandler(nil)

	w := httptest.NewRecorder()
	h.ReadinessCheck(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = 200", w.Code)
	}
}

func TestReadiness_DBDown(t *testing.T) {

	h := NewHealthHandler(fakePinger{err: errors.New("down")})

	w := httptest.NewRecorder()
	h.ReadinessCheck(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() err = %v", err)
	}

	if res.Error == nil {
		t.Fatalf("Error was nil")
	}

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want = 503", w.Code)
	}

	if res.Error.Code != response.CodeUnavailable {
		t.Errorf("code = %s, want = %s", res.Error.Code, response.CodeUnavailable)
	}

	if strings.Contains(w.Body.String(), "down") {
		t.Errorf("body leaks internal error: %s", w.Body.String())
	}
}

func TestReadiness_DBUp(t *testing.T) {

	h := NewHealthHandler(fakePinger{})

	w := httptest.NewRecorder()
	h.ReadinessCheck(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = 200", w.Code)
	}
}

func TestLiveness_IgnoresDB(t *testing.T) {

	h := NewHealthHandler(fakePinger{err: errors.New("down")})

	w := httptest.NewRecorder()
	h.LivenessCheck(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	bodyTrim := strings.TrimSpace(w.Body.String())

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = 200", w.Code)
	}

	if bodyTrim != `{"data":{"status":"healthy"}}` {
		t.Errorf("response got = %s, want = %s", w.Body.String(), `{"data":{"status":"healthy"}}`)
	}
}
