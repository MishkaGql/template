package httpjson

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	api "github.com/MishkaGql/template/gen/tripapi"
	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/errs/errstest"
)

func TestParseDecodesRequestValidJSON(t *testing.T) {
	type requestBody struct {
		Price int `json:"price"`
	}

	const body = `{"price":1450}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	var got requestBody
	if err := Parse(req, &got); err != nil {
		t.Fatalf("Parse(%q): unexpected error: %v", body, err)
	}

	if want := 1450; got.Price != want {
		t.Errorf("Parse(%q) price = %d, want %d", body, got.Price, want)
	}
}

func TestParseCodeInvalidRequestInvalidJSONBody(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"WrongFieldType", `{"price":"1450"}`},
		{"MultipleJSONValues", `{"price":1}{"price":2}`},
		{"UnknownField", `{"unknown":1}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			var got struct {
				Price int `json:"price"`
			}

			err := Parse(req, &got)
			errstest.AssertCode(t, err, errs.InvalidRequest)
		})
	}
}

func TestSendResponseCodeOKEncodableData(t *testing.T) {
	t.Parallel()

	want := api.HealthResponse{Status: api.Ok}
	rec := httptest.NewRecorder()

	SendResponse(rec, want)

	if rec.Code != http.StatusOK {
		t.Errorf("SendResponse() status = %d, want 200", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("SendResponse() content type = %q, want application/json", got)
	}

	var got api.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode SendResponse() response: %v", err)
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SendResponse() mismatch (-want +got):\n%s", diff)
	}
}

func TestSendCodeInternalErrorMarshalFailed(t *testing.T) {
	t.Parallel()

	data := api.Coordinates{Latitude: math.NaN()}
	rec := httptest.NewRecorder()

	Send(rec, MIMEJSON, http.StatusCreated, data)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Send() status = %d, want 500", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Send() content type = %q, want application/problem+json", got)
	}

	var got api.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode Send() problem: %v", err)
	}

	detail := "Internal server error"
	want := api.Problem{
		Type:   "https://tripgo.example/problems/internal-error",
		Title:  "Internal Server Error",
		Status: 500,
		Code:   "internal_error",
		Detail: &detail,
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Send() problem mismatch (-want +got):\n%s", diff)
	}
}
