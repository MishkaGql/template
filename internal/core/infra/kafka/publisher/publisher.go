package publisher

import (
	"context"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/MishkaGql/template/internal/telemetry"
)

const operationSend = "send"

type Publisher struct {
	client         *kgo.Client
	publishTimeout time.Duration
	metrics        metrics
	tracer         trace.Tracer
}

func NewPublisher(
	client *kgo.Client,
	publishTimeout time.Duration,
) *Publisher {
	return &Publisher{
		client:         client,
		publishTimeout: publishTimeout,
		metrics:        newMetrics(),
		tracer:         telemetry.Tracer(),
	}
}

func (p *Publisher) Publish(ctx context.Context, record *kgo.Record) error {
	ctx, cancel := context.WithTimeout(ctx, p.publishTimeout)
	defer cancel()

	ctx, span := p.tracer.Start(
		ctx,
		record.Topic+" "+operationSend,
		trace.WithSpanKind(trace.SpanKindProducer),
		trace.WithAttributes(
			semconv.MessagingSystemKafka,
			semconv.MessagingDestinationName(record.Topic),
			semconv.MessagingOperationTypeKey.String(operationSend),
		),
	)
	defer span.End()

	start := time.Now()
	err := p.client.ProduceSync(ctx, record).FirstErr()
	elapsed := time.Since(start).Seconds()

	p.metrics.Duration.Record(
		ctx,
		elapsed,
		metric.WithAttributes(semconv.MessagingDestinationName(record.Topic)),
	)

	if err != nil {
		span.RecordError(err)
		span.SetAttributes(semconv.ErrorType(err))
		span.SetStatus(codes.Error, "publish failed")
	}

	return err
}
