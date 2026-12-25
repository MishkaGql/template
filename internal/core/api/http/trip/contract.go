package trip

import (
	"context"

	"github.com/google/uuid"

	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/domain/trip"
)

//go:generate go tool mockgen -source=contract.go -destination=mocks_test.go -package=trip

type Service interface {
	CreateTrip(ctx context.Context, input tripapp.Input) (*trip.Trip, error)

	GetTrip(ctx context.Context, id uuid.UUID) (*trip.Trip, error)

	FinishTrip(ctx context.Context, id uuid.UUID) (*trip.Trip, error)

	CreatePosition(ctx context.Context, id uuid.UUID, input tripapp.PositionInput) (*trip.Position, error)

	ListPositions(ctx context.Context, id uuid.UUID) ([]*trip.Position, error)
}
