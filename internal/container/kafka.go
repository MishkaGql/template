package container

import (
	"context"
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/MishkaGql/template/internal/config"
)

func NewKafkaProducer(ctx context.Context, cfg config.BrokerConfig) (*kgo.Client, func(context.Context) error, error) {
	producer, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID("trip-service-producer"),
		kgo.ProducerBatchCompression(kgo.ZstdCompression(), kgo.SnappyCompression()),
		kgo.RecordDeliveryTimeout(cfg.RecordDeliveryTimeout),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create Kafka producer client: %w", err)
	}

	pingFn := withPingFn(cfg.PingTimeout, producer.Ping)

	if err := pingFn(ctx); err != nil {
		producer.Close()
		return nil, nil, fmt.Errorf("ping Kafka producer client: %w", err)
	}

	return producer, pingFn, nil
}

func NewKafkaConsumer(ctx context.Context, cfg config.BrokerConfig) (*kgo.Client, error) {
	consumer, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID("trip-service-consumer"),
		kgo.ConsumerGroup(cfg.ConsumerGroup),
		kgo.ConsumeTopics(cfg.TripCommandsTopic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka consumer client: %w", err)
	}

	pingFn := withPingFn(cfg.PingTimeout, consumer.Ping)

	if err := pingFn(ctx); err != nil {
		consumer.Close()
		return nil, fmt.Errorf("ping Kafka consumer client: %w", err)
	}

	return consumer, nil
}
