package repository_test

import (
	"testing"
	"time"

	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/worker/positions"
	"github.com/MishkaGql/template/internal/tests/testutil/dbtest"
)

func TestFindStale(t *testing.T) {
	repo := dbtest.NewRepository(t, pool)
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
