package trip

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

func (h *Handler) rpcError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if app, ok := errs.AsError(err); ok {
		switch app.Code() {
		case errs.InvalidRequest:
			return status.Error(codes.InvalidArgument, "Request validation failed")
		case trip.CodeTripNotFound:
			return status.Error(codes.NotFound, "Trip was not found")
		case trip.CodeTripAlreadyCompleted:
			return status.Error(codes.FailedPrecondition, "Trip is already completed")
		case trip.CodeDriverBusy:
			return status.Error(codes.AlreadyExists, "Driver already has an active trip")
		case trip.CodeUserBusy:
			return status.Error(codes.AlreadyExists, "User already has an active trip")
		}
	}
	tracelog.WithTrace(ctx, h.logger).Error("gRPC trip operation failed", "error", err)
	return status.Error(codes.Internal, "Internal server error")
}
