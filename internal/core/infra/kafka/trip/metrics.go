package kafka

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/telemetry"
)

func must[T any](value T, err error) T {
	if err != nil {
		panic(fmt.Errorf("create trip publisher metric: %w", err))
	}
	return value
}

var (
	tripPublishResultKey    = attribute.Key("result")
	tripPublishEventTypeKey = attribute.Key("event_type")
)

const (
	tripCompleted      = "trip.completed"
	tripPublishSuccess = "ok"
	tripPublishError   = "error"
)

type metrics struct {
	Published metric.Int64Counter
}

func newMetrics() metrics {
	return metrics{
		Published: must(telemetry.Meter().Int64Counter(
			"tripgo.events.published",
			metric.WithDescription("Результаты публикации событий о завершении поездки"),
		)),
	}
}
