package kafka_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"gotest.tools/v3/assert"
)

func TestTripLifecycle_PublishesCompletion(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()

	f := newFixture(ctx, t)
	f.startConsumer(ctx, t, f.publisher.Publish)

	first := f.commandRecord(t, "first")
	duplicate := f.commandRecord(t, "first")
	broken := f.commandRecord(t, "next")
	broken.Value = []byte("{")
	last := f.commandRecord(t, "next")

	results := f.client.ProduceSync(ctx, first, duplicate, broken, last)
	assert.NilError(t, results.FirstErr())

	f.waitForCommit(ctx, t, last)

	var tripCount, commandCount int
	assert.NilError(t, pool.QueryRow(ctx, "SELECT count(*) FROM trips").Scan(&tripCount))
	assert.NilError(t, pool.QueryRow(ctx, "SELECT count(*) FROM processed_commands").Scan(&commandCount))
	assert.Equal(t, tripCount, 2)
	assert.Equal(t, commandCount, 2)

	var finishedID uuid.UUID
	assert.NilError(t, pool.QueryRow(ctx, "SELECT id FROM trips WHERE driver_id = $1", string(first.Key)).Scan(&finishedID))

	finished, err := f.trips.FinishTrip(ctx, finishedID)
	assert.NilError(t, err)

	polled := f.readResults(ctx, t)

	dead := polled[f.cfg.TripDLQTopic]
	assert.DeepEqual(t, dead.Value, broken.Value)
	assert.DeepEqual(t, dead.Key, broken.Key)
	assert.Equal(t, recordHeader(dead, "dlq.reason"), "invalid_command")
	assert.Assert(t, recordHeader(dead, "dlq.error") != "")
	assert.Equal(t, recordHeader(dead, "content-type"), "application/json")
	assert.Equal(t, recordHeader(dead, "dlq.original_partition"), fmt.Sprint(broken.Partition))
	occurredAt, err := time.Parse(time.RFC3339Nano, recordHeader(dead, "dlq.occurred_at"))
	assert.NilError(t, err)
	assert.Assert(t, !occurredAt.IsZero())
	assert.Equal(t, recordHeader(dead, "dlq.original_topic"), broken.Topic)
	assert.Equal(t, recordHeader(dead, "dlq.original_offset"), fmt.Sprint(broken.Offset))

	event := polled[f.cfg.TripEventsTopic]
	var body struct {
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
	assert.NilError(t, json.Unmarshal(event.Value, &body))
	assert.Equal(t, string(event.Key), finishedID.String())
	assert.Equal(t, body.TripID, finishedID)
	assert.Assert(t, body.EventID != uuid.Nil)
	assert.Equal(t, body.EventType, "trip.completed")
	assert.Equal(t, recordHeader(event, "event_type"), body.EventType)
	assert.Equal(t, recordHeader(event, "content-type"), "application/json")
	assert.Equal(t, body.UserID, finished.UserID)
	assert.Equal(t, body.DriverID, finished.DriverID)
	assert.Equal(t, body.Price, finished.Price)
	assert.Equal(t, body.StartedAt, finished.StartedAt.UTC())
	assert.Assert(t, !body.OccurredAt.Before(body.FinishedAt))
	assert.Equal(t, body.FinishedAt, finished.FinishedAt.UTC())
	assert.Equal(t, recordHeader(event, "event_id"), body.EventID.String())
}

func TestConsumer_ProcessesNextCommand_AfterDLQPublishFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	f := newFixture(ctx, t)
	var attempts atomic.Int32
	f.startConsumer(ctx, t, func(ctx context.Context, record *kgo.Record) error {
		if attempts.Add(1) == 1 {
			return errors.New("broker unavailable")
		}
		return f.publisher.Publish(ctx, record)
	})

	broken := f.commandRecord(t, "first")
	broken.Value = []byte("{")
	next := f.commandRecord(t, "next")
	assert.NilError(t, f.client.ProduceSync(ctx, broken, next).FirstErr())
	f.waitForCommit(ctx, t, next)

	assert.Equal(t, attempts.Load(), int32(2))
	var trips int
	err := pool.QueryRow(ctx, "SELECT count(*) FROM trips WHERE driver_id = $1", string(next.Key)).Scan(&trips)
	assert.NilError(t, err)
	assert.Equal(t, trips, 1)
}
