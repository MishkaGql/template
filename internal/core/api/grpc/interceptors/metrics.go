package interceptor

import (
	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/telemetry"
)

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func NewServerMetrics() metric.Float64Histogram {
	return must(telemetry.Meter().Float64Histogram(
		"rpc.server.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Длительность входящих вызовов gRPC"),
	))
}
