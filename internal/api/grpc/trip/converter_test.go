package trip

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	tripv1 "github.com/MishkaGql/template/gen/trip/v1"
	"github.com/MishkaGql/template/internal/core/domain/trip"
)

func TestConvertTimesAndStatus(t *testing.T) {
	var zero time.Time
	require.Nil(t, toTrip(nil))
	converted := toTrip(&trip.Trip{LastPositionAt: &zero})
	require.Equal(t, tripv1.TripStatus_TRIP_STATUS_UNSPECIFIED, converted.GetStatus())
	require.Nil(t, converted.GetStartedAt())
	require.Nil(t, converted.GetFinishedAt())
	require.Nil(t, converted.GetLastPositionAt())

	epoch := time.Unix(0, 0).UTC()
	input, err := toPositionInput(&tripv1.AddPositionRequest{
		Coordinates: &tripv1.Coordinates{}, RecordedAt: &timestamppb.Timestamp{},
	})
	require.NoError(t, err)
	require.Equal(t, epoch, input.RecordedAt)
	require.Equal(t, epoch, toTimestamp(&epoch).AsTime())
}

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }
