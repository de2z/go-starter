package router

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/de2z/go-starter/core/requestid"
	"github.com/de2z/go-starter/core/response"
	"github.com/de2z/go-starter/templates/chi/internal/handler"
	"github.com/go-chi/chi/v5"
)

type fakeModule struct{}

func (fakeModule) RegisterRoutes(r chi.Router) {
	r.Get("/fake", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
}

func newTestRouter(t *testing.T, log *slog.Logger) http.Handler {
	t.Helper()
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h, err := New(Options{Health: handler.NewHealthHandler(nil), Logger: log})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return h
}

func findLog(t *testing.T, buf *bytes.Buffer, msg string) map[string]any {
	t.Helper()
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		m := map[string]any{}
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("parse log line: %v\n%s", err, line)
		}
		if m["msg"] == msg {
			return m
		}
	}
	t.Fatalf("log %q not found in:\n%s", msg, buf.String())
	return nil
}

func TestNew_HealthzRoute(t *testing.T) {
	mux := newTestRouter(t, nil)

	w := httptest.NewRecorder()

	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("GET /healthz status = %d, want = %d", w.Code, http.StatusOK)
	}
}

func TestNew_ReadyzRoute(t *testing.T) {
	mux := newTestRouter(t, nil)

	w := httptest.NewRecorder()

	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("GET /readyz status = %d, want = %d", w.Code, http.StatusOK)
	}
}

func TestNew_UnknownRoute(t *testing.T) {
	mux := newTestRouter(t, nil)

	w := httptest.NewRecorder()

	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/unknown", nil))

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

func TestNew_NilHealth(t *testing.T) {
	mux, err := New(Options{
		Health: nil,
	})

	if err == nil {
		t.Fatal("New() error = nil, want error for nil health handler")
	}
	if !strings.Contains(err.Error(), "health handler") {
		t.Errorf("New() error = %v, want mention of health handler", err)
	}
	if mux != nil {
		t.Errorf("New() router = %v, want nil", mux)
	}
}

func TestNew_SetsRequestIDHeader(t *testing.T) {
	mux := newTestRouter(t, nil)

	w := httptest.NewRecorder()

	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Header().Get(requestid.Header) == "" {
		t.Fatalf("X-Request-ID header is empty, want Request ID middleware to set it")
	}
}

func TestNew_MethodNotAllowed(t *testing.T) {
	mux := newTestRouter(t, nil)

	w := httptest.NewRecorder()

	mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/healthz", nil))

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("Status code = %d, want = %d", w.Code, http.StatusMethodNotAllowed)
	}

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if res.Error == nil || res.Error.Code != response.CodeMethodNotAllowed {
		t.Errorf("error = %+v, want code %q", res.Error, response.CodeMethodNotAllowed)
	}
}

func TestNew_PanicLoggedAs500(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	mux := newTestRouter(t, log)

	mux.(chi.Router).Get("/panic", func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	w := httptest.NewRecorder()

	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/panic", nil))

	if w.Code != 500 {
		t.Errorf("Code = %v, want = 500", w.Code)
	}

	entry := findLog(t, &buf, "http request")

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if res.Error == nil || res.Error.Code != response.CodeInternal {
		t.Errorf("error = %+v, want code %q", res.Error, response.CodeInternal)
	}

	if entry["status"] != float64(500) {
		t.Errorf("Status = %v, want = %v", entry["status"], float64(500))
	}

	if entry["level"] != "ERROR" {
		t.Errorf("Level = %s, want = %s", entry["level"], "ERROR")
	}
}

func TestNew_LogsRoutePattern(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	mux := newTestRouter(t, log)

	mux.(chi.Router).Get("/items/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	w := httptest.NewRecorder()

	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items/42", nil))

	entry := findLog(t, &buf, "http request")

	if entry["route"] != "/items/{id}" {
		t.Errorf("Route = %s, want = %s", entry["route"], "/items/{id}")
	}

	if entry["path"] != "/items/42" {
		t.Errorf("Route = %s, want = %s", entry["path"], "/items/42")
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
