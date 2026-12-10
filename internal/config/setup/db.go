package setup

import (
	"context"
	"fmt"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/metric"

	"github.com/MishkaGql/template/internal/config"
)

func OpenDB(ctx context.Context, cfg config.DBConfig, mp metric.MeterProvider) (*pgxpool.Pool, func(context.Context) error, error) {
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

	poolCfg.ConnConfig.Tracer = otelpgx.NewTracer(otelpgx.WithMeterProvider(mp))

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
