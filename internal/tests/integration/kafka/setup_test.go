package kafka_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/internal/config"
	setup "github.com/MishkaGql/template/internal/container"
	tripkafka "github.com/MishkaGql/template/internal/core/api/kafka/trip"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/infra/kafka/publisher"
	"github.com/MishkaGql/template/internal/core/infra/kafka/trip"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
	"github.com/MishkaGql/template/internal/core/infra/repository/trip"
	"github.com/MishkaGql/template/internal/tests/testenv/dbtest"
	"github.com/MishkaGql/template/internal/tests/testenv/kafkatest"
)

type fixture struct {
	cfg       config.BrokerConfig
	client    *kgo.Client
	admin     *kadm.Client
	trips     *tripapp.Service
	publisher *publisher.Publisher
}

type publishFunc func(context.Context, *kgo.Record) error

func (fn publishFunc) Publish(ctx context.Context, record *kgo.Record) error {
	return fn(ctx, record)
}

func newFixture(ctx context.Context, t *testing.T) *fixture {
	t.Helper()

	broker := kafkatest.Start(ctx, t)
	cfg := config.BrokerConfig{
		Brokers:               []string{broker},
		ConsumerGroup:         "trip-service",
		RequestTimeout:        3 * time.Second,
		CommandTimeout:        5 * time.Second,
		PingTimeout:           3 * time.Second,
		RecordDeliveryTimeout: 3 * time.Second,
		TripCommandsTopic:     "trip.commands.v1",
		TripEventsTopic:       "trip.events.v1",
		TripDLQTopic:          "trip.commands.v1.dlq",
	}

	client, admin := kafkatest.NewClient(ctx, t, cfg)

	dbtest.Reset(t, pool)
	repo := repository.NewRepository(pool, dbtest.QueryTimeout)
	logger := slog.New(slog.DiscardHandler)

	producer, _, err := setup.NewKafkaProducer(ctx, cfg)
	assert.NilError(t, err)
	t.Cleanup(producer.Close)

	recordPublisher := publisher.NewPublisher(producer, cfg.RequestTimeout)
	tripPublisher := kafka.NewTripPublisher(recordPublisher, cfg.TripEventsTopic, logger)

	trips := tripapp.NewService(
		repo,
		db.NewTxManager(pool, 10*time.Second),
		logger,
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

	commandClient, err := setup.NewKafkaConsumer(ctx, f.cfg)
	assert.NilError(t, err)

	commandConsumer := tripkafka.NewConsumer(
		commandClient,
		f.trips,
		publishFunc(publish),
		f.cfg,
		slog.New(slog.DiscardHandler),
	)

	pollCtx, stopPolling := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- commandConsumer.Run(pollCtx)
	}()
	t.Cleanup(func() {
		stopPolling()
		runErr := <-done

		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), f.cfg.RequestTimeout)
		defer cancel()
		closeErr := commandConsumer.Close(closeCtx)
		assert.Check(t, runErr)
		assert.Check(t, closeErr)
	})
}
