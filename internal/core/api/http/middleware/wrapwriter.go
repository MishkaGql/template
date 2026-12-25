package middleware

import (
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

func WrapResponseWriter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
	})
}

func GetWrapWriter(w http.ResponseWriter) middleware.WrapResponseWriter {
	return w.(middleware.WrapResponseWriter)
}
