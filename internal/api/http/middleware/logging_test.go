package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

func TestLoggingRecordsRouteAndStatus(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		wantStatus int
		level      string
	}{
		{"ImplicitOK", 0, http.StatusOK, "INFO"},
		{"Conflict", http.StatusConflict, http.StatusConflict, "INFO"},
		{"InternalError", http.StatusInternalServerError, http.StatusInternalServerError, "ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			router := chi.NewRouter()
			router.Use(Logging("trips-service", slog.New(slog.NewJSONHandler(&logs, nil))))
			router.Post("/trips/{tripId}", func(w http.ResponseWriter, _ *http.Request) {
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
			})
			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/trips/123", nil))

			var record struct {
				Level   string `json:"level"`
				Message string `json:"msg"`
				Route   string `json:"route"`
				Method  string `json:"method"`
				Status  int    `json:"status"`
				Service string `json:"service"`
			}
			require.NoError(t, json.Unmarshal(logs.Bytes(), &record))
			require.Equal(t, tt.level, record.Level)
			require.Equal(t, tt.wantStatus, record.Status)
			require.Equal(t, "request handled", record.Message)
			require.Equal(t, "/trips/{tripId}", record.Route)
			require.Equal(t, http.MethodPost, record.Method)
			require.Equal(t, "trips-service", record.Service)
		})
	}
}
