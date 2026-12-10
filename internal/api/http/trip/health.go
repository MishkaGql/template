package trip

import (
	"net/http"

	api "github.com/MishkaGql/template/gen/tripapi"
	"github.com/MishkaGql/template/internal/api/http/httpjson"
)

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	health := api.HealthResponse{
		Status: api.Ok,
	}

	httpjson.SendResponse(w, health)
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	health := api.HealthResponse{}

	if err := h.pingDB(r.Context()); err != nil {
		health.Status = api.Unavailable
		httpjson.Send(w, httpjson.MIMEJSON, http.StatusServiceUnavailable, health)
		return
	}

	health.Status = api.Ok
	httpjson.SendResponse(w, health)
}
