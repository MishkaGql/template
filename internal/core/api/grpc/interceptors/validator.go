package interceptor

import (
	"context"
	"errors"
	"log/slog"

	"buf.build/go/protovalidate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func Validator(validator protovalidate.Validator, log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		msg, ok := req.(proto.Message)
		if !ok {
			log.ErrorContext(ctx, "message does not match proto.Message")
			return nil, status.Error(codes.Internal, "Internal server error")
		}

		if err := validator.Validate(msg); err != nil {
			if _, ok := errors.AsType[*protovalidate.ValidationError](err); ok {
				return nil, status.Error(codes.InvalidArgument, "Request validation failed")
			}

			log.ErrorContext(ctx, "compile or runtime error", "error", err)
			return nil, status.Error(codes.Internal, "Internal server error")
		}

		return handler(ctx, req)
	}
}
