package trip

import (
	"testing"
	"time"

	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/internal/core/domain/trip"
)

func TestTripWithMissingTimestamps(t *testing.T) {
	assert.Assert(t, toTrip(nil) == nil)

	zero := time.Time{}
	result := toTrip(&trip.Trip{FinishedAt: &zero})

	assert.Assert(t, result.StartedAt == nil)
	assert.Assert(t, result.FinishedAt == nil)
	assert.Assert(t, result.LastPositionAt == nil)
}
