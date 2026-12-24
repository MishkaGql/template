package interceptors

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

func NewClientMetrics() metric.Float64Histogram {
	return must(telemetry.Meter().Float64Histogram(
		"rpc.client.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Длительность исходящих вызовов gRPC"),
	))
}
