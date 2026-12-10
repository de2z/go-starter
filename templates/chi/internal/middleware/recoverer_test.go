package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/de2z/go-starter/core/response"
)

func TestRecoverer_Returns500Json(t *testing.T) {
	var logBuf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logBuf, nil))

	h := Recoverer(log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom secret")
	}))

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want = 500", w.Code)
	}

	var res response.Body
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal error = %v", err)
	}

	if res.Error == nil || res.Error.Code != response.CodeInternal {
		t.Errorf("error =%v, want = %q", res.Error, response.CodeInternal)
	}

	if strings.Contains(w.Body.String(), "boom secret") {
		t.Errorf("body leaks panic value: %s", w.Body.String())
	}

	if !strings.Contains(logBuf.String(), "boom secret") {
		t.Errorf("log missing panic value = %s", logBuf.String())
	}
}

func TestRecoverer_NoPanicPassesThrough(t *testing.T) {
	var logBuf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logBuf, nil))

	h := Recoverer(log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want = 200", w.Code)
	}

	if w.Body.String() != "ok" {
		t.Errorf("body = %s, want = ok", w.Body.String())
	}

	if logBuf.Len() != 0 {
		t.Errorf("logBuf len = %d", logBuf.Len())
	}
}

func TestRecoverer_RepanicsAbortHandler(t *testing.T) {
	h := Recoverer(slog.New(slog.DiscardHandler))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	defer func() {
		rec := recover()
		err, ok := rec.(error)
		if !ok || !errors.Is(err, http.ErrAbortHandler) {
			t.Errorf("recover() = %v, want http.ErrAbortHandler", rec)
		}
	}()

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
}
