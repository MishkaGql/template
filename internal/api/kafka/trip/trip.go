// Package trip consumes Kafka commands for creating trips.
package trip

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/MishkaGql/template/internal/config"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

const (
	operationProcess = "process"
	maxPollRecords   = 16
)

// Consumer processes commands from the configured trip topic.
type Consumer struct {
	client    *kgo.Client
	trips     *tripapp.Service
	publish   func(context.Context, *kgo.Record) error
	validator *validator.Validate
	cfg       config.BrokerConfig
	log       *slog.Logger
	consumed  metric.Int64Counter
	tracer    trace.Tracer
}

// NewConsumer configures command validation and metrics.
func NewConsumer(
	client *kgo.Client,
	trips *tripapp.Service,
	publish func(context.Context, *kgo.Record) error,
	cfg config.BrokerConfig,
	log *slog.Logger,
	meter metric.Meter,
	tracer trace.Tracer,
) *Consumer {
	consumed := newMetrics(meter, client, cfg)

	return &Consumer{
		client:    client,
		trips:     trips,
		publish:   publish,
		validator: validator.New(),
		cfg:       cfg,
		log:       log,
		consumed:  consumed,
		tracer:    tracer,
	}
}

// Run consumes batches until polling is cancelled or processing cannot continue.
func (c *Consumer) Run(ctx context.Context) error {
	defer c.client.AllowRebalance()

	for ctx.Err() == nil {
		fetches := c.client.PollRecords(ctx, maxPollRecords)

		if fetches.IsClientClosed() || ctx.Err() != nil {
			return nil
		}

		for _, ferr := range fetches.Errors() {
			c.log.Error("consumer trip fetch failed",
				"topic", ferr.Topic,
				"partition", ferr.Partition,
				"error", ferr.Err,
			)
		}

		partitions := make(map[int32][]*kgo.Record)
		fetches.EachPartition(func(partition kgo.FetchTopicPartition) {
			if len(partition.Records) > 0 {
				partitions[partition.Partition] = append(partitions[partition.Partition], partition.Records...)
			}
		})

		var processing sync.WaitGroup
		retries := make(chan *kgo.Record, len(partitions))
		for _, records := range partitions {
			processing.Go(func() {
				if record, err := c.processPartition(ctx, records); err != nil {
					c.log.ErrorContext(ctx, "retry Kafka partition",
						"topic", record.Topic,
						"partition", record.Partition,
						"offset", record.Offset,
						"error", err,
					)
					retries <- record
				}
			})
		}
		processing.Wait()

		close(retries)
		for record := range retries {
			c.client.SetOffsets(map[string]map[int32]kgo.EpochOffset{
				record.Topic: {record.Partition: {Epoch: record.LeaderEpoch, Offset: record.Offset}},
			})
		}
		c.client.AllowRebalance()
	}

	return nil
}

func (c *Consumer) processPartition(ctx context.Context, records []*kgo.Record) (*kgo.Record, error) {
	// Stop taking new records on shutdown and finish the active one using its own timeouts.
	workCtx := context.WithoutCancel(ctx)
	var lastProcessed *kgo.Record
	var failed *kgo.Record
	var processErr error
	for _, record := range records {
		if ctx.Err() != nil {
			break
		}
		if err := c.processRecord(workCtx, record); err != nil {
			failed = record
			processErr = fmt.Errorf("process trip command: %w", err)
			break
		}
		lastProcessed = record
	}

	if lastProcessed != nil {
		commitCtx, cancel := context.WithTimeout(workCtx, c.cfg.RecordDeliveryTimeout)
		defer cancel()
		if err := c.client.CommitRecords(commitCtx, lastProcessed); err != nil {
			return records[0], fmt.Errorf("commit trip command: %w", err)
		}
	}
	return failed, processErr
}

func (c *Consumer) processRecord(
	ctx context.Context,
	record *kgo.Record,
) error {
	ctx, span := c.tracer.Start(
		ctx,
		record.Topic+" "+operationProcess,
		trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(
			semconv.MessagingSystemKafka,
			semconv.MessagingDestinationName(record.Topic),
			semconv.MessagingOperationTypeKey.String(operationProcess),
		),
	)
	defer span.End()

	command, err := c.decodeCommand(record.Value)
	if err != nil {
		return c.sendToDLQ(ctx, record, "invalid_command", err)
	}

	commandCtx, cancel := context.WithTimeout(ctx, c.cfg.CommandTimeout)
	defer cancel()

	created, err := c.trips.CreateTripFromCommand(
		commandCtx,
		command.CommandID,
		toInput(command),
	)
	if err != nil {
		return c.sendToDLQ(ctx, record, "processing_failed", err)
	}

	result := resultDuplicate
	if created {
		result = resultOK
	}
	c.consumed.Add(ctx, 1, metric.WithAttributes(resultKey.String(result)))

	return nil
}

func (c *Consumer) decodeCommand(payload []byte) (createTripCommand, error) {
	var command createTripCommand

	if err := json.Unmarshal(payload, &command); err != nil {
		return createTripCommand{}, fmt.Errorf("decode command: %w", err)
	}

	if err := c.validator.Struct(command); err != nil {
		return createTripCommand{}, fmt.Errorf("validate command: %w", err)
	}

	return command, nil
}

func (c *Consumer) sendToDLQ(
	ctx context.Context,
	record *kgo.Record,
	reason string,
	cause error,
) error {
	span := trace.SpanFromContext(ctx)
	span.RecordError(cause)
	span.SetAttributes(semconv.ErrorType(cause))
	span.SetStatus(codes.Error, reason)

	dlqRecord := toDLQRecord(
		record,
		c.cfg.TripDLQTopic,
		reason,
		cause,
	)

	if err := c.publish(ctx, dlqRecord); err != nil {
		return fmt.Errorf("publish command to DLQ: %w", err)
	}

	c.consumed.Add(ctx, 1, metric.WithAttributes(resultKey.String(resultDLQ)))
	tracelog.WithTrace(ctx, c.log).ErrorContext(ctx, "trip command sent to DLQ",
		"topic", record.Topic,
		"partition", record.Partition,
		"offset", record.Offset,
		"reason", reason,
		"error", cause,
	)

	return nil
}

// Close leaves the consumer group and releases the Kafka client.
func (c *Consumer) Close(ctx context.Context) error {
	c.client.AllowRebalance()

	err := c.client.LeaveGroupContext(ctx)
	c.client.Close()

	return err
}
