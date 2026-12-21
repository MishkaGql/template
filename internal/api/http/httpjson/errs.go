package httpjson

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/trace"

	"github.com/MishkaGql/template/gen/openapi/trip/v1"
	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

const baseURL = "https://tripgo.example/problems/"

type definition struct {
	title  string
	status int32
}

var definitionByCode = map[errs.Code]definition{
	errs.CodeInvalidRequest:       {title: "Invalid request", status: http.StatusBadRequest},
	errs.CodeInternalError:        {title: "Internal Server Error", status: http.StatusInternalServerError},
	errs.CodeMethodNotAllowed:     {title: "Method not allowed", status: http.StatusMethodNotAllowed},
	errs.CodePathNotFound:         {title: "Route not found", status: http.StatusNotFound},
	trip.CodeDriverBusy:           {title: "Driver busy", status: http.StatusConflict},
	trip.CodeUserBusy:             {title: "User busy", status: http.StatusConflict},
	trip.CodeTripNotFound:         {title: "Trip not found", status: http.StatusNotFound},
	trip.CodeTripAlreadyCompleted: {title: "Trip completed", status: http.StatusConflict},
	trip.CodeIdempotencyConflict:  {title: "Idempotency conflict", status: http.StatusConflict},
}

func SendError(ctx context.Context, log *slog.Logger, w http.ResponseWriter, err error) {
	problem := buildProblem(ctx, err, log)
	if problem.Status == http.StatusInternalServerError {
		tracelog.WithTrace(ctx, log).
			ErrorContext(ctx, "request failed", "error", err)
	}

	Send(w, MIMEProblemJSON, int(problem.Status), problem)
}

func buildProblem(ctx context.Context, err error, log *slog.Logger) tripv1.Problem {
	log = tracelog.WithTrace(ctx, log)
	e, ok := errs.AsError(err)
	if !ok {
		log.Warn("catch unsupported error type",
			"type", fmt.Sprintf("%T", err),
			"error", err,
		)
		e = errs.NewInternal(nil)
	}

	def, ok := definitionByCode[e.Code()]
	if !ok {
		log.Warn("catch unsupported error сode",
			"code", e.Code(),
		)
		e = errs.NewInternal(nil)
		def = definitionByCode[errs.CodeInternalError]
	}

	return tripv1.Problem{
		Title:    def.title,
		Detail:   e.Message(),
		Code:     string(e.Code()),
		Type:     getType(e.Code()),
		Status:   def.status,
		Instance: instanceOf(ctx),
	}
}

func getType(code errs.Code) string {
	return baseURL + strings.ReplaceAll(string(code), "_", "-")
}

func instanceOf(ctx context.Context) *string {
	spanCtx := trace.SpanContextFromContext(ctx)
	if !spanCtx.IsValid() {
		return nil
	}

	instance := baseURL + "instances/" + spanCtx.TraceID().String()

	return &instance
}
