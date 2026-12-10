package trip

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	tripv1 "github.com/MishkaGql/template/gen/trip/v1"
	application "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
)

func parseID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errs.NewValidation()
	}
	return id, nil
}

func toInput(req *tripv1.CreateTripRequest) (application.Input, error) {
	userID, err := parseID(req.GetUserId())
	if err != nil {
		return application.Input{}, err
	}
	driverID, err := parseID(req.GetDriverId())
	if err != nil {
		return application.Input{}, err
	}
	if req.GetStartPoint() == nil || req.GetEndPoint() == nil {
		return application.Input{}, errs.NewValidation()
	}
	return application.Input{
		UserID: userID, DriverID: driverID, Price: req.GetPrice(),
		StartPoint: toInputCoordinates(req.GetStartPoint()), EndPoint: toInputCoordinates(req.GetEndPoint()),
	}, nil
}

func toPositionInput(req *tripv1.AddPositionRequest) (application.PositionInput, error) {
	if req.GetCoordinates() == nil || !req.GetRecordedAt().IsValid() {
		return application.PositionInput{}, errs.NewValidation()
	}
	return application.PositionInput{
		Coords: toInputCoordinates(req.GetCoordinates()), RecordedAt: req.GetRecordedAt().AsTime(),
	}, nil
}

func toInputCoordinates(point *tripv1.Coordinates) application.Coordinates {
	return application.Coordinates{Latitude: point.GetLatitude(), Longitude: point.GetLongitude()}
}

func toCoordinates(point trip.Coordinates) *tripv1.Coordinates {
	return &tripv1.Coordinates{Latitude: point.Latitude, Longitude: point.Longitude}
}

func toTimestamp(at *time.Time) *timestamppb.Timestamp {
	if at == nil || at.IsZero() {
		return nil
	}
	return timestamppb.New(*at)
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
		Id: t.ID.String(), UserId: t.UserID.String(), DriverId: t.DriverID.String(), Price: t.Price,
		StartPoint: toCoordinates(t.StartPoint), EndPoint: toCoordinates(t.EndPoint), Status: status,
		StartedAt: toTimestamp(&t.StartedAt), FinishedAt: toTimestamp(t.FinishedAt),
		LastPositionAt: toTimestamp(t.LastPositionAt),
	}
}

func toPosition(position *trip.Position) *tripv1.Position {
	return &tripv1.Position{
		Id: position.ID, TripId: position.TripID.String(), Coordinates: toCoordinates(position.Coordinates),
		RecordedAt: toTimestamp(&position.RecordedAt),
	}
}
