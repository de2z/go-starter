package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/de2z/go-starter/core/requestid"
)

func doRequestID(t *testing.T, incomingID string) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/ok", nil)
	if incomingID != "" {
		req.Header.Set(requestid.Header, incomingID)
	}

	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(requestid.FromContext(r.Context())))
	}))

	h.ServeHTTP(w, req)

	return w
}

func TestRequestID_GeneratesWhenMissing(t *testing.T) {
	w := doRequestID(t, "")

	headerID := w.Header().Get(requestid.Header)

	if headerID == "" {
		t.Errorf("Header ID was missing")
	}

	if !requestid.IsValid(headerID) {
		t.Errorf("Header ID was invalid")
	}
}

func TestRequestID_ReusesValid(t *testing.T) {
	w := doRequestID(t, "abc-123")

	if got := w.Header().Get(requestid.Header); got != "abc-123" {
		t.Errorf("got %q, want %q", got, "abc-123")
	}
}

func TestRequestID_ReplaceInvalid(t *testing.T) {
	w := doRequestID(t, "a b")

	resHeaderID := w.Header().Get(requestid.Header)

	if !requestid.IsValid(resHeaderID) || resHeaderID == "a b" {
		t.Errorf("Header ID was not replace with valid")
	}
}

func TestRequestID_AvailableInContext(t *testing.T) {
	w := doRequestID(t, "")

	headerContextID := w.Header().Get(requestid.Header)

	if headerContextID == "" {
		t.Fatalf("Header ID was empty")
	}

	resHeaderID := w.Body.String()

	if headerContextID != resHeaderID {
		t.Errorf("Header ID response not the same with context")
	}
}
