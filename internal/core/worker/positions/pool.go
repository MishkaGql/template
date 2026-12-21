package positions

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

const (
	resultQueued    = "queued"
	resultDuplicate = "duplicate"
	resultDropped   = "dropped"
	resultSuccess   = "success"
	resultError     = "error"
	resultCancelled = "cancelled"
	errorTypePanic  = "panic"
)

type job struct {
	trip      Trip
	scan      trace.SpanContext
	cancelled bool
}

type Pool struct {
	cfg     config.PositionConfig
	repo    Repository
	push    Gateway
	logger  *slog.Logger
	metrics Metrics
	tracer  trace.Tracer

	queue  chan *job
	active atomic.Int64

	mu                 sync.Mutex
	pending            map[uuid.UUID]*job
	receivedDuringScan map[uuid.UUID]bool

	stopScan    context.CancelFunc
	stopWorkers context.CancelFunc
	done        chan struct{}
}

func New(
	cfg config.PositionConfig,
	repo Repository,
	push Gateway,
	logger *slog.Logger,
	meter metric.Meter,
	tracer trace.Tracer,
) (*Pool, error) {
	p := &Pool{
		cfg:     cfg,
		repo:    repo,
		push:    push,
		logger:  logger,
		tracer:  tracer,
		queue:   make(chan *job, cfg.QueueSize),
		pending: make(map[uuid.UUID]*job),
		done:    make(chan struct{}),
	}

	p.metrics = NewMetrics(meter, func() int64 { return int64(len(p.queue)) }, p.active.Load)

	return p, nil
}

func (p *Pool) Start(ctx context.Context) {
	p.start(ctx, func() Ticker { return ticker{time.NewTicker(p.cfg.CheckInterval)} })
}

func (p *Pool) start(ctx context.Context, newTicker func() Ticker) {
	p.mu.Lock()
	if p.stopScan != nil {
		p.mu.Unlock()
		return
	}
	scanCtx, stopScan := context.WithCancel(ctx)
	workerCtx, stopWorkers := context.WithCancel(context.WithoutCancel(ctx))
	p.stopScan, p.stopWorkers = stopScan, stopWorkers
	p.mu.Unlock()

	ticks := newTicker()
	tracelog.WithTrace(ctx, p.logger).Info("positions pool started", "workers", p.cfg.Workers)
	var workers sync.WaitGroup
	for range p.cfg.Workers {
		workers.Go(func() {
			for task := range p.queue {
				p.process(workerCtx, task)
			}
		})
	}

	go func() {
		p.runScanner(scanCtx, ticks)
		close(p.queue)
		workers.Wait()

		stopWorkers()
		stopScan()
		tracelog.WithTrace(ctx, p.logger).Info("positions pool stopped")
		close(p.done)
	}()
}

func (p *Pool) runScanner(ctx context.Context, ticks Ticker) {
	defer ticks.Stop()
	tick := ticks.Ticks()

	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-tick:
			if !ok || ctx.Err() != nil {
				return
			}
			p.scan(ctx)
		}
	}
}

func (p *Pool) Stop(ctx context.Context) error {
	p.mu.Lock()
	stopScan, stopWorkers := p.stopScan, p.stopWorkers
	p.mu.Unlock()
	if stopScan == nil {
		return nil
	}
	stopScan()

	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
		stopWorkers()
		return ctx.Err()
	}
}

func (p *Pool) Cancel(id uuid.UUID) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if task := p.pending[id]; task != nil {
		task.cancelled = true
		delete(p.pending, id)
	}
	if p.receivedDuringScan != nil {
		p.receivedDuringScan[id] = true
	}
}

func (p *Pool) scan(ctx context.Context) {
	ctx, span := p.tracer.Start(ctx, "positions scan")
	defer span.End()

	p.mu.Lock()
	p.receivedDuringScan = make(map[uuid.UUID]bool)
	p.mu.Unlock()

	defer func() {
		p.mu.Lock()
		p.receivedDuringScan = nil
		p.mu.Unlock()
	}()

	trips, err := p.repo.FindStale(ctx, p.cfg.StaleAfter)
	if err != nil {
		if ctx.Err() == nil {
			span.RecordError(err)
			span.SetAttributes(semconv.ErrorType(err))
			span.SetStatus(codes.Error, "find stale trips")
			tracelog.WithTrace(ctx, p.logger).Error("find stale trips", "error", err)
		}
		return
	}

	for _, trip := range trips {
		if ctx.Err() != nil {
			return
		}

		result, checked := p.enqueue(trip, span.SpanContext())
		if !checked {
			continue
		}

		p.metrics.StaleTripChecks.Add(ctx, 1, metric.WithAttributes(resultKey.String(result)))

		if result == resultDropped {
			tracelog.WithTrace(ctx, p.logger).Warn("position queue full", "trip_id", trip.ID)
		}
	}
}

func (p *Pool) enqueue(trip Trip, scan trace.SpanContext) (result string, checked bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.receivedDuringScan[trip.ID] {
		return "", false
	}

	if p.pending[trip.ID] != nil {
		return resultDuplicate, true
	}

	task := &job{trip: trip, scan: scan}

	select {
	case p.queue <- task:
		p.pending[trip.ID] = task
		return resultQueued, true
	default:
		return resultDropped, true
	}
}

func (p *Pool) process(ctx context.Context, task *job) {
	id := task.trip.ID

	p.mu.Lock()
	pending := p.pending[id] == task
	cancelled := task.cancelled
	p.mu.Unlock()

	if !pending {
		if cancelled {
			p.metrics.RequestResults.Add(ctx, 1, metric.WithAttributes(resultKey.String(resultCancelled)))
		}
		return
	}

	defer func() {
		p.mu.Lock()
		if p.pending[id] == task {
			delete(p.pending, id)
		}
		p.mu.Unlock()
	}()

	if ctx.Err() != nil {
		return
	}

	p.sendRequest(ctx, task)
}

func (p *Pool) sendRequest(ctx context.Context, task *job) {
	ctx, span := p.tracer.Start(ctx, "positions request",
		trace.WithNewRoot(),
		trace.WithLinks(trace.Link{SpanContext: task.scan}),
	)
	defer span.End()

	ctx, cancel := context.WithTimeout(ctx, p.cfg.RequestTimeout)
	defer cancel()

	p.active.Add(1)
	defer p.active.Add(-1)

	start := time.Now()
	result := resultSuccess
	defer func() {
		if recovered := recover(); recovered != nil {
			result = resultError
			span.SetAttributes(semconv.ErrorTypeKey.String(errorTypePanic))
			span.SetStatus(codes.Error, "position request panic")
			tracelog.WithTrace(ctx, p.logger).Error("position request panic", "trip_id", task.trip.ID,
				"panic", recovered, "stack", string(debug.Stack()))
		}
		p.metrics.RequestResults.Add(ctx, 1, metric.WithAttributes(resultKey.String(result)))
		p.metrics.RequestDuration.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(resultKey.String(result)))
	}()

	if err := p.push.RequestPosition(ctx, task.trip.ID, task.trip.DriverID); err != nil {
		result = resultError
		span.RecordError(err)
		span.SetAttributes(semconv.ErrorType(err))
		span.SetStatus(codes.Error, "position request failed")
		tracelog.WithTrace(ctx, p.logger).Warn("position request failed", "trip_id", task.trip.ID, "error", err)
	}
}
