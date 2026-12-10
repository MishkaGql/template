package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"
	"github.com/go-chi/chi/v5"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/MishkaGql/template/internal/api/http/httpjson"
	"github.com/MishkaGql/template/internal/core/errs"
)

// kin-openapi не включает format: uuid в набор проверок по умолчанию.
func init() {
	openapi3.DefineStringFormatValidator("uuid",
		openapi3.NewRegexpFormatValidator(openapi3.FormatOfStringForUUIDOfRFC9562))
}

func Validator(spec *openapi3.T, logger *slog.Logger) func(http.Handler) http.Handler {
	// Requests may arrive through any host that routes to this service.
	spec.Servers = nil
	return nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		ErrorHandlerWithOpts: func(ctx context.Context, err error, w http.ResponseWriter, r *http.Request, opts nethttpmiddleware.ErrorHandlerOpts) {
			var problem error
			switch {
			case errors.Is(err, routers.ErrMethodNotAllowed):
				setAllowHeader(w, r)
				problem = errs.New(errs.MethodNotAllowed, "Method is not allowed for this route", nil)
			case opts.StatusCode == http.StatusNotFound:
				problem = errs.New(errs.RouteNotFound, "Route was not found", nil)
			default:
				problem = errs.NewValidation()
			}
			httpjson.SendError(ctx, logger, w, problem)
		},
	})
}

func setAllowHeader(w http.ResponseWriter, r *http.Request) {
	rctx := chi.RouteContext(r.Context())
	if rctx == nil || rctx.Routes == nil {
		return
	}
	path := routingPath(r)
	for _, method := range []string{
		http.MethodConnect, http.MethodDelete, http.MethodGet, http.MethodHead, http.MethodOptions,
		http.MethodPatch, http.MethodPost, http.MethodPut, http.MethodTrace,
	} {
		if rctx.Routes.Match(chi.NewRouteContext(), method, path) {
			w.Header().Add("Allow", method)
		}
	}
}
