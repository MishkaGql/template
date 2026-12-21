package trip

import (
	"context"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

func (h *Handler) rpcError(ctx context.Context, err error) error {
	if e, ok := errs.AsError(err); ok {
		switch e.Code() {
		case errs.CodeInvalidRequest:
			return status.Error(codes.InvalidArgument, "Request validation failed")

		case trip.CodeTripNotFound:
			return status.Error(codes.NotFound, "Trip was not found")

		case trip.CodeTripAlreadyCompleted:
			return status.Error(codes.FailedPrecondition, "Trip is already completed")

		case trip.CodeDriverBusy:
			return statusWithReason(
				codes.AlreadyExists,
				"Driver already has an active trip",
				string(trip.CodeDriverBusy),
			)

		case trip.CodeUserBusy:
			return statusWithReason(
				codes.AlreadyExists,
				"User already has an active trip",
				string(trip.CodeUserBusy),
			)
		}
	}

	tracelog.WithTrace(ctx, h.logger).
		Error("gRPC trip operation failed", "error", err)
	return status.Error(codes.Internal, "Internal server error")
}

func statusWithReason(code codes.Code, msg, reason string) error {
	st := status.New(code, msg)
	details := &errdetails.ErrorInfo{
		Reason: reason,
	}

	stWithDetails, err := st.WithDetails(details)
	if err != nil {
		return st.Err()
	}

	return stWithDetails.Err()
}
