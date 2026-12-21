package trip

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/MishkaGql/template/internal/core/domain/trip"
)

type Coordinates struct {
	Latitude  float64
	Longitude float64
}

type Input struct {
	UserID     uuid.UUID
	DriverID   uuid.UUID
	Price      int64
	StartPoint Coordinates
	EndPoint   Coordinates
}

func (s *Service) CreateTripFromCommand(ctx context.Context, commandID uuid.UUID, input Input) (bool, error) {
	t, err := s.newTrip(input)
	if err != nil {
		return false, err
	}

	var saved *trip.Trip
	var inserted bool

	if err := s.tx.Do(ctx, func(ctx context.Context) error {
		var err error

		inserted, err = s.repo.InsertProcessedCommand(ctx, commandID, t.ID)
		if err != nil || !inserted {
			return err
		}

		saved, err = s.saveNewTrip(ctx, t)
		return err
	}); err != nil {
		return false, err
	}

	if inserted {
		s.metrics.TripsCreated.Add(ctx, 1)
		s.traceLog(ctx, saved).Info("trip created")
	}

	return inserted, nil
}

func (s *Service) CreateTrip(ctx context.Context, input Input) (*trip.Trip, error) {
	t, err := s.newTrip(input)
	if err != nil {
		return nil, err
	}

	var saved *trip.Trip
	if err := s.tx.Do(ctx, func(ctx context.Context) error {
		var err error

		saved, err = s.saveNewTrip(ctx, t)
		return err
	}); err != nil {
		return nil, err
	}

	s.metrics.TripsCreated.Add(ctx, 1)
	s.traceLog(ctx, saved).Info("trip created")

	return saved, nil
}

func (s *Service) newTrip(input Input) (*trip.Trip, error) {
	return trip.New(
		input.UserID,
		input.DriverID,
		input.Price,
		trip.Coordinates(input.StartPoint),
		trip.Coordinates(input.EndPoint),
	)
}

func (s *Service) saveNewTrip(ctx context.Context, t *trip.Trip) (*trip.Trip, error) {
	saved, err := s.repo.Create(ctx, t)
	if err != nil {
		return nil, err
	}

	history := &trip.StatusHistory{TripID: saved.ID, ToStatus: saved.Status}
	if err := s.repo.SaveStatusHistory(ctx, history); err != nil {
		return nil, err
	}

	return saved, nil
}

func (s *Service) FinishTrip(ctx context.Context, id uuid.UUID) (*trip.Trip, error) {
	var saved *trip.Trip

	if err := s.tx.Do(ctx, func(ctx context.Context) error {
		var err error

		t, err := s.repo.GetForUpdate(ctx, id)
		if err != nil {
			return err
		}

		from := t.Status
		if err := t.Complete(time.Now()); err != nil {
			return err
		}

		saved, err = s.repo.Finish(ctx, t)
		if err != nil {
			return err
		}

		history := &trip.StatusHistory{
			TripID:     saved.ID,
			FromStatus: &from,
			ToStatus:   saved.Status,
		}
		return s.repo.SaveStatusHistory(ctx, history)
	}); err != nil {
		return nil, err
	}

	s.metrics.TripsCompleted.Add(ctx, 1)
	s.traceLog(ctx, saved).Info("trip completed")

	s.completions.TripCompleted(ctx, saved)

	return saved, nil
}

func (s *Service) GetTrip(ctx context.Context, id uuid.UUID) (*trip.Trip, error) {
	return s.repo.Get(ctx, id)
}
