package tripcommands

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/MishkaGql/template/internal/config/metrics"
	application "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/infra/kafka"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

//go:generate go tool mockgen -source=handler.go -destination=mocks_test.go -package=tripcommands

type TripCreator interface {
	CreateFromCommand(ctx context.Context, commandID uuid.UUID, input application.Input) (bool, error)
}

type Publisher interface {
	Publish(ctx context.Context, record *kgo.Record) error
}

type Handler struct {
	trips    TripCreator
	dlq      Publisher
	dlqTopic string
	timeout  time.Duration
	logger   *slog.Logger
	consumed metric.Int64Counter
}

func New(trips TripCreator, dlq Publisher, dlqTopic string, timeout time.Duration, logger *slog.Logger, meter metric.Meter) (*Handler, error) {
	consumed, err := metrics.NewCommandsConsumed(meter)
	if err != nil {
		return nil, err
	}
	return &Handler{trips: trips, dlq: dlq, dlqTopic: dlqTopic, timeout: timeout, logger: logger, consumed: consumed}, nil
}

func (h *Handler) Handle(ctx context.Context, record *kgo.Record) error {
	ctx = otel.GetTextMapPropagator().Extract(ctx, kafka.HeaderCarrier{Record: record})
	ctx, span := otel.Tracer("kafka").Start(ctx, "consume", trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(attribute.String("messaging.destination.name", record.Topic)))
	defer span.End()

	command, err := decodeCommand(record.Value)
	if err != nil {
		return h.deadLetter(ctx, record, "invalid_command", err)
	}

	workCtx, cancel := context.WithTimeout(ctx, h.timeout)
	created, err := h.trips.CreateFromCommand(workCtx, command.ID, command.input())
	cancel()
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return h.deadLetter(ctx, record, "processing_failed", err)
	}

	result := "ok"
	if !created {
		result = "duplicate"
	}
	h.recordResult(ctx, result)
	return nil
}

func (h *Handler) deadLetter(ctx context.Context, original *kgo.Record, reason string, cause error) error {
	span := trace.SpanFromContext(ctx)
	span.RecordError(cause)
	span.SetStatus(codes.Error, reason)

	message := &kgo.Record{
		Topic: h.dlqTopic, Key: original.Key, Value: original.Value,
		Headers: append(slices.Clone(original.Headers),
			kgo.RecordHeader{Key: "dlq.reason", Value: []byte(reason)},
			kgo.RecordHeader{Key: "dlq.error", Value: []byte(cause.Error())},
			kgo.RecordHeader{Key: "dlq.original_topic", Value: []byte(original.Topic)},
			kgo.RecordHeader{Key: "dlq.original_partition", Value: strconv.AppendInt(nil, int64(original.Partition), 10)},
			kgo.RecordHeader{Key: "dlq.original_offset", Value: strconv.AppendInt(nil, original.Offset, 10)},
			kgo.RecordHeader{Key: "dlq.occurred_at", Value: []byte(time.Now().UTC().Format(time.RFC3339Nano))},
		),
	}
	if err := h.dlq.Publish(ctx, message); err != nil {
		return fmt.Errorf("publish dead letter: %w", err)
	}

	tracelog.WithTrace(ctx, h.logger).Error("trip command sent to DLQ", "error", cause,
		"reason", reason, "topic", original.Topic, "partition", original.Partition, "offset", original.Offset)
	h.recordResult(ctx, "dlq")
	return nil
}

func (h *Handler) recordResult(ctx context.Context, result string) {
	h.consumed.Add(ctx, 1, metric.WithAttributes(attribute.String("result", result)))
}
