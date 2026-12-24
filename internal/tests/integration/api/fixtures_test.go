package api_test

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/maxatome/go-testdeep/helpers/tdhttp"
	"github.com/maxatome/go-testdeep/td"
)

const createTripRequest = "trip.json"

const (
	createTripPath = "/api/v1/trips"
	getTripPath    = "/api/v1/trips/{tripId}"
	finishTripPath = "/api/v1/trips/{tripId}/finish"
	positionsPath  = "/api/v1/trips/{tripId}/positions"
	healthPath     = "/health"
	readyPath      = "/ready"
)

func createTrip(t *testing.T, api *tdhttp.TestAPI) string {
	t.Helper()

	var id string
	api.Post("/api/v1/trips", requestJSON(t, createTripRequest)).
		CmpStatus(http.StatusCreated).
		CmpJSONBody(responseJSON("create-trip-success.json", td.Catch(&id, td.NotEmpty())))

	return id
}

func requestJSON(t *testing.T, name string) io.Reader {
	t.Helper()

	root, err := os.OpenRoot("testdata/request")
	td.Require(t).CmpNoError(err)
	t.Cleanup(func() { _ = root.Close() })

	body, err := root.ReadFile(name)
	td.Require(t).CmpNoError(err)

	return bytes.NewReader(body)
}

func responseJSON(name string, params ...any) td.TestDeep {
	return td.JSON("testdata/response/"+name, params...)
}

func withTripID(path, id string) string {
	return strings.ReplaceAll(path, "{tripId}", url.PathEscape(id))
}
