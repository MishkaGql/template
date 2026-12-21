package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	noopmetric "go.opentelemetry.io/otel/metric/noop"
	nooptrace "go.opentelemetry.io/otel/trace/noop"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/gen/openapi/trip/v1"
	"github.com/MishkaGql/template/internal/api/http/trip"
	"github.com/MishkaGql/template/internal/config/setup"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	tripdomain "github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
	"github.com/MishkaGql/template/internal/tests/testutil/dbtest"
)

const missingTrip = "missing"

const createTripRequest = "request/trip.json"

type fixture struct {
	router http.Handler
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	repo := dbtest.NewRepository(t, pool)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil)).With("service", "trip-test")
	meterProvider := noopmetric.NewMeterProvider()
	tracerProvider := nooptrace.NewTracerProvider()

	service := tripapp.NewService(
		repo,
		db.NewTxManager(pool, 10*time.Second),
		logger,
		meterProvider.Meter("api-test"),
		completionPublisher{},
	)

	handler := trip.NewHandler(service, pool.Ping, logger, func(uuid.UUID) {})
	router, err := setup.NewRouter(
		handler,
		logger,
		meterProvider.Meter("http-test"),
		tracerProvider.Tracer("http-test"),
	)
	assert.NilError(t, err)
	return &fixture{router: router}
}

type completionPublisher struct{}

func (completionPublisher) TripCompleted(context.Context, *tripdomain.Trip) {}

func (f *fixture) createTrip(t *testing.T) string {
	t.Helper()

	body := readJSON(t, createTripRequest)
	w := f.sendRequest(http.MethodPost, tripv1.CreateTripPath, body)
	assert.Equal(t, w.Code, http.StatusCreated)

	var created tripv1.Trip
	assert.NilError(t, json.Unmarshal(w.Body.Bytes(), &created))
	return created.ID.String()
}

func (f *fixture) finishTrip(t *testing.T, id string) {
	t.Helper()

	got := f.sendRequest(http.MethodPost, withTripID(tripv1.FinishTripPath, id), "")
	assert.Equal(t, got.Code, http.StatusOK, "%s", got.Body.String())
}
