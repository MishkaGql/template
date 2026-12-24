package health

import (
	"context"
	"net/http"
	"slices"

	grpcHealth "google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	"github.com/MishkaGql/template/gen/openapi/service"
	"github.com/MishkaGql/template/internal/core/api/http/httpjson"
)

type Handler struct {
	pings []func(ctx context.Context) error
	grpc  *grpcHealth.Server
}

var _ serviceApi.ServerInterface = (*Handler)(nil)

func NewHandler(pings []func(ctx context.Context) error, grpc *grpcHealth.Server) *Handler {
	return &Handler{
		pings: pings,
		grpc:  grpc,
	}
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	health := serviceApi.HealthResponse{
		Status: serviceApi.Ok,
	}

	httpjson.SendResponse(w, health)
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	health := serviceApi.HealthResponse{}

	for ping := range slices.Values(h.pings) {
		if err := ping(r.Context()); err != nil {
			health.Status = serviceApi.Unavailable
			httpjson.Send(w, httpjson.MIMEJSON, http.StatusServiceUnavailable, health)

			h.grpc.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
			return
		}
	}

	health.Status = serviceApi.Ok
	h.grpc.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	httpjson.SendResponse(w, health)
}
