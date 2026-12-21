package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/infra/kafka/publisher"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

type TripPublisher struct {
	publisher *publisher.Publisher
	topic     string
	logger    *slog.Logger
	metrics   TripPublisherMetrics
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

func NewTripPublisher(
	publisher *publisher.Publisher,
	topic string,
	logger *slog.Logger,
	meter metric.Meter,
) *TripPublisher {
	return &TripPublisher{
		publisher: publisher,
		topic:     topic,
		logger:    logger,
		metrics:   newTripPublisherMetrics(meter),
	}
}

func (p *TripPublisher) TripCompleted(ctx context.Context, t *trip.Trip) {
	ctx = context.WithoutCancel(ctx)

	event := toTripCompletedEvent(t)

	payload, err := json.Marshal(event)
	if err != nil {
		p.recordFailure(ctx, event, err)
		return
	}

	record := &kgo.Record{
		Topic: p.topic,
		Key:   []byte(t.ID.String()),
		Value: payload,
		Headers: []kgo.RecordHeader{
			{Key: "event_type", Value: []byte(event.EventType)},
			{Key: "event_id", Value: []byte(event.EventID.String())},
			{Key: "content-type", Value: []byte("application/json")},
		},
	}

	if err := p.publisher.Publish(ctx, record); err != nil {
		p.recordFailure(ctx, event, err)
		return
	}

	p.metrics.Published.Add(ctx, 1, metric.WithAttributes(
		tripPublishResultKey.String(tripPublishSuccess),
		tripPublishEventTypeKey.String(tripCompleted),
	))
}

func (p *TripPublisher) recordFailure(ctx context.Context, event TripCompletedEvent, err error) {
	p.metrics.Published.Add(ctx, 1, metric.WithAttributes(
		tripPublishResultKey.String(tripPublishError),
		tripPublishEventTypeKey.String(tripCompleted),
	))

	tracelog.WithTrace(ctx, p.logger).Error("publish trip completion",
		"error", err,
		"trip_id", event.TripID,
		"event_id", event.EventID,
	)
}
