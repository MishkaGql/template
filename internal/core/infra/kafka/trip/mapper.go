package kafka

import (
	"time"

	"github.com/google/uuid"

	"github.com/MishkaGql/template/internal/core/domain/trip"
)

func toTripCompletedEvent(t *trip.Trip) TripCompletedEvent {
	return TripCompletedEvent{
		EventID:    uuid.New(),
		EventType:  tripCompleted,
		TripID:     t.ID,
		UserID:     t.UserID,
		DriverID:   t.DriverID,
		Price:      t.Price,
		StartedAt:  t.StartedAt.UTC(),
		FinishedAt: t.FinishedAt.UTC(),
		OccurredAt: time.Now().UTC(),
	}
}
