package gateway

import "go.opentelemetry.io/otel/metric"

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func NewPushMetrics(meter metric.Meter) metric.Float64Histogram {
	return must(meter.Float64Histogram("rpc.client.duration", metric.WithUnit("s"), metric.WithDescription("Длительность исходящих вызовов gRPC")))
}
