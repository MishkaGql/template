package middleware

import (
	"net/http"

	"github.com/MishkaGql/template/internal/config/metrics"
)

func Metrics(metrics *metrics.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			route := getRoutePattern(r)

			metrics.AddActiveRequest(r.Context(), 1, r.Method, route)
			defer metrics.AddActiveRequest(r.Context(), -1, r.Method, route)

			next.ServeHTTP(w, r)
		})
	}
}
