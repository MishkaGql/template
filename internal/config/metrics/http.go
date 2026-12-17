package metrics

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const instrumentationName = "github.com/MishkaGql/template"

type Metrics struct {
	PositionsSaved metric.Int64Counter
	TripsCreated   metric.Int64Counter
	TripsCompleted metric.Int64Counter
	ActiveRequests metric.Int64UpDownCounter
}

func NewService(provider metric.MeterProvider) (*Metrics, error) {
	meter := provider.Meter(instrumentationName)

	created, err := meter.Int64Counter(
		"tripgo.trips.created",
		metric.WithDescription("Созданные поездки"),
	)
	if err != nil {
		return nil, err
	}

	completed, err := meter.Int64Counter(
		"tripgo.trips.completed",
		metric.WithDescription("Завершённые поездки"),
	)
	if err != nil {
		return nil, err
	}

	active, err := meter.Int64UpDownCounter(
		"http.server.active_requests",
		metric.WithDescription("Запросы в обработке прямо сейчас"),
	)
	if err != nil {
		return nil, err
	}

	saved, err := meter.Int64Counter("tripgo.positions.saved")
	if err != nil {
		return nil, err
	}
	return &Metrics{
		PositionsSaved: saved,
		TripsCreated:   created,
		TripsCompleted: completed,
		ActiveRequests: active,
	}, nil
}

func (m *Metrics) AddActiveRequest(ctx context.Context, delta int64, method, route string) {
	m.ActiveRequests.Add(ctx, delta, metric.WithAttributes(
		attribute.String("http.request.method", method),
		attribute.String("http.route", route),
	))
}
