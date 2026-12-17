package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/MishkaGql/template/internal/api/http/httpjson"
	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					tracelog.WithTrace(r.Context(), logger).Error("panic recovered",
						"panic", rec,
						"stack", string(debug.Stack()),
					)

					if GetWrapWriter(w).Status() != 0 {
						panic(http.ErrAbortHandler)
					}

					httpjson.SendError(r.Context(), logger, w, errs.NewInternal(nil))
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
