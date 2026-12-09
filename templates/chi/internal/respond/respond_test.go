package respond

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/de2z/go-starter/core/requestid"
	"github.com/de2z/go-starter/core/response"
)

func TestOK(t *testing.T) {
	w := httptest.NewRecorder()

	OK(w, http.StatusOK, map[string]string{"a": "b"})

	bodyTrim := strings.TrimSpace(w.Body.String())
	if bodyTrim != `{"data":{"a":"b"}}` {
		t.Errorf("TestOk = %v, want = %v", w.Body.String(), `{"data":{"a":"b"}}`)
	}

	if w.Code != http.StatusOK {
		t.Errorf("got = %d, want = %d", w.Code, http.StatusOK)
	}
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("Content-Type not application json")
	}
}

func TestError_IncludesRequestID(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/ok", nil)

	r = r.WithContext(requestid.WithContext(r.Context(), "abc"))

	Error(w, r, http.StatusNotFound, response.CodeNotFound, "item not found")

	var res response.Body

	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if res.Error == nil {
		t.Fatalf("Error was nil")
	}

	if res.Error.Code != response.CodeNotFound {
		t.Errorf("Code got = %v, want = %v", res.Error.Code, response.CodeNotFound)
	}

	if w.Code != http.StatusNotFound {
		t.Errorf("Status got = %d, want = %d", w.Code, http.StatusNotFound)
	}

	if res.Error.RequestID != "abc" {
		t.Errorf("Request ID got = %v, want = %v", res.Error.RequestID, "abc")
	}
}
