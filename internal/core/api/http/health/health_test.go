package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func TestReadyUsesDatabasePing(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{name: "DatabaseAvailable", status: http.StatusOK, body: `{"status":"ok"}`},
		{
			name:   "DatabaseUnavailable",
			err:    errors.New("ping failed"),
			status: http.StatusServiceUnavailable,
			body:   `{"status":"unavailable"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ready", nil)
			var called bool
			grpcHealth := health.NewServer()
			handler := NewHandler([]func(context.Context) error{func(ctx context.Context) error {
				called = true
				require.Equal(t, r.Context(), ctx)
				return tt.err
			}}, grpcHealth)

			w := httptest.NewRecorder()
			handler.Ready(w, r)

			require.True(t, called)
			require.Equal(t, tt.status, w.Code)
			require.JSONEq(t, tt.body, w.Body.String())
			grpcResponse, err := grpcHealth.Check(t.Context(), &grpc_health_v1.HealthCheckRequest{})
			require.NoError(t, err)
			expected := grpc_health_v1.HealthCheckResponse_SERVING
			if tt.err != nil {
				expected = grpc_health_v1.HealthCheckResponse_NOT_SERVING
			}
			require.Equal(t, expected, grpcResponse.GetStatus())
		})
	}
}
