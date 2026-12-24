package trip

import (
	"testing"
	"time"

	"github.com/google/uuid"

	tripv1 "github.com/MishkaGql/template/gen/proto/trip/v1"
	domain "github.com/MishkaGql/template/internal/core/domain/trip"
)

func TestMapperInput(t *testing.T) {
	userID := uuid.New()
	driverID := uuid.New()
	lat, lon, price := 55.0, 83.0, int64(1450)
	input := toInput(&tripv1.CreateTripRequest{
		UserId:     userID.String(),
		DriverId:   driverID.String(),
		StartPoint: &tripv1.Coordinates{Latitude: &lat, Longitude: &lon},
		EndPoint:   &tripv1.Coordinates{Latitude: &lat, Longitude: &lon},
		Price:      &price,
	})
	if input.UserID != userID || input.DriverID != driverID || input.Price != price {
		t.Fatalf("mapped trip input = %+v", input)
	}
	if input.StartPoint.Latitude != lat || input.StartPoint.Longitude != lon ||
		input.EndPoint.Latitude != lat || input.EndPoint.Longitude != lon {
		t.Fatalf("mapped coordinates = %+v, %+v", input.StartPoint, input.EndPoint)
	}

	recordedAt := time.Date(2026, 12, 24, 10, 11, 12, 0, time.UTC)
	position := toPositionInput(&tripv1.AddPositionRequest{
		Coordinates: &tripv1.Coordinates{Latitude: &lat, Longitude: &lon},
		RecordedAt:  toTimestamp(&recordedAt),
	})
	if !position.RecordedAt.Equal(recordedAt) || position.Coords.Latitude != lat || position.Coords.Longitude != lon {
		t.Fatalf("mapped position input = %+v", position)
	}
}

func TestMapperOutputTimes(t *testing.T) {
	zero := time.Time{}
	if toTimestamp(nil) != nil || toTimestamp(&zero) != nil {
		t.Fatal("nil and zero time must map to absent timestamp")
	}

	tripID := uuid.New()
	userID := uuid.New()
	driverID := uuid.New()
	trip := &domain.Trip{
		ID:             tripID,
		UserID:         userID,
		DriverID:       driverID,
		Price:          1450,
		Status:         domain.StatusActive,
		StartedAt:      zero,
		LastPositionAt: &zero,
	}
	mapped := toTrip(trip, GetStatus(trip.Status))
	if mapped.GetStartedAt() != nil || mapped.GetFinishedAt() != nil || mapped.GetLastPositionAt() != nil {
		t.Fatalf("absent times = %v, %v, %v", mapped.StartedAt, mapped.FinishedAt, mapped.LastPositionAt)
	}
	if mapped.GetId() != tripID.String() || mapped.GetUserId() != userID.String() ||
		mapped.GetDriverId() != driverID.String() || mapped.GetPrice() != 1450 ||
		mapped.GetStatus() != tripv1.TripStatus_TRIP_STATUS_ACTIVE {
		t.Fatalf("mapped trip = %+v", mapped)
	}

	at := time.Date(2026, 12, 24, 10, 11, 12, 0, time.UTC)
	trip.StartedAt = at
	trip.FinishedAt = &at
	trip.LastPositionAt = &at
	trip.Status = domain.StatusCompleted
	mapped = toTrip(trip, GetStatus(trip.Status))
	if !mapped.GetStartedAt().AsTime().Equal(at) || !mapped.GetFinishedAt().AsTime().Equal(at) ||
		!mapped.GetLastPositionAt().AsTime().Equal(at) ||
		mapped.GetStatus() != tripv1.TripStatus_TRIP_STATUS_COMPLETED {
		t.Fatalf("mapped completed trip = %+v", mapped)
	}

	position := toPosition(&domain.Position{ID: 7, TripID: tripID, RecordedAt: zero})
	if position.GetRecordedAt() != nil || position.GetId() != 7 || position.GetTripId() != tripID.String() {
		t.Fatalf("mapped zero-time position = %+v", position)
	}
	position = toPosition(&domain.Position{ID: 7, TripID: tripID, RecordedAt: at})
	if !position.GetRecordedAt().AsTime().Equal(at) {
		t.Fatalf("mapped position time = %v", position.GetRecordedAt())
	}
}
