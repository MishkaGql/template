package setup

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	api "github.com/MishkaGql/template/gen/tripapi"
	"github.com/MishkaGql/template/internal/api/http/httpjson"
	"github.com/MishkaGql/template/internal/api/http/middleware"
	"github.com/MishkaGql/template/internal/api/http/trip"
	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/config/observability"
	"github.com/MishkaGql/template/internal/core/errs"
)

func NewRouter(h *trip.Handler, logger *slog.Logger, metrics middleware.ActiveRequests) (http.Handler, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load trip-service OpenAPI spec: %w", err)
	}
	mux := chi.NewRouter()
	mux.Use(
		middleware.Tracing(observability.ServiceName),
		middleware.Logging(observability.ServiceName, logger),
		middleware.Metrics(metrics),
		middleware.Recover(logger),
		middleware.Validator(spec, logger),
	)

	return api.HandlerWithOptions(h, api.ChiServerOptions{
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			httpjson.SendError(r.Context(), logger, w, errs.NewValidation())
		},
	}), nil
}

func NewHTTPServer(cfg config.HTTPConfig, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
}
