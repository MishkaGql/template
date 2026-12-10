package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

func TestMetricsCountsOnlyActiveRequests(t *testing.T) {
	for _, tt := range []struct {
		path   string
		route  string
		status int
	}{
		{"/trips/123", "/trips/{tripId}", http.StatusNoContent},
		{"/missing", "", http.StatusNotFound},
	} {
		t.Run(tt.path, func(t *testing.T) {
			fake := &activeRequestsRecorder{}
			router := chi.NewRouter()
			router.Use(Metrics(fake))
			router.Get("/trips/{tripId}", func(w http.ResponseWriter, _ *http.Request) {
				require.EqualValues(t, 1, fake.active)
				w.WriteHeader(http.StatusNoContent)
			})

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))

			require.Equal(t, tt.status, w.Code)
			require.Zero(t, fake.active)
			require.Equal(t, []int64{1, -1}, fake.changes)
			require.Equal(t, tt.route, fake.route)
			require.Equal(t, http.MethodGet, fake.method)
		})
	}
}

type activeRequestsRecorder struct {
	active  int64
	changes []int64
	method  string
	route   string
}

func (r *activeRequestsRecorder) AddActiveRequest(_ context.Context, delta int64, method, route string) {
	r.active += delta
	r.changes = append(r.changes, delta)
	r.method = method
	r.route = route
}
