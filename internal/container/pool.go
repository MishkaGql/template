package container

import (
	"context"
	"fmt"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MishkaGql/template/internal/config"
)

func NewPool(ctx context.Context, cfg config.DBConfig) (*pgxpool.Pool, func(context.Context) error, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, nil, fmt.Errorf("parse db dsn: %w", err)
	}

	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	poolCfg.MaxConnLifetimeJitter = cfg.Jitter
	poolCfg.PingTimeout = cfg.PingTimeout

	poolCfg.ConnConfig.Tracer = otelpgx.NewTracer(
		otelpgx.WithMetricOperationName(
			otelpgx.SQLOperationName,
		),
	)

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("create db pool: %w", err)
	}

	pingFn := withPingFn(cfg.PingTimeout, pool.Ping)

	if err := pingFn(ctx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("ping db pool: %w", err)
	}

	if err := otelpgx.RecordStats(pool); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("record db pool stats: %w", err)
	}

	return pool, pingFn, nil
}
