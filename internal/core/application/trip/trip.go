package trip

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/MishkaGql/template/internal/config/metrics"
	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

type CompletionPublisher interface {
	TripCompleted(ctx context.Context, completed *trip.Trip)
}

type Service struct {
	completions CompletionPublisher
	repo        Repository
	tx          TxManager
	logger      *slog.Logger
	metrics     *metrics.Metrics
}

func NewService(
	repo Repository,
	tx TxManager,
	logger *slog.Logger,
	metrics *metrics.Metrics,
	publisher CompletionPublisher,
) *Service {
	return &Service{
		repo:        repo,
		tx:          tx,
		logger:      logger,
		metrics:     metrics,
		completions: publisher,
	}
}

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

func (s *Service) Create(ctx context.Context, input Input) (*trip.Trip, error) {
	t, err := newTrip(input)
	if err != nil {
		return nil, err
	}

	var saved *trip.Trip
	if err = s.tx.Do(ctx, func(ctx context.Context) error {
		saved, err = s.saveNewTrip(ctx, t)
		return err

	}); err != nil {
		return nil, err
	}

	s.recordTripCreated(ctx, saved)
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

func (s *Service) recordTripCreated(ctx context.Context, saved *trip.Trip) {
	tracelog.WithTrace(ctx, s.logger).Info("trips created",
		slog.String("trip_id", saved.ID.String()),
		slog.String("driver_id", saved.DriverID.String()),
	)
	s.metrics.TripsCreated.Add(ctx, 1)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (*trip.Trip, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Finish(ctx context.Context, id uuid.UUID) (*trip.Trip, error) {
	var saved *trip.Trip

	if err := s.tx.Do(ctx, func(ctx context.Context) error {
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

		history := &trip.StatusHistory{TripID: saved.ID, FromStatus: &from, ToStatus: saved.Status}
		return s.repo.SaveStatusHistory(ctx, history)
	}); err != nil {
		return nil, err
	}

	tracelog.WithTrace(ctx, s.logger).Info("trips completed",
		slog.String("trip_id", saved.ID.String()),
	)
	s.metrics.TripsCompleted.Add(ctx, 1)
	if s.completions != nil {
		s.completions.TripCompleted(ctx, saved)
	}

	return saved, nil
}

type PositionInput struct {
	Coords     Coordinates
	RecordedAt time.Time
}

func (s *Service) CreateTripPosition(ctx context.Context, id uuid.UUID, input PositionInput) (*trip.Position, error) {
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

func (s *Service) ListTripPositions(ctx context.Context, id uuid.UUID) ([]trip.Position, error) {
	if _, err := s.repo.Get(ctx, id); err != nil {
		return nil, err
	}

	return s.repo.ListTripPositions(ctx, id)
}
