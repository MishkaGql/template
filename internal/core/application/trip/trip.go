package trip

import (
	"context"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/google/uuid"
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

func (s *Service) CreateFromCommand(ctx context.Context, commandID uuid.UUID, input Input) (bool, error) {
	t, err := newTrip(input)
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
	t, err := newTrip(input)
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

func newTrip(input Input) (*trip.Trip, error) {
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
