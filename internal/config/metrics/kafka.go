package metrics

import "go.opentelemetry.io/otel/metric"

func NewKafkaPublishDuration(meter metric.Meter) (metric.Float64Histogram, error) {
	return meter.Float64Histogram("messaging.publish.duration", metric.WithUnit("s"))
}

func NewEventsPublished(meter metric.Meter) (metric.Int64Counter, error) {
	return meter.Int64Counter("tripgo.events.published")
}

func NewCommandsConsumed(meter metric.Meter) (metric.Int64Counter, error) {
	return meter.Int64Counter("tripgo.commands.consumed")
}

func NewConsumerLag(meter metric.Meter) (metric.Int64Gauge, error) {
	return meter.Int64Gauge("tripgo.consumer.lag")
}
