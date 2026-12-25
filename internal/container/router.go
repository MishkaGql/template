package container

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/MishkaGql/template/gen/openapi/service"
	"github.com/MishkaGql/template/gen/openapi/trip/v1"
	"github.com/MishkaGql/template/internal/core/api/http/httpjson"
	"github.com/MishkaGql/template/internal/core/api/http/middleware"
	"github.com/MishkaGql/template/internal/core/errs"
)

func NewRouter(
	tripHandler tripv1.ServerInterface,
	serviceHandler serviceApi.ServerInterface,
	log *slog.Logger,
) (http.Handler, error) {
	spec, err := tripv1.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load trip-service OpenAPI spec: %w", err)
	}
	spec.Servers = nil

	r := chi.NewRouter()

	r.Group(func(r chi.Router) {
		r.Use(middleware.Recover(log))

		serviceApi.HandlerWithOptions(serviceHandler, serviceApi.ChiServerOptions{
			BaseRouter: r,
			ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, _ error) {
				httpjson.SendError(r.Context(), log, w, errs.NewValidation())
			},
		})
	})

	r.Group(func(r chi.Router) {
		r.Use(
			middleware.WrapResponseWriter,
			middleware.Tracing(),
			middleware.Logging(log),
			middleware.Metrics(middleware.NewHTTPMetrics()),
			middleware.Recover(log),
			// 64 KB
			chimiddleware.RequestSize(64<<10),
			middleware.Validator(spec, log),
		)

		tripv1.HandlerWithOptions(tripHandler, tripv1.ChiServerOptions{
			BaseRouter: r,
			ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, _ error) {
				httpjson.SendError(r.Context(), log, w, errs.NewValidation())
			},
		})
	})

	return r, nil
}
