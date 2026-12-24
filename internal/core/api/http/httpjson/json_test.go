package httpjson

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	serviceApi "github.com/MishkaGql/template/gen/openapi/service"
	"github.com/MishkaGql/template/gen/openapi/trip/v1"
	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/errs/errstest"
)

func TestParse_Success(t *testing.T) {
	const request = `{"price":1450}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(request))

	var got struct {
		Price int `json:"price"`
	}

	if err := Parse(req, &got); err != nil {
		t.Fatalf("Parse(%q): unexpected error: %v", request, err)
	}

	if got.Price != 1450 {
		t.Errorf("Parse(%q) price = %d, want %d", request, got.Price, 1450)
	}
}

func TestParse_CodeInvalidRequest(t *testing.T) {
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
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			var got struct {
				Price int `json:"price"`
			}

			err := Parse(req, &got)
			errstest.AssertCode(t, err, errs.CodeInvalidRequest)
		})
	}
}

func TestSendResponse_Success(t *testing.T) {
	want := serviceApi.HealthResponse{Status: serviceApi.Ok}
	rec := httptest.NewRecorder()

	SendResponse(rec, want)

	if rec.Code != http.StatusOK {
		t.Errorf("SendResponse() status = %d, want 200", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("SendResponse() content type = %q, want application/json", got)
	}

	var got serviceApi.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode SendResponse() response: %v", err)
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SendResponse() mismatch (-want +got):\n%s", diff)
	}
}

func TestSendResponse_InternalError_MarshallNan(t *testing.T) {
	data := tripv1.Coordinates{Latitude: math.NaN()}
	rec := httptest.NewRecorder()

	Send(rec, MIMEJSON, http.StatusCreated, data)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Send() status = %d, want 500", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Send() content type = %q, want application/problem+json", got)
	}

	var got tripv1.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode Send() problem: %v", err)
	}

	detail := "Internal server error"
	def, _ := definitionByCode[errs.CodeInternalError]

	want := tripv1.Problem{
		Type:   getType(errs.CodeInternalError),
		Title:  def.title,
		Status: def.status,
		Code:   string(errs.CodeInternalError),
		Detail: &detail,
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Send() problem mismatch (-want +got):\n%s", diff)
	}
}
