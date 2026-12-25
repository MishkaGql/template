package trip

import (
	"time"

	"github.com/MishkaGql/template/gen/openapi/trip/v1"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/domain/trip"
)

func toTripInput(req tripv1.TripData) tripapp.Input {
	return tripapp.Input{
		UserID:   req.UserID,
		DriverID: req.DriverID,
		Price:    req.Price,

		StartPoint: tripapp.Coordinates(req.StartPoint),
		EndPoint:   tripapp.Coordinates(req.EndPoint),
	}
}

func toTripResponse(t *trip.Trip) tripv1.Trip {
	return tripv1.Trip{
		ID:       t.ID,
		UserID:   t.UserID,
		DriverID: t.DriverID,
		Price:    t.Price,
		Status:   tripv1.TripStatus(t.Status),

		StartPoint: tripv1.Coordinates(t.StartPoint),
		EndPoint:   tripv1.Coordinates(t.EndPoint),

		StartedAt:      t.StartedAt.UTC(),
		FinishedAt:     utcTime(t.FinishedAt),
		LastPositionAt: utcTime(t.LastPositionAt),
	}
}

func utcTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func toPositionInput(req tripv1.PositionData) tripapp.PositionInput {
	return tripapp.PositionInput{
		Coords:     tripapp.Coordinates(req.Coordinates),
		RecordedAt: req.RecordedAt,
	}
}

func toPositionResponse(position *trip.Position) tripv1.TripPosition {
	return tripv1.TripPosition{
		ID:          position.ID,
		TripID:      position.TripID,
		Coordinates: tripv1.Coordinates(position.Coordinates),
		RecordedAt:  position.RecordedAt.UTC(),
	}
}

func toPositionsResponse(positions []*trip.Position) tripv1.TripPositionsResponse {
	response := tripv1.TripPositionsResponse{
		Positions: make([]tripv1.TripPosition, 0, len(positions)),
	}
	for i := range positions {
		response.Positions = append(response.Positions, toPositionResponse(positions[i]))
	}

	return response
}
