package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

type requestLog struct {
	Level      string `json:"level"`
	Message    string `json:"msg"`
	Route      string `json:"route"`
	Method     string `json:"method"`
	Status     int    `json:"status"`
	Service    string `json:"service"`
	DurationMs int64  `json:"duration_ms"`
}

func TestLogging_LogInfo_Success(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const duration = 50 * time.Millisecond
		var logs bytes.Buffer

		mux := chi.NewRouter()

		mux.Use(WrapResponseWriter)
		mux.Use(Logging(slog.New(slog.NewJSONHandler(&logs, nil)).With("service", "trips-service")))

		mux.Post(PatternPath, func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(duration)
			w.WriteHeader(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, GetPath(1), nil)
		mux.ServeHTTP(rec, req)

		var record requestLog
		require.NoError(t, json.Unmarshal(logs.Bytes(), &record))
		require.Equal(t, requestLog{
			Level:      "INFO",
			Message:    "request handled",
			Route:      PatternPath,
			Method:     http.MethodPost,
			Status:     http.StatusOK,
			Service:    "trips-service",
			DurationMs: duration.Milliseconds(),
		}, record)
	})
}

func TestLogging_LogError_ServerError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const duration = 50 * time.Millisecond
		var logs bytes.Buffer

		mux := chi.NewRouter()

		mux.Use(WrapResponseWriter)
		mux.Use(Logging(slog.New(slog.NewJSONHandler(&logs, nil)).With("service", "trips-service")))

		mux.Post(PatternPath, func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(duration)
			w.WriteHeader(http.StatusInternalServerError)
		})

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, GetPath(1), nil)
		mux.ServeHTTP(rec, req)

		var record requestLog
		require.NoError(t, json.Unmarshal(logs.Bytes(), &record))
		require.Equal(t, requestLog{
			Level:      "ERROR",
			Message:    "request handled",
			Route:      PatternPath,
			Method:     http.MethodPost,
			Status:     http.StatusInternalServerError,
			Service:    "trips-service",
			DurationMs: duration.Milliseconds(),
		}, record)
	})
}
