package middleware

import (
	"net/http"

	"github.com/de2z/go-starter/core/requestid"
)

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestid.Header)
		if !requestid.IsValid(id) {
			id = requestid.New()
		}

		w.Header().Set(requestid.Header, id)

		next.ServeHTTP(w, r.WithContext(requestid.WithContext(r.Context(), id)))
	})
}
