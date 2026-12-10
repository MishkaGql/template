package middleware

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func findRoutePattern(r *http.Request) string {
	rctx := chi.RouteContext(r.Context())
	if rctx == nil || rctx.Routes == nil {
		return ""
	}
	if pattern := rctx.RoutePattern(); pattern != "" {
		return pattern
	}
	return rctx.Routes.Find(chi.NewRouteContext(), r.Method, routingPath(r))
}

func routingPath(r *http.Request) string {
	if r.URL.RawPath != "" {
		return r.URL.RawPath
	}
	return r.URL.Path
}
