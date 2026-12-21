package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ctxkey struct{}

type TxManager struct {
	pool      *pgxpool.Pool
	txTimeout time.Duration
}

func NewTxManager(pool *pgxpool.Pool, txTimeout time.Duration) *TxManager {
	return &TxManager{pool: pool, txTimeout: txTimeout}
}

func (m *TxManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	// если уже есть tx в контексте - не создаём новуб транзакцию
	if _, ok := GetTx(ctx); ok {
		return fn(ctx)
	}

	txCtx, cancel := context.WithTimeout(ctx, m.txTimeout)
	defer cancel()

	return pgx.BeginTxFunc(txCtx, m.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		return fn(context.WithValue(txCtx, ctxkey{}, tx))
	})
}

func GetTx(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(ctxkey{}).(pgx.Tx)
	return tx, ok
}
