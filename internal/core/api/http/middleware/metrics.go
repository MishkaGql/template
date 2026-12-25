package middleware

import (
	"context"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/semconv/v1.43.0"

	"github.com/MishkaGql/template/internal/telemetry"
)

type HTTPMetrics struct {
	ActiveRequests  metric.Int64UpDownCounter
	RequestDuration metric.Float64Histogram
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func NewHTTPMetrics() *HTTPMetrics {
	meter := telemetry.Meter()

	return &HTTPMetrics{
		ActiveRequests: must(meter.Int64UpDownCounter("http.server.active_requests", metric.WithDescription("Запросы в обработке прямо сейчас"))),
		RequestDuration: must(meter.Float64Histogram(
			"http.server.request.duration",
			metric.WithUnit("s"),
			metric.WithDescription("Длительность HTTP-запроса"),
		)),
	}
}

func (m *HTTPMetrics) AddActiveRequest(ctx context.Context, delta int64, method, route string) {
	m.ActiveRequests.Add(ctx, delta, metric.WithAttributes(semconv.HTTPRequestMethodKey.String(method), semconv.HTTPRoute(route)))
}

func Metrics(metrics *HTTPMetrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			route := getRoutePattern(r)
			start := time.Now()

			metrics.AddActiveRequest(r.Context(), 1, r.Method, route)
			defer func() {
				metrics.AddActiveRequest(r.Context(), -1, r.Method, route)
				status := GetWrapWriter(w).Status()
				if status == 0 {
					status = http.StatusOK
				}
				metrics.RequestDuration.Record(r.Context(), time.Since(start).Seconds(), metric.WithAttributes(
					semconv.HTTPRequestMethodKey.String(r.Method),
					semconv.HTTPRoute(route),
					semconv.HTTPResponseStatusCode(status),
				))
			}()

			next.ServeHTTP(w, r)
		})
	}
}
