package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/MishkaGql/template/internal/core/tracelog"
)

func Logging(serviceName string, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			elapsed := time.Since(start).Milliseconds()

			status := GetWrapWriter(w).Status()

			level := slog.LevelInfo
			if status >= http.StatusInternalServerError {
				level = slog.LevelError
			}

			tracelog.WithTrace(r.Context(), log).
				Log(r.Context(), level,
					"request handled",
					"service", serviceName,
					"method", r.Method,
					"route", getRoutePattern(r),
					"status", status,
					"duration_ms", elapsed,
				)
		})
	}
}
