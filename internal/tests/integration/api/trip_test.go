package api_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/maxatome/go-testdeep/td"
)

func TestCreateTrip_CodeCreated_ValidRequest(t *testing.T) {
	api := newServer(t)
	id := createTrip(t, api)

	api.CmpHeader(td.SuperMapOf(http.Header{
		"Location": {withTripID(getTripPath, id)},
	}, nil))

	var count int
	err := pool.QueryRow(t.Context(), "SELECT count(*) FROM trips WHERE id = $1", id).Scan(&count)
	api.T().CmpNoError(err)
	api.T().Cmp(count, 1)
}

func TestCreateTrip_CodeConflict_ActiveTripExists(t *testing.T) {
	api := newServer(t)
	createTrip(t, api)

	api.Post(createTripPath, requestJSON(t, createTripRequest)).
		CmpStatus(http.StatusConflict).
		CmpJSONBody(responseJSON("driver_busy_problem.json"))
}

func TestCreateTrip_CodeBadRequest_InvalidBody(t *testing.T) {
	api := newServer(t)

	api.Post(createTripPath, requestJSON(t, "trip-invalid.json")).
		CmpStatus(http.StatusBadRequest).
		CmpJSONBody(responseJSON("invalid_request_problem.json"))
}

func TestGetTrip_CodeOK_ExistingTripID(t *testing.T) {
	api := newServer(t)
	id := createTrip(t, api)

	api.Get(withTripID(getTripPath, id)).
		CmpStatus(http.StatusOK).
		CmpJSONBody(responseJSON("get-trip-success.json", id))
}

func TestGetTrip_CodeNotFound_UnknownTripID(t *testing.T) {
	api := newServer(t)

	api.Get(withTripID(getTripPath, uuid.NewString())).
		CmpStatus(http.StatusNotFound).
		CmpJSONBody(responseJSON("trip_not_found_problem.json"))
}

func TestGetTrip_CodeBadRequest_InvalidTripID(t *testing.T) {
	api := newServer(t)

	api.Get(withTripID(getTripPath, "bad")).
		CmpStatus(http.StatusBadRequest).
		CmpJSONBody(responseJSON("invalid_request_problem.json"))
}

func TestFinishTrip_CodeOK_ActiveTrip(t *testing.T) {
	api := newServer(t)
	id := createTrip(t, api)

	api.Post(withTripID(finishTripPath, id), nil).
		CmpStatus(http.StatusOK).
		CmpJSONBody(responseJSON("finish-trip-success.json", id))
}

func TestFinishTrip_CodeConflict_CompletedTrip(t *testing.T) {
	api := newServer(t)
	id := createTrip(t, api)

	api.Post(withTripID(finishTripPath, id), nil).
		CmpStatus(http.StatusOK)

	api.Post(withTripID(finishTripPath, id), nil).
		CmpStatus(http.StatusConflict).
		CmpJSONBody(responseJSON("trip_completed_problem.json"))
}

func TestFinishTrip_CodeNotFound_UnknownTripID(t *testing.T) {
	api := newServer(t)

	api.Post(withTripID(finishTripPath, uuid.NewString()), nil).
		CmpStatus(http.StatusNotFound).
		CmpJSONBody(responseJSON("trip_not_found_problem.json"))
}

func TestHealthAndReady_CodeOK(t *testing.T) {
	api := newServer(t)

	api.Get(healthPath).
		CmpStatus(http.StatusOK).
		CmpJSONBody(responseJSON("health.json"))

	api.Get(readyPath).
		CmpStatus(http.StatusOK).
		CmpJSONBody(responseJSON("ready.json"))
}
