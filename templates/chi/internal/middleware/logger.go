package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/de2z/go-starter/core/logger"
	"github.com/de2z/go-starter/core/requestid"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func Logger(log *slog.Logger, skipPaths ...string) func(http.Handler) http.Handler {
	if log == nil {
		log = slog.Default()
	}

	skip := make(map[string]bool)

	for _, path := range skipPaths {
		skip[path] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if skip[r.URL.Path] {
				next.ServeHTTP(w, r)
				return
			}
			start := time.Now()
			ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)

			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}
			route := ""
			if rctx := chi.RouteContext(r.Context()); rctx != nil {
				route = rctx.RoutePattern()
			}

			log.LogAttrs(r.Context(), logger.LevelForStatus(status), "http request",
				slog.String("method", r.Method),
				slog.String("route", route),
				slog.String("path", r.URL.Path),
				slog.Int("status", status),
				slog.Duration("duration", time.Since(start)),
				slog.String("ip", r.RemoteAddr),
				slog.String("request_id", requestid.FromContext(r.Context())),
				slog.Int("bytes", ww.BytesWritten()),
			)

		})
	}
}
