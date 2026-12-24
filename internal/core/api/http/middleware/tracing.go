package middleware

import (
	"net/http"
	"strconv"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/MishkaGql/template/internal/telemetry"
)

func Tracing() func(http.Handler) http.Handler {
	tracer := telemetry.Tracer()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
			route := getRoutePattern(r)
			name := r.Method
			if route != "" {
				name += " " + route
			}
			ctx, span := tracer.Start(
				ctx,
				name,
				trace.WithSpanKind(trace.SpanKindServer),
				trace.WithAttributes(
					semconv.HTTPRequestMethodKey.String(r.Method),
				),
			)
			defer span.End()
			if route != "" {
				span.SetAttributes(semconv.HTTPRoute(route))
			}

			next.ServeHTTP(w, r.WithContext(ctx))

			status := GetWrapWriter(w).Status()

			span.SetAttributes(semconv.HTTPResponseStatusCode(status))

			if status >= http.StatusInternalServerError {
				span.SetAttributes(semconv.ErrorTypeKey.String(strconv.Itoa(status)))
				span.SetStatus(codes.Error, "")
			}
		})
	}
}
