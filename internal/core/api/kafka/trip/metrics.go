package trip

import (
	"context"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/telemetry"
)

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

const (
	resultKey       = attribute.Key("result")
	resultOK        = "ok"
	resultDuplicate = "duplicate"
	resultDLQ       = "dlq"
)

func newMetrics(client *kgo.Client, cfg config.BrokerConfig) metric.Int64Counter {
	admin := kadm.NewClient(client)
	meter := telemetry.Meter()

	must(meter.Int64ObservableGauge("tripgo.consumer.lag", metric.WithInt64Callback(
		func(ctx context.Context, observer metric.Int64Observer) error {
			ctx, cancel := context.WithTimeout(ctx, cfg.RecordDeliveryTimeout)
			defer cancel()

			groups, err := admin.Lag(ctx, cfg.ConsumerGroup)
			if err != nil {
				return nil
			}
			group := groups[cfg.ConsumerGroup]
			partitions := group.Lag[cfg.TripCommandsTopic]
			if group.Error() != nil || len(partitions) == 0 {
				return nil
			}

			var total int64
			for _, partition := range partitions {
				if partition.Err != nil {
					return nil
				}
				total += partition.Lag
			}
			observer.Observe(total)
			return nil
		},
	)))
	return must(meter.Int64Counter("tripgo.commands.consumed"))
}
