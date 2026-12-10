package tripcommands

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/metric/noop"
	"go.uber.org/mock/gomock"

	application "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/infra/kafka"
)

func TestHandleTripCommand(t *testing.T) {
	for _, created := range []bool{true, false} {
		t.Run(fmt.Sprintf("created=%v", created), func(t *testing.T) {
			ctrl := gomock.NewController(t)
			trips := NewMockTripCreator(ctrl)
			h := newTestHandler(t, trips, NewMockPublisher(ctrl))
			record, commandID, input := testCommand()
			trips.EXPECT().CreateFromCommand(gomock.Any(), commandID, input).Return(created, nil)
			require.NoError(t, h.Handle(t.Context(), record))
		})
	}
}

func TestDeadLetterTripCommand(t *testing.T) {
	for _, test := range []struct {
		name       string
		badJSON    bool
		publishErr error
		wantReason string
	}{
		{name: "malformed JSON", badJSON: true, wantReason: "invalid_command"},
		{name: "driver busy", wantReason: "processing_failed"},
		{name: "DLQ unavailable", badJSON: true, publishErr: errors.New("unavailable"), wantReason: "invalid_command"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			trips, dlq := NewMockTripCreator(ctrl), NewMockPublisher(ctrl)
			h := newTestHandler(t, trips, dlq)
			record, commandID, input := testCommand()
			if test.badJSON {
				record.Value = []byte(`{"broken"`)
			} else {
				trips.EXPECT().CreateFromCommand(gomock.Any(), commandID, input).
					Return(false, errs.New(trip.CodeDriverBusy, "driver busy", nil))
			}

			dlq.EXPECT().Publish(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, dead *kgo.Record) error {
				require.Equal(t, "trip.commands.v1.dlq", dead.Topic)
				require.Equal(t, record.Key, dead.Key)
				require.Equal(t, record.Value, dead.Value)
				headers := kafka.HeaderCarrier{Record: dead}
				require.Equal(t, "application/json", headers.Get("content-type"))
				require.Equal(t, test.wantReason, headers.Get("dlq.reason"))
				require.NotEmpty(t, headers.Get("dlq.error"))
				require.Equal(t, record.Topic, headers.Get("dlq.original_topic"))
				require.Equal(t, "2", headers.Get("dlq.original_partition"))
				require.Equal(t, "13", headers.Get("dlq.original_offset"))
				_, err := time.Parse(time.RFC3339Nano, headers.Get("dlq.occurred_at"))
				require.NoError(t, err)
				return test.publishErr
			})
			err := h.Handle(t.Context(), record)
			if test.publishErr != nil {
				require.ErrorIs(t, err, test.publishErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func newTestHandler(t *testing.T, trips TripCreator, dlq Publisher) *Handler {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h, err := New(trips, dlq, "trip.commands.v1.dlq", time.Second, logger, noop.NewMeterProvider().Meter("test"))
	require.NoError(t, err)
	return h
}

func testCommand() (*kgo.Record, uuid.UUID, application.Input) {
	commandID, userID, driverID := uuid.New(), uuid.New(), uuid.New()
	record := &kgo.Record{
		Topic: "trip.commands.v1", Partition: 2, Offset: 13, Key: []byte(driverID.String()),
		Headers: []kgo.RecordHeader{{Key: "content-type", Value: []byte("application/json")}},
		Value: fmt.Appendf(nil, `{"command_id":%q,"user_id":%q,"driver_id":%q,"price":0,
			"start_point":{"latitude":0,"longitude":0},"end_point":{"latitude":1,"longitude":2},
			"issued_at":"2026-08-24T12:00:00Z","new_field":true}`, commandID, userID, driverID),
	}
	return record, commandID, application.Input{UserID: userID, DriverID: driverID, EndPoint: application.Coordinates{Latitude: 1, Longitude: 2}}
}
