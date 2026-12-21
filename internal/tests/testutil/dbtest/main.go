package dbtest

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const startContainerTimeout = time.Minute

// Run provides a migrated PostgreSQL pool for an integration test package.
func Run(m *testing.M, pool **pgxpool.Pool) int {
	ctx, cancel := context.WithTimeout(context.Background(), startContainerTimeout)
	defer cancel()

	pg, err := Start(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start test postgres: %v\n", err)
		return 1
	}

	defer func() {
		if err := Terminate(pg.Container); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
		}
	}()

	*pool, err = pg.InitPool(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create pool: %v\n", err)
		return 1
	}

	defer (*pool).Close()

	return m.Run()
}
