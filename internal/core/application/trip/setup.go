package trip

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

type Service struct {
	completions CompletionPublisher
	repo        Repository
	tx          TxManager
	logger      *slog.Logger
	metrics     *Metrics
}

func NewService(
	repo Repository,
	tx TxManager,
	logger *slog.Logger,
	meter metric.Meter,
	publisher CompletionPublisher,
) *Service {
	metrics := NewMetrics(meter)
	return &Service{
		repo:        repo,
		tx:          tx,
		logger:      logger,
		metrics:     metrics,
		completions: publisher,
	}
}

func (s *Service) traceLog(ctx context.Context, t *trip.Trip) *slog.Logger {
	return tracelog.WithTrace(ctx, s.logger).With(
		"trip_id", t.ID.String(),
		"driver_id", t.DriverID.String(),
	)
}
