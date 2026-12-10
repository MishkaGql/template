package trip

import (
	"context"

	"github.com/google/uuid"

	"github.com/MishkaGql/template/internal/core/domain/trip"
)

type CompletionPublisher interface {
	TripCompleted(ctx context.Context, completed *trip.Trip)
}

type CommandInbox interface {
	Claim(ctx context.Context, commandID, tripID uuid.UUID) (bool, error)
}

type Commands struct {
	trips *Service
	inbox CommandInbox
}

func NewCommands(trips *Service, inbox CommandInbox) *Commands {
	return &Commands{trips: trips, inbox: inbox}
}

func (c *Commands) CreateFromCommand(ctx context.Context, commandID uuid.UUID, input Input) (bool, error) {
	saved, err := c.trips.create(ctx, input, func(ctx context.Context, tripID uuid.UUID) (bool, error) {
		return c.inbox.Claim(ctx, commandID, tripID)
	})
	return saved != nil, err
}
