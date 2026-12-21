package trip

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/metric"
	"go.uber.org/mock/gomock"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/errs/errstest"
)

var (
	testUserID   = uuid.MustParse("5cb72c04-7650-45c9-a79b-bcdba0631e0c")
	testDriverID = uuid.MustParse("8860b315-ec86-42eb-a17c-7c163d721ff5")
	testTripID   = uuid.MustParse("1f0a9c62-4a1c-4f2e-9d33-2a4bb0f0b111")
)

func TestCreate_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := t.Context()
	tx, txCtx := expectTransaction(t, ctrl)

	want := activeTrip()
	repo := NewMockRepository(ctrl)

	gomock.InOrder(
		repo.EXPECT().Create(txCtx, gomock.Any()).Return(want, nil),
		repo.EXPECT().SaveStatusHistory(txCtx, &trip.StatusHistory{
			TripID:   testTripID,
			ToStatus: trip.StatusActive,
		}).Return(nil),
	)

	counters := &metricsRecorder{}
	svc := testService(repo, tx, testLogger(), counters.metrics(), nil)

	out, err := svc.CreateTrip(ctx, validInput())
	if err != nil {
		t.Fatalf("не ожидали ошибку: %v", err)
	}

	if out != want {
		t.Errorf("Create() = %p, want repository trips %p", out, want)
	}

	if counters.created.value != 1 {
		t.Errorf("Create() counter = %d, want 1 after successful transaction", counters.created.value)
	}
}

func TestCreate_InternalError_CommitFailed(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := NewMockRepository(ctrl)

	repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(activeTrip(), nil)
	repo.EXPECT().SaveStatusHistory(gomock.Any(), gomock.Any()).Return(nil)

	tx := NewMockTxManager(ctrl)
	tx.EXPECT().Do(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error {
			if err := fn(ctx); err != nil {
				return err
			}

			return errs.NewInternal(errors.New("commit unavailable"))
		},
	)

	counters := &metricsRecorder{}
	svc := testService(repo, tx, testLogger(), counters.metrics(), nil)

	_, err := svc.CreateTrip(t.Context(), validInput())

	errstest.AssertCode(t, err, errs.CodeInternalError)

	if counters.created.value != 0 {
		t.Errorf("Create() counter = %d, want 0 after commit failure", counters.created.value)
	}
}

func TestGet_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := NewMockRepository(ctrl)

	repo.EXPECT().Get(gomock.Any(), testTripID).Return(activeTrip(), nil)

	svc := testService(repo, NewMockTxManager(ctrl), testLogger(), nil, nil)

	out, err := svc.GetTrip(t.Context(), testTripID)
	if err != nil {
		t.Fatalf("не ожидали ошибку: %v", err)
	}

	if out.ID != testTripID {
		t.Errorf("id: got %v, want %v", out.ID, testTripID)
	}
}

func TestGet_TripNotFound_UnknownTripID(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := NewMockRepository(ctrl)

	repo.EXPECT().
		Get(gomock.Any(), testTripID).
		Return(nil, errs.New(trip.CodeTripNotFound, "Trip was not found", nil))

	svc := testService(repo, NewMockTxManager(ctrl), testLogger(), nil, nil)

	_, err := svc.GetTrip(t.Context(), testTripID)

	errstest.AssertCode(t, err, trip.CodeTripNotFound)
}

func TestFinish_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := t.Context()
	tx, txCtx := expectTransaction(t, ctrl)

	current := activeTrip()
	from := trip.StatusActive
	repo := NewMockRepository(ctrl)

	gomock.InOrder(
		repo.EXPECT().GetForUpdate(txCtx, testTripID).Return(current, nil),
		repo.EXPECT().Finish(txCtx, current).Return(current, nil),
		repo.EXPECT().SaveStatusHistory(txCtx, &trip.StatusHistory{
			TripID:     testTripID,
			FromStatus: &from,
			ToStatus:   trip.StatusCompleted,
		}).Return(nil),
	)

	counters := &metricsRecorder{}
	publisher := NewMockCompletionPublisher(ctrl)
	publisher.EXPECT().TripCompleted(gomock.Any(), current)
	svc := testService(repo, tx, testLogger(), counters.metrics(), publisher)

	out, err := svc.FinishTrip(ctx, testTripID)
	if err != nil {
		t.Fatalf("не ожидали ошибку: %v", err)
	}

	if out != current {
		t.Errorf("Finish() = %p, want repository trips %p", out, current)
	}

	if counters.completed.value != 1 {
		t.Errorf("Finish() counter = %d, want 1 after successful transaction", counters.completed.value)
	}
}

func TestFinish_InternalError_HistorySaveFailed(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := NewMockRepository(ctrl)

	repo.EXPECT().GetForUpdate(gomock.Any(), testTripID).Return(activeTrip(), nil)
	repo.EXPECT().Finish(gomock.Any(), gomock.Any()).Return(completedTrip(), nil)
	repo.EXPECT().SaveStatusHistory(gomock.Any(), gomock.Any()).
		Return(errs.NewInternal(errors.New("history unavailable")))

	counters := &metricsRecorder{}
	tx, _ := expectTransaction(t, ctrl)
	svc := testService(repo, tx, testLogger(), counters.metrics(), nil)

	_, err := svc.FinishTrip(t.Context(), testTripID)

	errstest.AssertCode(t, err, errs.CodeInternalError)

	if counters.completed.value != 0 {
		t.Errorf("Finish() counter = %d, want 0 after rollback", counters.completed.value)
	}
}

func validInput() Input {
	return Input{
		UserID:   testUserID,
		DriverID: testDriverID,
		Price:    1450,
		StartPoint: Coordinates{
			Latitude:  59.9398,
			Longitude: 30.3146,
		},
		EndPoint: Coordinates{
			Latitude:  59.9290,
			Longitude: 30.3626,
		},
	}
}

func activeTrip() *trip.Trip {
	input := validInput()
	return &trip.Trip{
		ID:         testTripID,
		UserID:     input.UserID,
		DriverID:   input.DriverID,
		Price:      input.Price,
		Status:     trip.StatusActive,
		StartPoint: trip.Coordinates(input.StartPoint),
		EndPoint:   trip.Coordinates(input.EndPoint),
	}
}

func completedTrip() *trip.Trip {
	t := activeTrip()

	t.Status = trip.StatusCompleted

	return t
}

func expectTransaction(t *testing.T, ctrl *gomock.Controller) (*MockTxManager, context.Context) {
	t.Helper()

	ctx := t.Context()
	txCtx, cancel := context.WithCancel(ctx)
	t.Cleanup(cancel)

	tx := NewMockTxManager(ctrl)
	tx.EXPECT().Do(ctx, gomock.Any()).DoAndReturn(func(_ context.Context, fn func(context.Context) error) error {
		return fn(txCtx)
	})
	return tx, txCtx
}

func testLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

type metricsRecorder struct {
	created   testCounter
	completed testCounter
}

func (m *metricsRecorder) metrics() *Metrics {
	return &Metrics{TripsCreated: &m.created, TripsCompleted: &m.completed}
}

type testCounter struct {
	metric.Int64Counter
	value int64
}

func (c *testCounter) Add(_ context.Context, delta int64, _ ...metric.AddOption) {
	c.value += delta
}

func testService(repo Repository, tx TxManager, logger *slog.Logger, metrics *Metrics, publisher CompletionPublisher) *Service {
	return &Service{repo: repo, tx: tx, logger: logger, metrics: metrics, completions: publisher}
}
