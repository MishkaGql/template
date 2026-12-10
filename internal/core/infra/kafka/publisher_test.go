package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/metric/noop"
	"go.uber.org/mock/gomock"

	"github.com/MishkaGql/template/internal/core/domain/trip"
)

func TestPublishCompletedTrip(t *testing.T) {
	for _, brokerErr := range []error{nil, errors.New("broker unavailable")} {
		name := "success"
		if brokerErr != nil {
			name = "broker error"
		}
		t.Run(name, func(t *testing.T) {
			mock := NewMockRecordProducer(gomock.NewController(t))
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			publisher, err := NewPublisher(mock, time.Second, "trip.events.v1", logger, noop.NewMeterProvider().Meter("test"))
			require.NoError(t, err)

			finished := time.Now()
			completed := &trip.Trip{
				ID: uuid.New(), UserID: uuid.New(), DriverID: uuid.New(), Price: 400,
				StartedAt: finished.Add(-time.Hour), FinishedAt: &finished,
			}

			mock.EXPECT().ProduceSync(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, records ...*kgo.Record) kgo.ProduceResults {
				require.NoError(t, ctx.Err())
				require.Len(t, records, 1)
				record := records[0]
				require.Equal(t, "trip.events.v1", record.Topic)
				require.Equal(t, completed.ID.String(), string(record.Key))

				var event TripCompletedEvent
				require.NoError(t, json.Unmarshal(record.Value, &event))
				require.NotEqual(t, uuid.Nil, event.EventID)
				require.Equal(t, completed.ID, event.TripID)
				require.Equal(t, completed.UserID, event.UserID)
				require.Equal(t, completed.DriverID, event.DriverID)
				require.Equal(t, completed.Price, event.Price)
				require.Equal(t, "trip.completed", event.EventType)
				require.Equal(t, completed.StartedAt.UTC(), event.StartedAt)
				require.Equal(t, finished.UTC(), event.FinishedAt)
				require.False(t, event.OccurredAt.Before(event.FinishedAt))

				headers := HeaderCarrier{Record: record}
				require.Equal(t, event.EventID.String(), headers.Get("event_id"))
				require.Equal(t, event.EventType, headers.Get("event_type"))
				require.Equal(t, "application/json", headers.Get("content-type"))
				return kgo.ProduceResults{{Record: record, Err: brokerErr}}
			})
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			publisher.TripCompleted(ctx, completed)
		})
	}
}
