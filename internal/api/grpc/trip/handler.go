package trip

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	tripv1 "github.com/MishkaGql/template/gen/trip/v1"
	application "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/errs"
)

//go:generate go tool mockgen -destination=mocks_test.go -package=trip github.com/MishkaGql/template/internal/core/application/trip UseCases

type Handler struct {
	tripv1.UnimplementedTripServiceServer
	service       application.UseCases
	cancelPending func(uuid.UUID)
	logger        *slog.Logger
}

func NewHandler(service application.UseCases, cancelPending func(uuid.UUID), logger *slog.Logger) *Handler {
	return &Handler{service: service, cancelPending: cancelPending, logger: logger}
}

func (h *Handler) CreateTrip(ctx context.Context, req *tripv1.CreateTripRequest) (*tripv1.Trip, error) {
	input, err := toInput(req)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}
	created, err := h.service.Create(ctx, input)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}
	return toTrip(created), nil
}

func (h *Handler) GetTrip(ctx context.Context, req *tripv1.GetTripRequest) (*tripv1.Trip, error) {
	id, err := parseID(req.GetTripId())
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}
	found, err := h.service.Get(ctx, id)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}
	return toTrip(found), nil
}

func (h *Handler) FinishTrip(ctx context.Context, req *tripv1.FinishTripRequest) (*tripv1.Trip, error) {
	id, err := parseID(req.GetTripId())
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}
	finished, err := h.service.Finish(ctx, id)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	h.cancelPending(id)
	return toTrip(finished), nil
}

func (h *Handler) AddPosition(ctx context.Context, req *tripv1.AddPositionRequest) (*tripv1.Position, error) {
	id, err := parseID(req.GetTripId())
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}
	input, err := toPositionInput(req)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}
	saved, err := h.service.CreateTripPosition(ctx, id, input)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	h.cancelPending(id)
	return toPosition(saved), nil
}

func (h *Handler) ListPositions(ctx context.Context, req *tripv1.ListPositionsRequest) (*tripv1.ListPositionsResponse, error) {
	id, err := parseID(req.GetTripId())
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	from, to := req.GetFrom(), req.GetTo()
	if (from != nil && !from.IsValid()) || (to != nil && !to.IsValid()) || req.GetLimit() < 0 ||
		(from != nil && to != nil && from.AsTime().After(to.AsTime())) {
		return nil, h.rpcError(ctx, errs.NewValidation())
	}

	positions, err := h.service.ListTripPositions(ctx, id)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	response := &tripv1.ListPositionsResponse{}
	for i := range positions {
		at := positions[i].RecordedAt
		if (from != nil && at.Before(from.AsTime())) || (to != nil && at.After(to.AsTime())) {
			continue
		}
		response.Positions = append(response.Positions, toPosition(&positions[i]))
		if len(response.Positions) == int(req.GetLimit()) {
			break
		}
	}
	return response, nil
}
