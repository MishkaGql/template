package trip

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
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
			handler := NewHandler(nil, func(ctx context.Context) error {
				called = true
				require.Equal(t, r.Context(), ctx)
				return tt.err
			}, nil, nil)

			w := httptest.NewRecorder()
			handler.Ready(w, r)

			require.True(t, called)
			require.Equal(t, tt.status, w.Code)
			require.JSONEq(t, tt.body, w.Body.String())
		})
	}
}
