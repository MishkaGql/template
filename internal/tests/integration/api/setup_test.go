package api_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/maxatome/go-testdeep/helpers/tdhttp"
	"github.com/maxatome/go-testdeep/td"
	"google.golang.org/grpc/health"

	setup "github.com/MishkaGql/template/internal/container"
	healthhttp "github.com/MishkaGql/template/internal/core/api/http/health"
	triphttp "github.com/MishkaGql/template/internal/core/api/http/trip"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	tripdomain "github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
	"github.com/MishkaGql/template/internal/core/infra/repository/trip"
	"github.com/MishkaGql/template/internal/tests/testenv/dbtest"
)

func newServer(t *testing.T) *tdhttp.TestAPI {
	t.Helper()

	dbtest.Reset(t, pool)
	repo := repository.NewRepository(pool, dbtest.QueryTimeout)
	logger := slog.New(slog.DiscardHandler)

	service := tripapp.NewService(
		repo,
		db.NewTxManager(pool, 10*time.Second),
		logger,
		completionPublisher{},
	)

	handler := triphttp.NewHandler(service, logger, func(uuid.UUID) {})
	healthHandler := healthhttp.NewHandler([]func(context.Context) error{pool.Ping}, health.NewServer())
	router, err := setup.NewRouter(handler, healthHandler, logger)
	checks := td.Require(t)
	checks.CmpNoError(err)

	return tdhttp.NewTestAPI(checks, router).
		DefaultRequestParams("Content-Type", "application/json")
}

type completionPublisher struct{}

func (completionPublisher) TripCompleted(context.Context, *tripdomain.Trip) {}
