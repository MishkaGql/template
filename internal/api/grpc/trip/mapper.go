package trip

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/MishkaGql/template/gen/proto/trip/v1"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/domain/trip"
)

func toInput(req *tripv1.TripData) tripapp.Input {
	return tripapp.Input{
		UserID:     uuid.MustParse(req.UserId),
		DriverID:   uuid.MustParse(req.DriverId),
		Price:      *req.Price,
		StartPoint: toInputCoordinates(req.StartPoint),
		EndPoint:   toInputCoordinates(req.EndPoint),
	}
}

func toPositionInput(req *tripv1.AddPositionRequest) tripapp.PositionInput {
	return tripapp.PositionInput{
		Coords:     toInputCoordinates(req.Coordinates),
		RecordedAt: req.RecordedAt.AsTime(),
	}
}

func toTrip(t *trip.Trip) *tripv1.Trip {
	if t == nil {
		return nil
	}

	status := tripv1.TripStatus_TRIP_STATUS_UNSPECIFIED

	switch t.Status {
	case trip.StatusActive:
		status = tripv1.TripStatus_TRIP_STATUS_ACTIVE
	case trip.StatusCompleted:
		status = tripv1.TripStatus_TRIP_STATUS_COMPLETED
	}

	return &tripv1.Trip{
		Id:             t.ID.String(),
		UserId:         t.UserID.String(),
		DriverId:       t.DriverID.String(),
		Price:          t.Price,
		StartPoint:     toCoordinates(t.StartPoint),
		EndPoint:       toCoordinates(t.EndPoint),
		Status:         status,
		StartedAt:      toTimestamp(&t.StartedAt),
		FinishedAt:     toTimestamp(t.FinishedAt),
		LastPositionAt: toTimestamp(t.LastPositionAt),
	}
}

func toPosition(position *trip.Position) *tripv1.Position {
	return &tripv1.Position{
		Id:          position.ID,
		TripId:      position.TripID.String(),
		Coordinates: toCoordinates(position.Coordinates),
		RecordedAt:  toTimestamp(&position.RecordedAt),
	}
}

func toInputCoordinates(point *tripv1.Coordinates) tripapp.Coordinates {
	return tripapp.Coordinates{
		Latitude:  *point.Latitude,
		Longitude: *point.Longitude,
	}
}

func toCoordinates(point trip.Coordinates) *tripv1.Coordinates {
	return &tripv1.Coordinates{
		Latitude:  &point.Latitude,
		Longitude: &point.Longitude,
	}
}

func toTimestamp(at *time.Time) *timestamppb.Timestamp {
	if at == nil || at.IsZero() {
		return nil
	}
	return timestamppb.New(*at)
}
