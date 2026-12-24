package repository

import (
	"github.com/MishkaGql/template/internal/core/domain/trip"
)

func toTripDomain(t TripEntity) *trip.Trip {
	return &trip.Trip{
		ID:       t.ID,
		UserID:   t.UserID,
		DriverID: t.DriverID,
		Price:    t.Price,
		Status:   trip.Status(t.Status),

		StartPoint: trip.Coordinates{
			Latitude:  t.StartLatitude,
			Longitude: t.StartLongitude,
		},
		EndPoint: trip.Coordinates{
			Latitude:  t.EndLatitude,
			Longitude: t.EndLongitude,
		},

		StartedAt:      t.StartedAt,
		FinishedAt:     t.FinishedAt,
		LastPositionAt: t.LastPositionAt,
	}
}

func toTripEntity(t *trip.Trip) TripEntity {
	return TripEntity{
		ID:       t.ID,
		UserID:   t.UserID,
		DriverID: t.DriverID,
		Price:    t.Price,
		Status:   string(t.Status),

		StartLatitude:  t.StartPoint.Latitude,
		StartLongitude: t.StartPoint.Longitude,
		EndLatitude:    t.EndPoint.Latitude,
		EndLongitude:   t.EndPoint.Longitude,

		StartedAt:      t.StartedAt,
		FinishedAt:     t.FinishedAt,
		LastPositionAt: t.LastPositionAt,
	}
}

func toPositionDomain(position PositionEntity) *trip.Position {
	return &trip.Position{
		ID:     position.ID,
		TripID: position.TripID,
		Coordinates: trip.Coordinates{
			Latitude:  position.Latitude,
			Longitude: position.Longitude,
		},
		RecordedAt: position.RecordedAt,
	}
}

func toPositionEntity(position *trip.Position) PositionEntity {
	return PositionEntity{
		ID:         position.ID,
		TripID:     position.TripID,
		Latitude:   position.Coordinates.Latitude,
		Longitude:  position.Coordinates.Longitude,
		RecordedAt: position.RecordedAt,
	}
}

func toListPositionDomain(entities []PositionEntity) []*trip.Position {
	positions := make([]*trip.Position, 0, len(entities))
	for _, entity := range entities {
		positions = append(positions, toPositionDomain(entity))
	}

	return positions
}

func toStatusHistoryEntity(h *trip.StatusHistory) StatusHistoryEntity {
	entity := StatusHistoryEntity{
		TripID:   h.TripID,
		ToStatus: string(h.ToStatus),
	}

	if h.FromStatus != nil {
		fromStatus := string(*h.FromStatus)
		entity.FromStatus = &fromStatus
	}

	return entity
}
