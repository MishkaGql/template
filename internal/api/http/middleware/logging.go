package middleware

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/MishkaGql/template/internal/core/tracelog"
)

func Logging(serviceName string, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			rec := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(rec, r)

			status := rec.Status()
			if status == 0 {
				status = http.StatusOK
			}
			level := slog.LevelInfo
			if status >= http.StatusInternalServerError {
				level = slog.LevelError
			}

			markSpanError(r, status)

			tracelog.WithTrace(r.Context(), logger).Log(r.Context(), level, "request handled",
				slog.String("service", serviceName),
				slog.String("method", r.Method),
				slog.String("route", findRoutePattern(r)),
				slog.Int("status", status),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			)
		})
	}
}

func markSpanError(r *http.Request, status int) {
	if status < http.StatusBadRequest {
		return
	}

	span := trace.SpanFromContext(r.Context())
	if !span.IsRecording() {
		return
	}

	errorType := "http_" + strconv.Itoa(status)

	span.SetStatus(codes.Error, errorType)
	span.SetAttributes(attribute.String("error.type", errorType))
}
