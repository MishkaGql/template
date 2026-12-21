package repository_test

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MishkaGql/template/internal/tests/testutil/dbtest"
)

var pool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(dbtest.Run(m, &pool))
}
