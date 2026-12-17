package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX объединяет pool и tx.
type DBTX interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type DAO struct {
	pool         *pgxpool.Pool
	queryTimeout time.Duration
}

func NewDAO(pool *pgxpool.Pool, queryTimeout time.Duration) *DAO {
	return &DAO{pool: pool, queryTimeout: queryTimeout}
}

func (d *DAO) QueryOne[T any](ctx context.Context, sql string, args ...any) (T, error) {
	var zero T

	ctx, cancel := context.WithTimeout(ctx, d.queryTimeout)
	defer cancel()

	rows, err := d.querier(ctx).Query(ctx, sql, args...)
	if err != nil {
		return zero, err
	}

	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])
}

func (d *DAO) QueryMany[T any](ctx context.Context, sql string, args ...any) ([]T, error) {
	ctx, cancel := context.WithTimeout(ctx, d.queryTimeout)
	defer cancel()

	rows, err := d.querier(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[T])
}

func (d *DAO) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	ctx, cancel := context.WithTimeout(ctx, d.queryTimeout)
	defer cancel()

	return d.querier(ctx).Exec(ctx, sql, args...)
}

func (d *DAO) querier(ctx context.Context) DBTX {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}

	return d.pool
}
