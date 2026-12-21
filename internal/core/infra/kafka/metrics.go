package kafka

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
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

type TripPublisherMetrics struct {
	Published metric.Int64Counter
}

func newTripPublisherMetrics(meter metric.Meter) TripPublisherMetrics {
	return TripPublisherMetrics{
		Published: must(meter.Int64Counter(
			"tripgo.events.published",
			metric.WithDescription("Результаты публикации событий о завершении поездки"),
		)),
	}
}
