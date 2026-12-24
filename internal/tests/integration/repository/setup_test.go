package repository_test

import (
	"testing"

	"github.com/MishkaGql/template/internal/core/infra/repository/trip"
	"github.com/MishkaGql/template/internal/tests/testenv/dbtest"
)

func newRepository(t *testing.T) *repository.Repository {
	t.Helper()

	dbtest.Reset(t, pool)
	return repository.NewRepository(pool, dbtest.QueryTimeout)
}
