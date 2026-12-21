package setup

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	api "github.com/MishkaGql/template/gen/openapi/trip/v1"
	"github.com/MishkaGql/template/internal/api/http/httpjson"
	"github.com/MishkaGql/template/internal/api/http/middleware"
	"github.com/MishkaGql/template/internal/api/http/trip"
	"github.com/MishkaGql/template/internal/core/errs"
)

func NewRouter(
	h *trip.Handler,
	logger *slog.Logger,
	meter metric.Meter,
	tracer trace.Tracer,
) (http.Handler, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load trip-service OpenAPI spec: %w", err)
	}
	metrics := middleware.NewHTTPMetrics(meter)
	spec.Servers = nil

	mux := chi.NewRouter()
	mux.Use(
		middleware.WrapResponseWriter,
		middleware.Tracing(tracer),
		middleware.Logging(logger),
		middleware.Metrics(metrics),
		middleware.Recover(logger),
		middleware.Validator(spec, logger),
	)

	return api.HandlerWithOptions(h, api.ChiServerOptions{
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, _ error) {
			httpjson.SendError(r.Context(), logger, w, errs.NewValidation())
		},
	}), nil
}
