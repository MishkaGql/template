package trip

import (
	"context"
	"log/slog"

	"github.com/MishkaGql/template/internal/config/metrics"
	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

type CompletionPublisher interface {
	TripCompleted(ctx context.Context, completed *trip.Trip)
}

type Service struct {
	completions CompletionPublisher
	repo        Repository
	tx          TxManager
	logger      *slog.Logger
	metrics     *metrics.Metrics
}

func NewService(
	repo Repository,
	tx TxManager,
	logger *slog.Logger,
	metrics *metrics.Metrics,
	publisher CompletionPublisher,
) *Service {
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
