package setup

import (
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/MishkaGql/template/internal/config"
)

func NewKafkaProducer(cfg config.BrokerConfig) (*kgo.Client, error) {
	producer, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID("trip-service-producer"),
		kgo.ProducerBatchCompression(kgo.ZstdCompression(), kgo.SnappyCompression()),
		kgo.RecordDeliveryTimeout(cfg.RecordDeliveryTimeout),
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka producer: %w", err)
	}

	return producer, nil
}

func NewKafkaConsumer(cfg config.BrokerConfig) (*kgo.Client, error) {
	consumer, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID("trip-service-consumer"),
		kgo.ConsumerGroup(cfg.CommandsGroup),
		kgo.ConsumeTopics(cfg.TripCommandsTopic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka consumer client: %w", err)
	}
	return consumer, nil
}
