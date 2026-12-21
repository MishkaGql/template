package api_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/gen/openapi/trip/v1"
)

func TestTripPositions(t *testing.T) {
	tests := []struct {
		name       string
		seedTrip   bool
		finishTrip bool
		wantStatus int
	}{
		{
			name:       "save",
			seedTrip:   true,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "completed",
			seedTrip:   true,
			finishTrip: true,
			wantStatus: http.StatusConflict,
		},
		{
			name:       missingTrip,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			id := uuid.NewString()
			if tc.seedTrip {
				id = f.createTrip(t)
			}
			if tc.finishTrip {
				f.finishTrip(t, id)
			}

			body := readJSON(t, "request/position.json")
			got := f.sendRequest(http.MethodPost, withTripID(tripv1.CreateTripPositionPath, id), body)

			assert.Equal(t, got.Code, tc.wantStatus, "%s", got.Body.String())
			if tc.wantStatus != http.StatusCreated {
				responseSnaps.MatchStandaloneJSON(t, got.Body.String())
				return
			}

			responseSnaps.MatchStandaloneJSON(t, got.Body.String(), matchUUID("trip_id", id))
		})
	}
}

func TestListTripPositions(t *testing.T) {
	f := newFixture(t)
	id := f.createTrip(t)
	createPath := withTripID(tripv1.CreateTripPositionPath, id)
	requestFiles := []string{
		"request/position.json",
		"request/position-second.json",
	}

	for _, name := range requestFiles {
		body := readJSON(t, name)
		created := f.sendRequest(http.MethodPost, createPath, body)
		assert.Equal(t, created.Code, http.StatusCreated, "%s", created.Body.String())
	}

	listPath := withTripID(tripv1.ListTripPositionsPath, id)
	got := f.sendRequest(http.MethodGet, listPath, "")
	assert.Equal(t, got.Code, http.StatusOK, "%s", got.Body.String())
	responseSnaps.MatchStandaloneJSON(
		t, got.Body.String(),
		matchUUID("positions.0.trip_id", id),
		matchUUID("positions.1.trip_id", id),
	)

	missingPath := withTripID(tripv1.ListTripPositionsPath, uuid.NewString())
	missing := f.sendRequest(http.MethodGet, missingPath, "")
	assert.Equal(t, missing.Code, http.StatusNotFound, "%s", missing.Body.String())
	responseSnaps.MatchStandaloneJSON(t, missing.Body.String())
}
