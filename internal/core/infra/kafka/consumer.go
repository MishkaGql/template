package kafka

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/config/metrics"
)

const (
	maxPollRecords = 16
	pollBackoff    = time.Second
	lagInterval    = 10 * time.Second
)

type RecordHandler interface {
	Handle(ctx context.Context, record *kgo.Record) error
}

type Consumer struct {
	client  *kgo.Client
	admin   *kadm.Client
	handler RecordHandler
	cfg     config.BrokerConfig
	logger  *slog.Logger
	lag     metric.Int64Gauge
}

func NewConsumer(cfg config.BrokerConfig, handler RecordHandler, logger *slog.Logger, meter metric.Meter) (*Consumer, error) {
	lag, err := metrics.NewConsumerLag(meter)
	if err != nil {
		return nil, err
	}
	client, err := kgo.NewClient(kgo.SeedBrokers(cfg.Brokers...),
		kgo.ConsumerGroup(cfg.Group), kgo.ConsumeTopics(cfg.CommandsTopic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()), kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(), kgo.RequestTimeoutOverhead(cfg.Timeout))
	if err != nil {
		return nil, err
	}
	return &Consumer{client: client, admin: kadm.NewClient(client), handler: handler, cfg: cfg, logger: logger, lag: lag}, nil
}

// Run stops polling when pollCtx is canceled and lets in-flight work finish under workCtx.
func (c *Consumer) Run(pollCtx, workCtx context.Context) {
	c.logger.Info("Kafka consumer started", "topic", c.cfg.CommandsTopic, "group", c.cfg.Group)
	defer c.logger.Info("Kafka consumer stopped", "topic", c.cfg.CommandsTopic, "group", c.cfg.Group)

	lagCtx, stopLag := context.WithCancel(pollCtx)
	var lag sync.WaitGroup
	lag.Go(func() { c.observeLag(lagCtx) })
	defer func() {
		stopLag()
		lag.Wait()
	}()

	for pollCtx.Err() == nil && workCtx.Err() == nil {
		fetches := c.client.PollRecords(pollCtx, maxPollRecords)
		if fetches.IsClientClosed() {
			return
		}

		fetchErrors := fetches.Errors()
		for _, fetchErr := range fetchErrors {
			if pollCtx.Err() == nil {
				c.logger.Warn("fetch Kafka records", "topic", fetchErr.Topic, "partition", fetchErr.Partition, "error", fetchErr.Err)
			}
		}
		rewind := c.process(pollCtx, workCtx, fetches.Records())
		c.client.AllowRebalance()

		if len(rewind) > 0 || len(fetchErrors) > 0 {
			timer := time.NewTimer(pollBackoff)
			select {
			case <-timer.C:
			case <-pollCtx.Done():
			}
			timer.Stop()
		}
	}
}

// process handles each partition in order and commits the successful prefix of each partition.
func (c *Consumer) process(pollCtx, workCtx context.Context, records []*kgo.Record) []*kgo.Record {
	partitions := make(map[int32][]*kgo.Record)
	for _, record := range records {
		partitions[record.Partition] = append(partitions[record.Partition], record)
	}

	type outcome struct {
		first, last, unhandled *kgo.Record
	}
	results := make(chan outcome, len(partitions))
	for _, partition := range partitions {
		go func() {
			processed := outcome{first: partition[0]}
			for _, record := range partition {
				if pollCtx.Err() != nil || workCtx.Err() != nil {
					processed.unhandled = record
					break
				}
				if err := c.handler.Handle(workCtx, record); err != nil {
					c.logger.Error("Kafka record remains uncommitted", "error", err,
						"topic", record.Topic, "partition", record.Partition, "offset", record.Offset)
					processed.unhandled = record
					break
				}
				processed.last = record
			}
			results <- processed
		}()
	}

	var first, commit, rewind []*kgo.Record
	for range partitions {
		result := <-results
		first = append(first, result.first)
		if result.last != nil {
			commit = append(commit, result.last)
		}
		if result.unhandled != nil {
			rewind = append(rewind, result.unhandled)
		}
	}

	if len(commit) > 0 {
		ctx, cancel := context.WithTimeout(workCtx, c.cfg.Timeout)
		err := c.client.CommitRecords(ctx, commit...)
		cancel()
		if err != nil {
			c.logger.Error("commit Kafka offsets", "error", err)
			rewind = first
		}
	}
	if len(rewind) > 0 && pollCtx.Err() == nil {
		offsets := make(map[int32]kgo.EpochOffset, len(rewind))
		for _, record := range rewind {
			offsets[record.Partition] = kgo.EpochOffset{Epoch: record.LeaderEpoch, Offset: record.Offset}
		}
		c.client.SetOffsets(map[string]map[int32]kgo.EpochOffset{c.cfg.CommandsTopic: offsets})
	}
	return rewind
}

func (c *Consumer) observeLag(ctx context.Context) {
	ticker := time.NewTicker(lagInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			query, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
			groups, err := c.admin.Lag(query, c.cfg.Group)
			cancel()
			group := groups[c.cfg.Group]
			if err == nil && group.Error() == nil {
				c.lag.Record(ctx, group.Lag.TotalByTopic()[c.cfg.CommandsTopic].Lag)
			}
		}
	}
}

func (c *Consumer) Close(ctx context.Context) error {
	c.client.AllowRebalance()
	err := c.client.LeaveGroupContext(ctx)
	c.client.Close()
	return err
}
