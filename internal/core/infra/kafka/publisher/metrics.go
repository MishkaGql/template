package publisher

import (
	"fmt"

	"go.opentelemetry.io/otel/metric"
)

func must[T any](value T, err error) T {
	if err != nil {
		panic(fmt.Errorf("create Kafka publish metric: %w", err))
	}
	return value
}

type PublishMetrics struct {
	Duration metric.Float64Histogram
}

func newMetrics(meter metric.Meter) PublishMetrics {
	return PublishMetrics{
		Duration: must(meter.Float64Histogram(
			"messaging.publish.duration",
			metric.WithUnit("s"),
			metric.WithDescription("Длительность синхронной отправки записи в Kafka"),
		)),
	}
}
