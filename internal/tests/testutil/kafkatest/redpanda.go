// Package kafkatest provides a disposable Kafka broker for integration tests.
package kafkatest

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redpanda"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/internal/config"
)

const image = "docker.redpanda.com/redpandadata/redpanda:v25.2.4"

// Start runs Redpanda, registers its cleanup, and returns the Kafka broker address.
func Start(ctx context.Context, t testing.TB) string {
	t.Helper()

	container, err := redpanda.Run(ctx, image)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("start test Redpanda: %v", err)
	}

	broker, err := container.KafkaSeedBroker(ctx)
	if err != nil {
		t.Fatalf("get test Kafka broker address: %v", err)
	}
	return broker
}

func NewClient(ctx context.Context, t testing.TB, cfg config.BrokerConfig) (*kgo.Client, *kadm.Client) {
	t.Helper()

	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ConsumeTopics(cfg.TripEventsTopic, cfg.TripDLQTopic),
	)
	assert.NilError(t, err)
	t.Cleanup(client.Close)

	admin := kadm.NewClient(client)
	topics, err := admin.CreateTopics(ctx, 1, 1, nil,
		cfg.TripCommandsTopic,
		cfg.TripEventsTopic,
		cfg.TripDLQTopic,
	)
	assert.NilError(t, err)
	assert.NilError(t, topics.Error())

	return client, admin
}
