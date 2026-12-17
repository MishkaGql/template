package middleware

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	tripv1 "github.com/MishkaGql/template/gen/openapi/trip/v1"
)

func TestRecover_Problem_Panic(t *testing.T) {
	mux := chi.NewRouter()

	mux.Use(WrapResponseWriter)
	mux.Use(Recover(slog.New(slog.DiscardHandler)))

	mux.Get(PatternPath, func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, GetPath(1), nil)
	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))

	var problem tripv1.Problem
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem))

	// вернутся
	detail := "Internal server error"
	require.Equal(t, tripv1.Problem{
		Type:   "https://tripgo.example/problems/internal-error",
		Title:  "Internal Server Error",
		Status: http.StatusInternalServerError,
		Code:   string(errs.CodeInternalError),
		Detail: &detail,
	}, problem)
}

func TestRecover_Success(t *testing.T) {
	mux := chi.NewRouter()

	mux.Use(WrapResponseWriter)
	mux.Use(Recover(slog.New(slog.DiscardHandler)))

	mux.Get(PatternPath, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, PatternPath, nil)
	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Empty(t, rec.Body.Bytes())
}
