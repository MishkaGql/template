package trip

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/MishkaGql/template/internal/core/domain/trip"
)

type PositionInput struct {
	Coords     Coordinates
	RecordedAt time.Time
}

func (s *Service) CreatePosition(
	ctx context.Context,
	id uuid.UUID,
	input PositionInput,
) (*trip.Position, error) {
	var saved *trip.Position

	if err := s.tx.Do(ctx, func(ctx context.Context) error {
		t, err := s.repo.GetForUpdate(ctx, id)
		if err != nil {
			return err
		}

		position, err := t.AddPosition(trip.Coordinates(input.Coords), input.RecordedAt)
		if err != nil {
			return err
		}

		saved, err = s.repo.CreateTripPosition(ctx, position)
		if err != nil {
			return err
		}

		return s.repo.UpdateLastPositionAt(ctx, saved)
	}); err != nil {
		return nil, err
	}

	s.metrics.PositionsSaved.Add(ctx, 1)
	return saved, nil
}

func (s *Service) ListPositions(ctx context.Context, id uuid.UUID) ([]trip.Position, error) {
	if _, err := s.repo.Get(ctx, id); err != nil {
		return nil, err
	}

	return s.repo.ListTripPositions(ctx, id)
}
