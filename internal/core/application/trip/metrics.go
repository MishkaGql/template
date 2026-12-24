package trip

import (
	"fmt"

	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/telemetry"
)

func must[T any](value T, err error) T {
	if err != nil {
		panic(fmt.Errorf("application trip metric create: %w", err))
	}
	return value
}

type Metrics struct {
	PositionsSaved metric.Int64Counter
	TripsCreated   metric.Int64Counter
	TripsCompleted metric.Int64Counter
}

func NewMetrics() *Metrics {
	meter := telemetry.Meter()

	return &Metrics{
		PositionsSaved: must(meter.Int64Counter("tripgo.positions.saved", metric.WithDescription("Сохранённые координаты поездок"))),
		TripsCreated:   must(meter.Int64Counter("tripgo.trips.created", metric.WithDescription("Созданные поездки"))),
		TripsCompleted: must(meter.Int64Counter("tripgo.trips.completed", metric.WithDescription("Завершённые поездки"))),
	}
}
