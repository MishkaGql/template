package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gkampitakis/go-snaps/match"
	"github.com/google/uuid"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/gen/openapi/trip/v1"
)

func TestCreateTrip(t *testing.T) {
	tests := []struct {
		name        string
		requestFile string
		seedTrip    bool
		wantStatus  int
	}{
		{
			name:        "created",
			requestFile: createTripRequest,
			wantStatus:  http.StatusCreated,
		},
		{
			name:        "busy_driver",
			requestFile: createTripRequest,
			seedTrip:    true,
			wantStatus:  http.StatusConflict,
		},
		{
			name:        "invalid_json",
			requestFile: "request/trip-invalid.json",
			wantStatus:  http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			if tc.seedTrip {
				f.createTrip(t)
			}

			body := readJSON(t, tc.requestFile)
			got := f.sendRequest(http.MethodPost, tripv1.CreateTripPath, body)

			assert.Equal(t, got.Code, tc.wantStatus, "%s", got.Body.String())
			if tc.wantStatus != http.StatusCreated {
				responseSnaps.MatchStandaloneJSON(t, got.Body.String())
				return
			}

			responseSnaps.MatchStandaloneJSON(
				t, got.Body.String(),
				matchUUID("id", ""),
				match.Custom("started_at", matchTimestamp),
			)

			var created tripv1.Trip
			assert.NilError(t, json.Unmarshal(got.Body.Bytes(), &created))
			assert.Equal(t, got.Header().Get("Location"), withTripID(tripv1.GetTripPath, created.ID.String()))

			var count int
			err := pool.QueryRow(t.Context(), "SELECT count(*) FROM trips WHERE id = $1", created.ID).Scan(&count)
			assert.NilError(t, err)
			assert.Equal(t, count, 1)
		})
	}
}

func TestGetTrip(t *testing.T) {
	tests := []struct {
		name       string
		seedTrip   bool
		pathID     string
		wantStatus int
	}{
		{
			name:       "found",
			seedTrip:   true,
			wantStatus: http.StatusOK,
		},
		{
			name:       missingTrip,
			pathID:     uuid.NewString(),
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid_id",
			pathID:     "bad",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			id := tc.pathID
			if tc.seedTrip {
				id = f.createTrip(t)
			}

			got := f.sendRequest(http.MethodGet, withTripID(tripv1.GetTripPath, id), "")

			assert.Equal(t, got.Code, tc.wantStatus, "%s", got.Body.String())
			if tc.wantStatus != http.StatusOK {
				responseSnaps.MatchStandaloneJSON(t, got.Body.String())
				return
			}

			responseSnaps.MatchStandaloneJSON(
				t, got.Body.String(),
				matchUUID("id", id),
				match.Custom("started_at", matchTimestamp),
			)
		})
	}
}

func TestFinishTrip(t *testing.T) {
	tests := []struct {
		name            string
		seedTrip        bool
		alreadyFinished bool
		wantStatus      int
	}{
		{
			name:       "finished",
			seedTrip:   true,
			wantStatus: http.StatusOK,
		},
		{
			name:            "already_finished",
			seedTrip:        true,
			alreadyFinished: true,
			wantStatus:      http.StatusConflict,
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
			if tc.alreadyFinished {
				f.finishTrip(t, id)
			}

			got := f.sendRequest(http.MethodPost, withTripID(tripv1.FinishTripPath, id), "")

			assert.Equal(t, got.Code, tc.wantStatus, "%s", got.Body.String())
			if tc.wantStatus != http.StatusOK {
				responseSnaps.MatchStandaloneJSON(t, got.Body.String())
				return
			}

			responseSnaps.MatchStandaloneJSON(
				t, got.Body.String(),
				matchUUID("id", id),
				match.Custom("started_at", matchTimestamp),
				match.Custom("finished_at", matchTimestamp),
			)
		})
	}
}

func TestHealthAndReady(t *testing.T) {
	f := newFixture(t)

	health := f.sendRequest(http.MethodGet, tripv1.HealthPath, "")
	assert.Equal(t, health.Code, http.StatusOK, "%s", health.Body.String())
	responseSnaps.MatchStandaloneJSON(t, health.Body.String())

	ready := f.sendRequest(http.MethodGet, tripv1.ReadyPath, "")
	assert.Equal(t, ready.Code, http.StatusOK, "%s", ready.Body.String())
	responseSnaps.MatchStandaloneJSON(t, ready.Body.String())
}
