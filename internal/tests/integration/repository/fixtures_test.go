package repository_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/infra/repository"
	"github.com/MishkaGql/template/internal/core/worker/positions"
	"github.com/MishkaGql/template/internal/tests/testutil/dbtest"
)

func insertTripForScan(
	t *testing.T,
	repo *repository.Repository,
	status trip.Status,
	startedAt time.Time,
	lastPositionAt *time.Time,
) positions.Trip {
	t.Helper()

	tr := dbtest.NewTrip(t, uuid.New())
	tr.StartedAt = startedAt
	if status == trip.StatusCompleted {
		assert.NilError(t, tr.Complete(tr.StartedAt))
	}

	_, err := repo.Create(t.Context(), tr)
	assert.NilError(t, err)

	if lastPositionAt != nil {
		_, err := pool.Exec(t.Context(), "UPDATE trips SET last_position_at=$1 WHERE id=$2", lastPositionAt, tr.ID)
		assert.NilError(t, err)
	}

	return positions.Trip{ID: tr.ID, DriverID: tr.DriverID}
}
