package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/MishkaGql/template/internal/config/metrics"
	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

const tripCompleted = "trip.completed"

//go:generate go tool mockgen -source=publisher.go -destination=mocks_test.go -package=kafka

type RecordProducer interface {
	ProduceSync(ctx context.Context, records ...*kgo.Record) kgo.ProduceResults
}

type Publisher struct {
	client   RecordProducer
	timeout  time.Duration
	topic    string
	logger   *slog.Logger
	duration metric.Float64Histogram
	result   metric.Int64Counter
}

type TripCompletedEvent struct {
	EventID    uuid.UUID `json:"event_id"`
	EventType  string    `json:"event_type"`
	TripID     uuid.UUID `json:"trip_id"`
	UserID     uuid.UUID `json:"user_id"`
	DriverID   uuid.UUID `json:"driver_id"`
	Price      int64     `json:"price"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	OccurredAt time.Time `json:"occurred_at"`
}

func NewPublisher(client RecordProducer, timeout time.Duration, topic string, logger *slog.Logger, meter metric.Meter) (*Publisher, error) {
	duration, err := metrics.NewKafkaPublishDuration(meter)
	if err != nil {
		return nil, err
	}
	result, err := metrics.NewEventsPublished(meter)
	if err != nil {
		return nil, err
	}
	return &Publisher{client: client, timeout: timeout, topic: topic, logger: logger, duration: duration, result: result}, nil
}

func (p *Publisher) TripCompleted(ctx context.Context, t *trip.Trip) {
	// The transaction is committed even if the request has since been canceled.
	ctx = context.WithoutCancel(ctx)

	event := TripCompletedEvent{
		EventID: uuid.New(), EventType: tripCompleted, TripID: t.ID, UserID: t.UserID,
		DriverID: t.DriverID, Price: t.Price, StartedAt: t.StartedAt.UTC(),
		FinishedAt: t.FinishedAt.UTC(), OccurredAt: time.Now().UTC(),
	}
	payload, err := json.Marshal(event)
	if err == nil {
		err = p.Publish(ctx, &kgo.Record{
			Topic: p.topic, Key: []byte(t.ID.String()), Value: payload,
			Headers: []kgo.RecordHeader{
				{Key: "event_type", Value: []byte(event.EventType)},
				{Key: "event_id", Value: []byte(event.EventID.String())},
				{Key: "content-type", Value: []byte("application/json")},
			},
		})
	}

	result := "ok"
	if err != nil {
		result = "error"
		tracelog.WithTrace(ctx, p.logger).Error("publish trip completion", "error", err,
			"trip_id", t.ID, "event_id", event.EventID)
	}
	p.result.Add(ctx, 1, metric.WithAttributes(attribute.String("event_type", tripCompleted), attribute.String("result", result)))
}

func (p *Publisher) Publish(ctx context.Context, record *kgo.Record) error {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	destination := attribute.String("messaging.destination.name", record.Topic)
	ctx, span := otel.Tracer("kafka").Start(ctx, "publish", trace.WithSpanKind(trace.SpanKindProducer), trace.WithAttributes(destination))
	defer span.End()
	otel.GetTextMapPropagator().Inject(ctx, HeaderCarrier{Record: record})

	start := time.Now()
	err := p.client.ProduceSync(ctx, record).FirstErr()
	p.duration.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(destination))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "publish failed")
	}
	return err
}
