package api_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestCreateTripPosition_CodeCreated_ActiveTrip(t *testing.T) {
	api := newServer(t)
	id := createTrip(t, api)

	api.Post(withTripID(positionsPath, id), requestJSON(t, "position.json")).
		CmpStatus(http.StatusCreated).
		CmpJSONBody(responseJSON("create-position-success.json", id))
}

func TestCreateTripPosition_CodeConflict_CompletedTrip(t *testing.T) {
	api := newServer(t)
	id := createTrip(t, api)

	api.Post(withTripID(finishTripPath, id), nil).
		CmpStatus(http.StatusOK)

	api.Post(withTripID(positionsPath, id), requestJSON(t, "position.json")).
		CmpStatus(http.StatusConflict).
		CmpJSONBody(responseJSON("trip_completed_problem.json"))
}

func TestCreateTripPosition_CodeNotFound_UnknownTripID(t *testing.T) {
	api := newServer(t)
	path := withTripID(positionsPath, uuid.NewString())

	api.Post(path, requestJSON(t, "position.json")).
		CmpStatus(http.StatusNotFound).
		CmpJSONBody(responseJSON("trip_not_found_problem.json"))
}

func TestListTripPositions_CodeOK_TripWithPositions(t *testing.T) {
	api := newServer(t)
	id := createTrip(t, api)
	createPath := withTripID(positionsPath, id)

	api.Post(createPath, requestJSON(t, "position.json")).
		CmpStatus(http.StatusCreated)

	api.Post(createPath, requestJSON(t, "position-second.json")).
		CmpStatus(http.StatusCreated)

	api.Get(withTripID(positionsPath, id)).
		CmpStatus(http.StatusOK).
		CmpJSONBody(responseJSON("list-positions-success.json", id))
}

func TestListTripPositions_CodeNotFound_UnknownTripID(t *testing.T) {
	api := newServer(t)

	api.Get(withTripID(positionsPath, uuid.NewString())).
		CmpStatus(http.StatusNotFound).
		CmpJSONBody(responseJSON("trip_not_found_problem.json"))
}
