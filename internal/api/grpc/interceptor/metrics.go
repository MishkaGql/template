package interceptor

import "go.opentelemetry.io/otel/metric"

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func NewServerMetrics(meter metric.Meter) metric.Float64Histogram {
	return must(meter.Float64Histogram("rpc.server.duration", metric.WithUnit("s"), metric.WithDescription("Длительность входящих вызовов gRPC")))
}
