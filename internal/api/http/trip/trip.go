package trip

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/MishkaGql/template/gen/openapi/trip/v1"
	"github.com/MishkaGql/template/internal/api/http/httpjson"
)

type Handler struct {
	cancelPending func(uuid.UUID)
	service       Service
	pingDB        func(context.Context) error
	logger        *slog.Logger
}

var _ tripv1.ServerInterface = (*Handler)(nil)

func NewHandler(
	service Service,
	pingDB func(context.Context) error,
	logger *slog.Logger,
	cancelPending func(uuid.UUID),
) *Handler {
	return &Handler{
		cancelPending: cancelPending,
		service:       service,
		pingDB:        pingDB,
		logger:        logger,
	}
}

func (h *Handler) CreateTrip(
	w http.ResponseWriter,
	r *http.Request,
	_ tripv1.CreateTripParams,
) {
	var request tripv1.TripData

	if err := httpjson.Parse(r, &request); err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	output, err := h.service.CreateTrip(r.Context(), toTripInput(request))
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	w.Header().Set("Location", r.URL.Path+"/"+output.ID.String())
	httpjson.Send(w, httpjson.MIMEJSON, http.StatusCreated, toTripResponse(output))
}

func (h *Handler) GetTrip(w http.ResponseWriter, r *http.Request, tripID tripv1.TripID) {
	output, err := h.service.GetTrip(r.Context(), tripID)
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	httpjson.SendResponse(w, toTripResponse(output))
}

func (h *Handler) FinishTrip(w http.ResponseWriter, r *http.Request, tripID tripv1.TripID) {
	output, err := h.service.FinishTrip(r.Context(), tripID)
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	h.cancelPending(tripID)
	httpjson.SendResponse(w, toTripResponse(output))
}

func (h *Handler) ListTripPositions(w http.ResponseWriter, r *http.Request, tripID tripv1.TripID) {
	positions, err := h.service.ListPositions(r.Context(), tripID)
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	httpjson.SendResponse(w, toPositionsResponse(positions))
}

func (h *Handler) CreateTripPosition(w http.ResponseWriter, r *http.Request, tripID tripv1.TripID) {
	var request tripv1.PositionData

	if err := httpjson.Parse(r, &request); err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	position, err := h.service.CreatePosition(r.Context(), tripID, toPositionInput(request))
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	h.cancelPending(tripID)
	httpjson.Send(w, httpjson.MIMEJSON, http.StatusCreated, toPositionResponse(position))
}
