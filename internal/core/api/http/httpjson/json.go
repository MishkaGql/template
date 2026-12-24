package httpjson

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/MishkaGql/template/internal/core/errs"
)

type MIME string

const (
	MIMEJSON        MIME = "application/json"
	MIMEProblemJSON MIME = "application/problem+json"
)

const internalErrorJSON = `{
	"type":"https://tripgo.example/problems/internal-error",
	"title":"Internal Server Error",
	"status":500,
	"code":"` + string(errs.CodeInternalError) + `",
	"detail":"Internal server error"
}`

func Parse(r *http.Request, data any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()

	if err := d.Decode(data); err != nil {
		return errs.NewValidation()
	}

	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return errs.NewValidation()
	}

	return nil
}

func SendResponse(w http.ResponseWriter, data any) {
	Send(w, MIMEJSON, http.StatusOK, data)
}

func Send(w http.ResponseWriter, mime MIME, status int, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		w.Header().Set("Content-Type", string(MIMEProblemJSON))
		w.WriteHeader(http.StatusInternalServerError)

		_, _ = w.Write([]byte(internalErrorJSON))
		return
	}

	w.Header().Set("Content-Type", string(mime))
	w.WriteHeader(status)

	_, _ = w.Write(body)
}
