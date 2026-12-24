package trip

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/MishkaGql/template/gen/proto/trip/v1"
	"github.com/MishkaGql/template/internal/core/domain/trip"
)

type Handler struct {
	tripv1.UnsafeTripServiceServer

	service       Service
	cancelPending func(uuid.UUID)
	logger        *slog.Logger
}

func NewHandler(
	service Service,
	cancelPending func(uuid.UUID),
	log *slog.Logger,
) *Handler {
	return &Handler{
		service:       service,
		cancelPending: cancelPending,
		logger:        log,
	}
}

func (h *Handler) CreateTrip(ctx context.Context, req *tripv1.CreateTripRequest) (*tripv1.Trip, error) {
	t, err := h.service.CreateTrip(ctx, toInput(req))
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	return toTrip(t, GetStatus(t.Status)), nil
}

func (h *Handler) GetTrip(ctx context.Context, req *tripv1.GetTripRequest) (*tripv1.Trip, error) {
	id := uuid.MustParse(req.GetTripId())

	t, err := h.service.GetTrip(ctx, id)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	return toTrip(t, GetStatus(t.Status)), nil
}

func (h *Handler) FinishTrip(ctx context.Context, req *tripv1.FinishTripRequest) (*tripv1.Trip, error) {
	id := uuid.MustParse(req.GetTripId())

	t, err := h.service.FinishTrip(ctx, id)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	h.cancelPending(id)
	return toTrip(t, GetStatus(t.Status)), nil
}

func (h *Handler) AddPosition(ctx context.Context, req *tripv1.AddPositionRequest) (*tripv1.Position, error) {
	id := uuid.MustParse(req.GetTripId())

	t, err := h.service.CreatePosition(ctx, id, toPositionInput(req))
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	h.cancelPending(id)
	return toPosition(t), nil
}

func (h *Handler) ListPositions(ctx context.Context, req *tripv1.ListPositionsRequest) (*tripv1.ListPositionsResponse, error) {
	id := uuid.MustParse(req.GetTripId())

	positions, err := h.service.ListPositions(ctx, id)
	if err != nil {
		return nil, h.rpcError(ctx, err)
	}

	return &tripv1.ListPositionsResponse{
		Positions: toListPositions(positions),
	}, nil
}

func GetStatus(tripStatus trip.Status) tripv1.TripStatus {
	status := tripv1.TripStatus_TRIP_STATUS_ACTIVE

	switch tripStatus {
	case trip.StatusActive:
		status = tripv1.TripStatus_TRIP_STATUS_ACTIVE
	case trip.StatusCompleted:
		status = tripv1.TripStatus_TRIP_STATUS_COMPLETED
	}

	return status
}
