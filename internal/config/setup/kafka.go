package setup

import (
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/MishkaGql/template/internal/config"
)

func NewKafkaProducer(cfg config.BrokerConfig) (*kgo.Client, error) {
	producer, err := kgo.NewClient(kgo.SeedBrokers(cfg.Brokers...),
		kgo.RecordDeliveryTimeout(cfg.Timeout),
		kgo.ProduceRequestTimeout(cfg.Timeout),
		kgo.RequestTimeoutOverhead(cfg.Timeout),
		kgo.AllowIdempotentProduceCancellation(),
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka producer: %w", err)
	}
	return producer, nil
}
