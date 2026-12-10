package middleware

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/de2z/go-starter/core/requestid"
	"github.com/de2z/go-starter/core/response"
	"github.com/de2z/go-starter/templates/chi/internal/respond"
)

func Recoverer(log *slog.Logger) func(http.Handler) http.Handler {
	if log == nil {
		log = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			defer func() {
				rec := recover()
				if rec == nil {
					return
				}

				if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(rec)
				}

				log.ErrorContext(r.Context(), "panic recovered", "panic", rec, "request_id", requestid.FromContext(r.Context()))

				respond.Error(w, r, http.StatusInternalServerError, response.CodeInternal, "internal server error")
			}()

			next.ServeHTTP(w, r)
		})
	}
}
