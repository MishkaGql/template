package setup

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/MishkaGql/template/gen/openapi/trip/v1"
)

func TestRouter_PanicReports500(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil)).With("service", "trip-service")
	recorder := tracetest.NewSpanRecorder()
	traces := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	reader := sdkmetric.NewManualReader()
	meters := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() {
		require.NoError(t, traces.Shutdown(context.Background()))
		require.NoError(t, meters.Shutdown(context.Background()))
	})

	// A valid request reaches the nil handler and panics inside the full middleware chain.
	router, err := NewRouter(nil, logger, meters.Meter("test"), traces.Tracer("test"))
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet,
		"/api/v1/trips/5cb72c04-7650-45c9-a79b-bcdba0631e0c", nil))

	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "application/problem+json", w.Header().Get("Content-Type"))
	var problem tripv1.Problem
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &problem))
	require.Equal(t, int32(http.StatusInternalServerError), problem.Status)
	require.Equal(t, "internal_error", problem.Code)

	spans := recorder.Ended()
	require.Len(t, spans, 1)
	require.Equal(t, codes.Error, spans[0].Status().Code)
	spanAttributes := attribute.NewSet(spans[0].Attributes()...)
	status, ok := spanAttributes.Value("http.response.status_code")
	require.True(t, ok)
	require.EqualValues(t, http.StatusInternalServerError, status.AsInt64())

	decoder := json.NewDecoder(&logs)
	var requestLogged, panicLogged bool
	for decoder.More() {
		var entry struct {
			Message string `json:"msg"`
			Service string `json:"service"`
			TraceID string `json:"trace_id"`
			Status  int    `json:"status"`
		}
		require.NoError(t, decoder.Decode(&entry))
		require.Equal(t, "trip-service", entry.Service)
		require.Equal(t, spans[0].SpanContext().TraceID().String(), entry.TraceID)
		if entry.Message == "request handled" {
			requestLogged = true
			require.Equal(t, http.StatusInternalServerError, entry.Status)
		}
		panicLogged = panicLogged || entry.Message == "panic recovered"
	}
	require.True(t, requestLogged)
	require.True(t, panicLogged)

	var metrics metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(t.Context(), &metrics))
	var durationRecorded bool
	for _, scope := range metrics.ScopeMetrics {
		for _, measurement := range scope.Metrics {
			if measurement.Name != "http.server.request.duration" {
				continue
			}
			durationRecorded = true
			histogram := measurement.Data.(metricdata.Histogram[float64])
			require.Len(t, histogram.DataPoints, 1)
			point := histogram.DataPoints[0]
			require.EqualValues(t, 1, point.Count)
			status, ok := point.Attributes.Value("http.response.status_code")
			require.True(t, ok)
			require.EqualValues(t, http.StatusInternalServerError, status.AsInt64())
		}
	}
	require.True(t, durationRecorded)
}
