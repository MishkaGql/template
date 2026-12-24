package dbtest

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Reset(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), QueryTimeout)
	defer cancel()

	if _, err := pool.Exec(ctx, `TRUNCATE trips, trip_status_history RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate test tables: unexpected error: %v", err)
	}
}
