package publisher

import (
	"fmt"

	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/telemetry"
)

func must[T any](value T, err error) T {
	if err != nil {
		panic(fmt.Errorf("create Kafka publish metric: %w", err))
	}
	return value
}

type metrics struct {
	Duration metric.Float64Histogram
}

func newMetrics() metrics {
	return metrics{
		Duration: must(telemetry.Meter().Float64Histogram(
			"messaging.publish.duration",
			metric.WithUnit("s"),
			metric.WithDescription("Длительность синхронной отправки записи в Kafka"),
		)),
	}
}
