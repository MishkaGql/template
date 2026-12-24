package trip

import (
	"log/slog"
)

type Service struct {
	completions CompletionPublisher
	repo        Repository
	tx          TxManager
	log         *slog.Logger
	metrics     *Metrics
}

func NewService(
	repo Repository,
	tx TxManager,
	log *slog.Logger,
	publisher CompletionPublisher,
) *Service {
	metrics := NewMetrics()
	return &Service{
		repo:        repo,
		tx:          tx,
		log:         log,
		metrics:     metrics,
		completions: publisher,
	}
}
