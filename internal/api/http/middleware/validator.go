package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/MishkaGql/template/internal/api/http/httpjson"
	"github.com/MishkaGql/template/internal/core/errs"
)

func Validator(spec *openapi3.T, log *slog.Logger) func(http.Handler) http.Handler {
	return nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		ErrorHandlerWithOpts: func(
			ctx context.Context,
			err error,
			w http.ResponseWriter,
			_ *http.Request,
			_ nethttpmiddleware.ErrorHandlerOpts,
		) {
			var e error
			switch {
			case errors.Is(err, routers.ErrMethodNotAllowed):
				e = errs.New(errs.CodeMethodNotAllowed, "", nil)

			case errors.Is(err, routers.ErrPathNotFound):
				e = errs.New(errs.CodePathNotFound, "", nil)

			default:
				e = errs.NewValidation()
			}

			httpjson.SendError(ctx, log, w, e)
		},
	})
}
