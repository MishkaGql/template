package trip

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	api "github.com/MishkaGql/template/gen/tripapi"
	"github.com/MishkaGql/template/internal/api/http/httpjson"
)

type Handler struct {
	cancelPending func(uuid.UUID)
	service       Service
	pingDB        func(context.Context) error
	logger        *slog.Logger
}

var _ api.ServerInterface = (*Handler)(nil)

func NewHandler(service Service, pingDB func(context.Context) error, logger *slog.Logger, cancelPending func(uuid.UUID)) *Handler {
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
	_ api.CreateTripParams,
) {
	var request api.TripData

	if err := httpjson.Parse(r, &request); err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	output, err := h.service.Create(r.Context(), toInput(request))
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	w.Header().Set("Location", r.URL.Path+"/"+output.ID.String())
	httpjson.Send(w, httpjson.MIMEJSON, http.StatusCreated, toResponse(output))
}

func (h *Handler) GetTrip(w http.ResponseWriter, r *http.Request, tripID api.TripID) {
	output, err := h.service.Get(r.Context(), tripID)
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	httpjson.SendResponse(w, toResponse(output))
}

func (h *Handler) FinishTrip(w http.ResponseWriter, r *http.Request, tripID api.TripID) {
	output, err := h.service.Finish(r.Context(), tripID)
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	h.cancelPending(tripID)
	httpjson.SendResponse(w, toResponse(output))
}

func (h *Handler) ListTripPositions(w http.ResponseWriter, r *http.Request, tripID api.TripID) {
	positions, err := h.service.ListTripPositions(r.Context(), tripID)
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	httpjson.SendResponse(w, toPositionsResponse(positions))
}

func (h *Handler) CreateTripPosition(w http.ResponseWriter, r *http.Request, tripID api.TripID) {
	var request api.PositionData

	if err := httpjson.Parse(r, &request); err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	position, err := h.service.CreateTripPosition(r.Context(), tripID, toPositionInput(request))
	if err != nil {
		httpjson.SendError(r.Context(), h.logger, w, err)
		return
	}

	h.cancelPending(tripID)
	httpjson.Send(w, httpjson.MIMEJSON, http.StatusCreated, toPositionResponse(position))
}
