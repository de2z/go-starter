package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func doLogger(t *testing.T, path string, handler http.HandlerFunc) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	h := Logger(log, "/healthz")(handler)

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))

	return &buf
}

func parseLog(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	m := make(map[string]any)
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("parse log: %v\n%s", err, buf.String())
	}

	return m
}

func TestLogger_LogsRequest(t *testing.T) {
	buf := doLogger(t, "/items", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("hi"))
	})

	m := parseLog(t, buf)

	check := map[string]any{
		"method": "GET",
		"path":   "/items",
		"status": float64(201),
		"bytes":  float64(2),
		"level":  "INFO",
	}

	for key, want := range check {
		if m[key] != want {
			t.Errorf("%s = %v, want = %v", key, m[key], want)
		}
	}
}

func TestLogger_DefaultStatus200(t *testing.T) {
	buf := doLogger(t, "/items", func(w http.ResponseWriter, r *http.Request) {
	})

	m := parseLog(t, buf)

	status := m["status"]

	if status != float64(200) {
		t.Errorf("status = %v, want = %v", status, float64(200))
	}
}

func TestLogger_SkipPaths(t *testing.T) {
	buf := doLogger(t, "/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("hi"))
	})

	if buf.Len() != 0 {
		t.Errorf("buff len = %v, want = 0", buf.Len())
	}
}

func TestLogger_Level(t *testing.T) {
	buf := doLogger(t, "/fail", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("hi"))
	})
	m := parseLog(t, buf)

	level := m["level"]

	if level != "ERROR" {
		t.Errorf("Level = %s, want = ERROR", level)
	}
}
