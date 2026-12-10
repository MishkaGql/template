package middleware

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/semconv/v1.43.0"
)

func Tracing(serviceName string) func(http.Handler) http.Handler {
	return otelhttp.NewMiddleware(serviceName,
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			if route := findRoutePattern(r); route != "" {
				return r.Method + " " + route
			}
			return r.Method
		}),
		otelhttp.WithMetricAttributesFn(func(r *http.Request) []attribute.KeyValue {
			if route := findRoutePattern(r); route != "" {
				return []attribute.KeyValue{semconv.HTTPRoute(route)}
			}
			return nil
		}),
	)
}
