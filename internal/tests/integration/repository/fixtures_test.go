package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/tests/testenv/dbtest"
)

func newTrip(t *testing.T, driverID uuid.UUID) *trip.Trip {
	t.Helper()

	tr, err := trip.New(
		uuid.New(),
		driverID,
		1450,
		trip.Coordinates{Latitude: 59.9398, Longitude: 30.3146},
		trip.Coordinates{Latitude: 59.929, Longitude: 30.3626},
	)
	assert.NilError(t, err)

	return tr
}

func countHistory(t *testing.T, id uuid.UUID) int {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), dbtest.QueryTimeout)
	defer cancel()

	var count int
	err := pool.QueryRow(ctx, `SELECT count(*) FROM trip_status_history WHERE trip_id = $1`, id).Scan(&count)
	assert.NilError(t, err)
	return count
}
