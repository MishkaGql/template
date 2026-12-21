package setup

import (
	"context"
	"fmt"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/metric"
	metricembedded "go.opentelemetry.io/otel/metric/embedded"
	"go.opentelemetry.io/otel/trace"
	traceembedded "go.opentelemetry.io/otel/trace/embedded"

	"github.com/MishkaGql/template/internal/config"
)

func NewPool(
	ctx context.Context,
	cfg config.DBConfig,
	meter metric.Meter,
	tracer trace.Tracer,
) (*pgxpool.Pool, func(context.Context) error, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, nil, fmt.Errorf("parse db url: %w", err)
	}

	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	poolCfg.MaxConnLifetimeJitter = cfg.Jitter
	poolCfg.PingTimeout = cfg.PingTimeout
	poolCfg.HealthCheckPeriod = cfg.HealthCheckPeriod

	providers := poolTelemetry{meter: meter, tracer: tracer}
	poolCfg.ConnConfig.Tracer = otelpgx.NewTracer(
		otelpgx.WithMeterProvider(providers),
		otelpgx.WithTracerProvider(providers),
	)

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("create db pool: %w", err)
	}

	ping := func(ctx context.Context) error {
		pingCtx, cancel := context.WithTimeout(ctx, cfg.PingTimeout)
		defer cancel()
		return pool.Ping(pingCtx)
	}
	if err := ping(ctx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, ping, nil
}

// poolTelemetry supplies the application's scope when otelpgx requests its own.
type poolTelemetry struct {
	metricembedded.MeterProvider
	traceembedded.TracerProvider
	meter  metric.Meter
	tracer trace.Tracer
}

func (p poolTelemetry) Meter(string, ...metric.MeterOption) metric.Meter { return p.meter }

func (p poolTelemetry) Tracer(string, ...trace.TracerOption) trace.Tracer { return p.tracer }
