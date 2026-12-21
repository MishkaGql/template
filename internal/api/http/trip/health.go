package trip

import (
	"net/http"

	"github.com/MishkaGql/template/gen/openapi/trip/v1"
	"github.com/MishkaGql/template/internal/api/http/httpjson"
)

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	health := tripv1.HealthResponse{
		Status: tripv1.Ok,
	}

	httpjson.SendResponse(w, health)
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	health := tripv1.HealthResponse{}

	if err := h.pingDB(r.Context()); err != nil {
		health.Status = tripv1.Unavailable
		httpjson.Send(w, httpjson.MIMEJSON, http.StatusServiceUnavailable, health)
		return
	}

	health.Status = tripv1.Ok
	httpjson.SendResponse(w, health)
}
