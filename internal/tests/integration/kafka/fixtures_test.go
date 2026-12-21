package kafka_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/metric/noop"
	nooptrace "go.opentelemetry.io/otel/trace/noop"
	"gotest.tools/v3/assert"

	kafkatrip "github.com/MishkaGql/template/internal/api/kafka/trip"
	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/config/setup"
	application "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/infra/kafka"
	"github.com/MishkaGql/template/internal/core/infra/kafka/publisher"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
	"github.com/MishkaGql/template/internal/tests/testutil/dbtest"
	"github.com/MishkaGql/template/internal/tests/testutil/kafkatest"
)

type fixture struct {
	cfg       config.BrokerConfig
	client    *kgo.Client
	admin     *kadm.Client
	trips     *application.Service
	publisher *publisher.Publisher
}

func newFixture(ctx context.Context, t *testing.T) *fixture {
	t.Helper()

	broker := kafkatest.Start(ctx, t)
	cfg := config.BrokerConfig{
		Brokers:               []string{broker},
		CommandsGroup:         "trip-service",
		RecordDeliveryTimeout: 3 * time.Second,
		CommandTimeout:        5 * time.Second,
		TripCommandsTopic:     "trip.commands.v1",
		TripEventsTopic:       "trip.events.v1",
		TripDLQTopic:          "trip.commands.v1.dlq",
	}

	client, admin := kafkatest.NewClient(ctx, t, cfg)

	repo := dbtest.NewRepository(t, pool)
	logger := slog.New(slog.DiscardHandler)
	provider := noop.NewMeterProvider()
	meter := provider.Meter("test")

	producer, err := setup.NewKafkaProducer(cfg)
	assert.NilError(t, err)
	t.Cleanup(producer.Close)

	tracer := nooptrace.NewTracerProvider().Tracer("test")
	recordPublisher := publisher.NewPublisher(producer, cfg.RecordDeliveryTimeout, meter, tracer)
	tripPublisher := kafka.NewTripPublisher(recordPublisher, cfg.TripEventsTopic, logger, meter)

	trips := application.NewService(
		repo,
		db.NewTxManager(pool, 10*time.Second),
		logger,
		meter,
		tripPublisher,
	)

	return &fixture{
		cfg:       cfg,
		client:    client,
		admin:     admin,
		trips:     trips,
		publisher: recordPublisher,
	}
}

func (f *fixture) startConsumer(ctx context.Context, t *testing.T, publish func(context.Context, *kgo.Record) error) {
	t.Helper()

	commandClient, err := setup.NewKafkaConsumer(f.cfg)
	assert.NilError(t, err)

	commandConsumer := kafkatrip.NewConsumer(
		commandClient,
		f.trips,
		publish,
		f.cfg,
		slog.New(slog.DiscardHandler),
		noop.NewMeterProvider().Meter("test"),
		nooptrace.NewTracerProvider().Tracer("test"),
	)

	pollCtx, stopPolling := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- commandConsumer.Run(pollCtx)
	}()
	t.Cleanup(func() {
		stopPolling()
		runErr := <-done

		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), f.cfg.RecordDeliveryTimeout)
		defer cancel()
		closeErr := commandConsumer.Close(closeCtx)
		assert.Check(t, runErr)
		assert.Check(t, closeErr)
	})
}
