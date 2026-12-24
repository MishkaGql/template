package positions

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/telemetry"
)

type Metrics struct {
	StaleTripChecks metric.Int64Counter
	RequestResults  metric.Int64Counter
	RequestDuration metric.Float64Histogram
}

const resultKey attribute.Key = "result"

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func NewMetrics(queueSize, activeWorkers func() int64) Metrics {
	meter := telemetry.Meter()

	queueGauge := must(meter.Int64ObservableGauge("tripgo.position_requests.queue.size", metric.WithDescription("Число запросов координат, ожидающих обработки")))
	activeGauge := must(meter.Int64ObservableGauge("tripgo.position_requests.workers.active", metric.WithDescription("Число воркеров, которые сейчас отправляют запросы координат")))
	must(meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		observer.ObserveInt64(queueGauge, queueSize())
		observer.ObserveInt64(activeGauge, activeWorkers())
		return nil
	}, queueGauge, activeGauge))
	
	return Metrics{
		StaleTripChecks: must(meter.Int64Counter("tripgo.stale_checks", metric.WithDescription("Проверки поездок с устаревшими координатами по результату постановки в очередь"))),
		RequestResults:  must(meter.Int64Counter("tripgo.position_requests", metric.WithDescription("Результаты запросов координат"))),
		RequestDuration: must(meter.Float64Histogram("tripgo.position_requests.duration", metric.WithUnit("s"), metric.WithDescription("Длительность отправки запроса координат"))),
	}
}
