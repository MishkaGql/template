package middleware

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	api "github.com/MishkaGql/template/gen/tripapi"
)

func TestValidatorReturnsHTTPProblems(t *testing.T) {
	spec, err := api.GetSpec()
	require.NoError(t, err)
	router := chi.NewRouter()
	router.Use(Validator(spec, slog.New(slog.DiscardHandler)))
	h := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }
	router.Get("/health", h)
	router.Get("/api/v1/trips/{tripId}", h)
	router.Post("/api/v1/trips", h)

	tests := []struct {
		name, method, path string
		status             int
		problem, allow     string
	}{
		{"Valid", http.MethodGet, "/health", http.StatusNoContent, "", ""},
		{"InvalidUUID", http.MethodGet, "/api/v1/trips/bad-uuid", http.StatusBadRequest, "invalid_request", ""},
		{"UnknownRoute", http.MethodGet, "/missing", http.StatusNotFound, "route_not_found", ""},
		{"WrongMethod", http.MethodPut, "/api/v1/trips", http.StatusMethodNotAllowed, "method_not_allowed", "POST"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
			require.Equal(t, tt.status, w.Code)
			require.Equal(t, tt.allow, w.Header().Get("Allow"))
			if tt.problem != "" {
				var problem api.Problem
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &problem))
				require.Equal(t, "application/problem+json", w.Header().Get("Content-Type"))
				require.Equal(t, tt.problem, problem.Code)
				require.EqualValues(t, tt.status, problem.Status)
			}
		})
	}
}
