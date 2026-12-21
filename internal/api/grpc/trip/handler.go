package trip

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/MishkaGql/template/gen/proto/trip/v1"
	"github.com/MishkaGql/template/internal/core/errs"
)

type Handler struct {
	tripv1.UnimplementedTripServiceServer

	service       Service
	cancelPending func(uuid.UUID)
	logger        *slog.Logger
}

func NewHandler(service Service, cancelPending func(uuid.UUID), logger *slog.Logger) *Handler {
	return &Handler{service: service, cancelPending: cancelPending, logger: logger}
}

func (h *Handler) CreateTrip(ctx context.Context, req *tripv1.TripData) (*tripv1.Trip, error) {
	created, err := h.service.CreateTrip(ctx, toInput(req))
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	return toTrip(created), nil
}

func (h *Handler) GetTrip(ctx context.Context, req *tripv1.GetTripRequest) (*tripv1.Trip, error) {
	id := uuid.MustParse(req.TripId)

	found, err := h.service.GetTrip(ctx, id)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	return toTrip(found), nil
}

func (h *Handler) FinishTrip(ctx context.Context, req *tripv1.FinishTripRequest) (*tripv1.Trip, error) {
	id := uuid.MustParse(req.GetTripId())

	finished, err := h.service.FinishTrip(ctx, id)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	h.cancelPending(id)
	return toTrip(finished), nil
}

func (h *Handler) AddPosition(ctx context.Context, req *tripv1.AddPositionRequest) (*tripv1.Position, error) {
	id := uuid.MustParse(req.GetTripId())

	if !req.GetRecordedAt().IsValid() {
		return nil, h.rpcError(ctx, errs.NewValidation())
	}

	saved, err := h.service.CreatePosition(ctx, id, toPositionInput(req))
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	h.cancelPending(id)
	return toPosition(saved), nil
}

func (h *Handler) ListPositions(ctx context.Context, req *tripv1.ListPositionsRequest) (*tripv1.ListPositionsResponse, error) {
	id := uuid.MustParse(req.GetTripId())

	from, to := req.GetFrom(), req.GetTo()
	if (from != nil && !from.IsValid()) || (to != nil && !to.IsValid()) || req.GetLimit() < 0 ||
		(from != nil && to != nil && from.AsTime().After(to.AsTime())) {
		return nil, h.rpcError(ctx, errs.NewValidation())
	}

	positions, err := h.service.ListPositions(ctx, id)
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
