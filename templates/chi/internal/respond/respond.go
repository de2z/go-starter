package respond

import (
	"encoding/json"
	"net/http"

	"github.com/de2z/go-starter/core/requestid"
	"github.com/de2z/go-starter/core/response"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	// header sudah terkirim, error tidak bisa ditangani lagi
	_ = json.NewEncoder(w).Encode(body)
}

func OK(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, response.OK(data))
}

func Error(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	id := requestid.FromContext(r.Context())
	writeJSON(w, status, response.Fail(code, message, id))
}
