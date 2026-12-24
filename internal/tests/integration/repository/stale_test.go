package repository_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/infra/repository/trip"
	"github.com/MishkaGql/template/internal/core/worker/positions"
)

func TestFindStale_ReturnsOnlyStaleActiveTrips(t *testing.T) {
	repo := newRepository(t)
	now := time.Now()

	started := now.Add(-6 * time.Hour)
	stale := now.Add(-2 * time.Hour)
	fresh := now.Add(-time.Second)

	withStalePosition := insertTripForScan(t, repo, trip.StatusActive, started, &stale)
	withoutPositions := insertTripForScan(t, repo, trip.StatusActive, started, nil)
	insertTripForScan(t, repo, trip.StatusActive, started, &fresh)
	insertTripForScan(t, repo, trip.StatusActive, fresh, nil)
	insertTripForScan(t, repo, trip.StatusCompleted, started, nil)

	got, err := repo.FindStale(t.Context(), time.Minute)
	assert.NilError(t, err)
	assert.DeepEqual(t, got, []positions.Trip{withoutPositions, withStalePosition})
}

func insertTripForScan(
	t *testing.T,
	repo *repository.Repository,
	status trip.Status,
	startedAt time.Time,
	lastPositionAt *time.Time,
) positions.Trip {
	t.Helper()

	tr := newTrip(t, uuid.New())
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
