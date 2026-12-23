package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/de2z/go-starter/core/requestid"
	"github.com/de2z/go-starter/core/response"
	"github.com/de2z/go-starter/templates/gin/internal/handler"
	"github.com/gin-gonic/gin"
)

type fakeModule struct{}

func (fakeModule) RegisterRoutes(r gin.IRouter) {
	r.GET("/fake", func(c *gin.Context) { c.Status(http.StatusTeapot) })
}

func TestNew_HealthzRoute(t *testing.T) {
	r, err := New(Options{
		TrustedProxies: nil,
		Health:         handler.NewHealthHandler(nil),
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
		Health:         handler.NewHealthHandler(nil),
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
		Health:         handler.NewHealthHandler(nil),
	})

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	w := httptest.NewRecorder()

	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/unknown", nil))

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal(), err = %v", err)
	}

	if res.Error == nil {
		t.Fatalf("res.Error was nil")
	}

	if w.Code != http.StatusNotFound {
		t.Errorf("GET /unknown status = %d, want 404", w.Code)
	}

	if res.Error.Code != response.CodeNotFound {
		t.Errorf("status error = %s, want = %s", res.Error.Code, response.CodeNotFound)
	}

}

func TestNew_MethodNotAllowed(t *testing.T) {
	r, err := New(Options{
		TrustedProxies: nil,
		Health:         handler.NewHealthHandler(nil),
	})

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	w := httptest.NewRecorder()

	r.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/healthz", nil))

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT /healthz status = %d, want = %d", w.Code, http.StatusMethodNotAllowed)
	}

	if allow := w.Header().Get("Allow"); !strings.Contains(allow, http.MethodGet) {
		t.Errorf("Allow header = %q, want it to contain %q", allow, http.MethodGet)
	}

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal(), err = %v", err)
	}

	if res.Error == nil || res.Error.Code != response.CodeMethodNotAllowed {
		t.Errorf("error = %+v, want code %q", res.Error, response.CodeMethodNotAllowed)
	}
}

func TestNew_InvalidTrustedProxy(t *testing.T) {
	_, err := New(Options{
		TrustedProxies: []string{"invalid"},
		Health:         handler.NewHealthHandler(nil),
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
		Health:         handler.NewHealthHandler(nil),
	})

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	w := httptest.NewRecorder()

	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Header().Get(requestid.Header) == "" {
		t.Fatalf("X-Request-ID header is empty, want Request ID middleware to set it")
	}
}

func TestNew_PanicResponse500(t *testing.T) {
	r, err := New(Options{
		Health: handler.NewHealthHandler(nil),
	})

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	r.GET("/panic", func(c *gin.Context) {
		panic("boom")
	})

	w := httptest.NewRecorder()

	req := httptest.NewRequest("GET", "/panic", nil)

	r.ServeHTTP(w, req)

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if res.Error == nil {
		t.Fatalf("res.Error was nil")
	}

	if res.Error.Code != response.CodeInternal {
		t.Errorf("status got = %s, want = %s", res.Error.Code, response.CodeInternal)

	}

	if strings.Contains(w.Body.String(), "boom") {
		t.Errorf("body leaks panic value: %s", w.Body.String())
	}

	if w.Code != http.StatusInternalServerError {
		t.Errorf("code got = %d, want = %d", w.Code, http.StatusInternalServerError)
	}

}

func TestNew_RegisterModules(t *testing.T) {
	r, err := New(Options{
		Health:  handler.NewHealthHandler(nil),
		Modules: []Module{fakeModule{}},
	})

	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/fake", nil))

	if w.Code != http.StatusTeapot {
		t.Errorf("GET /fake status = %d, want = %d", w.Code, http.StatusTeapot)
	}

	if w.Header().Get(requestid.Header) == "" {
		t.Error("GET /fake has no request ID header, module routes must get middleware")
	}
}

func TestNew_NilModule(t *testing.T) {
	r, err := New(Options{
		Health:  handler.NewHealthHandler(nil),
		Modules: []Module{nil},
	})

	if err == nil {
		t.Fatal("New() error = nil, want error for nil module")
	}

	if !strings.Contains(err.Error(), "module 0 is nil") {
		t.Errorf("New error = %v, want mention of module 0 ", err)
	}

	if r != nil {
		t.Errorf("New router = %v, want nil", r)
	}
}
