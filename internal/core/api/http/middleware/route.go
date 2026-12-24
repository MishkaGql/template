package middleware

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func getRoutePattern(r *http.Request) string {
	rctx := chi.RouteContext(r.Context())

	if pattern := rctx.RoutePattern(); pattern != "" {
		return pattern
	}

	return rctx.Routes.Find(chi.NewRouteContext(), r.Method, r.URL.EscapedPath())
}
