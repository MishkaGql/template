package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redpanda"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/metric/noop"

	"github.com/MishkaGql/template/internal/api/kafka/consumer/tripcommands"
	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/config/metrics"
	application "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/infra/kafka"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
	"github.com/MishkaGql/template/internal/core/infra/repository/tests/dbtest"
)

func TestKafkaTripLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()

	rp, err := redpanda.Run(ctx, "docker.redpanda.com/redpandadata/redpanda:v25.2.4")
	testcontainers.CleanupContainer(t, rp)
	require.NoError(t, err)
	broker, err := rp.KafkaSeedBroker(ctx)
	require.NoError(t, err)

	cfg := config.BrokerConfig{
		Brokers: []string{broker}, Group: "trip-service", Timeout: 3 * time.Second, CommandTimeout: 5 * time.Second,
		CommandsTopic: "trip.commands.v1", EventsTopic: "trip.events.v1", DLQTopic: "trip.commands.v1.dlq",
	}
	client, err := kgo.NewClient(kgo.SeedBrokers(broker), kgo.ConsumeTopics(cfg.EventsTopic, cfg.DLQTopic))
	require.NoError(t, err)
	t.Cleanup(client.Close)
	admin := kadm.NewClient(client)
	topics, err := admin.CreateTopics(ctx, 1, 1, nil, cfg.CommandsTopic, cfg.EventsTopic, cfg.DLQTopic)
	require.NoError(t, err)
	require.NoError(t, topics.Error())

	repo := dbtest.NewRepository(t, pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	provider := noop.NewMeterProvider()
	serviceMetrics, err := metrics.NewService(provider)
	require.NoError(t, err)
	meter := provider.Meter("test")
	publisher, err := kafka.NewPublisher(client, cfg.Timeout, cfg.EventsTopic, logger, meter)
	require.NoError(t, err)
	trips := application.NewService(repo, db.NewPgxTxManager(pool), logger, serviceMetrics).WithCompletionPublisher(publisher)
	handler, err := tripcommands.New(application.NewCommands(trips, repo), publisher, cfg.DLQTopic, cfg.CommandTimeout, logger, meter)
	require.NoError(t, err)
	consumer, err := kafka.NewConsumer(cfg, handler, logger, meter)
	require.NoError(t, err)

	pollCtx, stopPolling := context.WithCancel(ctx)
	defer stopPolling()
	done := make(chan struct{})
	go func() {
		defer close(done)
		consumer.Run(pollCtx, ctx)
	}()
	t.Cleanup(func() {
		stopPolling()
		<-done
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		require.NoError(t, consumer.Close(closeCtx))
	})

	firstID, secondID := uuid.New(), uuid.New()
	firstDriver, secondDriver := uuid.New(), uuid.New()
	first := commandPayload(firstID, firstDriver)
	broken := []byte(`{"broken"`)
	results := client.ProduceSync(ctx,
		&kgo.Record{Topic: cfg.CommandsTopic, Key: []byte(firstDriver.String()), Value: first},
		&kgo.Record{Topic: cfg.CommandsTopic, Key: []byte(firstDriver.String()), Value: first},
		&kgo.Record{Topic: cfg.CommandsTopic, Key: []byte(secondDriver.String()), Value: broken},
		&kgo.Record{Topic: cfg.CommandsTopic, Key: []byte(secondDriver.String()), Value: commandPayload(secondID, secondDriver)},
	)
	require.NoError(t, results.FirstErr())

	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		offsets, err := admin.FetchOffsetsForTopics(ctx, cfg.Group, cfg.CommandsTopic)
		require.NoError(collect, err)
		offset, ok := offsets.Lookup(cfg.CommandsTopic, 0)
		require.True(collect, ok)
		require.Equal(collect, results[3].Record.Offset+1, offset.At)
	}, 25*time.Second, 100*time.Millisecond)

	var tripCount, commandCount int
	require.NoError(t, pool.QueryRow(ctx, "SELECT count(*) FROM trips").Scan(&tripCount))
	require.NoError(t, pool.QueryRow(ctx, "SELECT count(*) FROM processed_commands").Scan(&commandCount))
	require.Equal(t, 2, tripCount)
	require.Equal(t, 2, commandCount)

	var finishedID uuid.UUID
	require.NoError(t, pool.QueryRow(ctx, "SELECT trip_id FROM processed_commands WHERE command_id = $1", firstID).Scan(&finishedID))
	finished, err := trips.Finish(ctx, finishedID)
	require.NoError(t, err)

	polled := make(map[string]*kgo.Record)
	poll, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	for len(polled) < 2 {
		fetches := client.PollRecords(poll, 2)
		require.NoError(t, fetches.Err())
		fetches.EachRecord(func(record *kgo.Record) { polled[record.Topic] = record })
	}
	dead := polled[cfg.DLQTopic]
	require.Equal(t, broken, dead.Value)
	require.Equal(t, secondDriver.String(), string(dead.Key))
	deadHeaders := kafka.HeaderCarrier{Record: dead}
	require.Equal(t, cfg.CommandsTopic, deadHeaders.Get("dlq.original_topic"))
	require.Equal(t, fmt.Sprint(results[2].Record.Offset), deadHeaders.Get("dlq.original_offset"))

	event := polled[cfg.EventsTopic]
	var body kafka.TripCompletedEvent
	require.NoError(t, json.Unmarshal(event.Value, &body))
	require.Equal(t, finishedID.String(), string(event.Key))
	require.Equal(t, finishedID, body.TripID)
	require.Equal(t, finished.FinishedAt.UTC(), body.FinishedAt)
	eventHeaders := kafka.HeaderCarrier{Record: event}
	require.Equal(t, body.EventID.String(), eventHeaders.Get("event_id"))
}

func commandPayload(commandID, driverID uuid.UUID) []byte {
	return fmt.Appendf(nil, `{"command_id":%q,"user_id":%q,"driver_id":%q,"price":1500,
		"start_point":{"latitude":55,"longitude":83},"end_point":{"latitude":56,"longitude":84},
		"issued_at":"2026-08-24T12:00:00Z"}`, commandID, uuid.New(), driverID)
}
