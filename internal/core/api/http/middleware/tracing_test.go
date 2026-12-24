package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestTracing_CodecUnset(t *testing.T) {
	span := recordTracingSpan(t, http.StatusOK)

	assert.Equal(t, http.MethodGet+" "+PatternPath, span.Name())
	assert.Equal(t, trace.SpanKindServer, span.SpanKind())
	assert.Equal(t, codes.Unset, span.Status().Code)

	attrs := attribute.NewSet(span.Attributes()...)

	status, ok := attrs.Value(semconv.HTTPResponseStatusCodeKey)
	assert.True(t, ok)
	assert.EqualValues(t, http.StatusOK, status.AsInt64())

	_, ok = attrs.Value("error.type")
	assert.False(t, ok)
}

func TestTracing_CodecError(t *testing.T) {
	span := recordTracingSpan(t, http.StatusInternalServerError)

	assert.Equal(t, http.MethodGet+" "+PatternPath, span.Name())
	assert.Equal(t, trace.SpanKindServer, span.SpanKind())
	assert.Equal(t, codes.Error, span.Status().Code)

	attrs := attribute.NewSet(span.Attributes()...)

	status, ok := attrs.Value(semconv.HTTPResponseStatusCodeKey)
	assert.True(t, ok)
	assert.EqualValues(t, http.StatusInternalServerError, status.AsInt64())

	errorType, ok := attrs.Value("error.type")
	assert.True(t, ok)
	assert.Equal(t, "500", errorType.AsString())
}

func recordTracingSpan(t *testing.T, status int) sdktrace.ReadOnlySpan {
	t.Helper()

	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		otel.SetTracerProvider(noop.NewTracerProvider())
		assert.NoError(t, provider.Shutdown(context.Background()))
	})

	mux := chi.NewRouter()

	mux.Use(WrapResponseWriter)
	mux.Use(Tracing())

	mux.Get(PatternPath, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, GetPath(1), nil)
	mux.ServeHTTP(rec, req)

	require.Equal(t, status, rec.Code)

	spans := recorder.Ended()
	require.Len(t, spans, 1)

	return spans[0]
}
