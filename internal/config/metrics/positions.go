package metrics

import (
	"context"

	"go.opentelemetry.io/otel/metric"
)

type Positions struct {
	Checks   metric.Int64Counter
	Requests metric.Int64Counter
	Duration metric.Float64Histogram
}

func NewPositions(meter metric.Meter, queueSize, activeWorkers func() int64) (Positions, error) {
	checks, err := meter.Int64Counter("tripgo.stale_checks")
	if err != nil {
		return Positions{}, err
	}
	requests, err := meter.Int64Counter("tripgo.position_requests")
	if err != nil {
		return Positions{}, err
	}
	duration, err := meter.Float64Histogram("tripgo.position_requests.duration", metric.WithUnit("s"))
	if err != nil {
		return Positions{}, err
	}
	queueGauge, err := meter.Int64ObservableGauge("tripgo.position_requests.queue.size")
	if err != nil {
		return Positions{}, err
	}
	activeGauge, err := meter.Int64ObservableGauge("tripgo.position_requests.workers.active")
	if err != nil {
		return Positions{}, err
	}
	_, err = meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		observer.ObserveInt64(queueGauge, queueSize())
		observer.ObserveInt64(activeGauge, activeWorkers())
		return nil
	}, queueGauge, activeGauge)
	if err != nil {
		return Positions{}, err
	}
	return Positions{Checks: checks, Requests: requests, Duration: duration}, nil
}
