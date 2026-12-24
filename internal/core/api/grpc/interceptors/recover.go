package interceptor

import (
	"context"
	"log/slog"
	"runtime/debug"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Recover(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		defer func() {
			if rec := recover(); rec != nil {
				log.ErrorContext(ctx,
					"gRPC panic",
					"panic", rec,
					"stack", string(debug.Stack()),
				)
				resp, err = nil, status.Error(codes.Internal, "Internal server error")
			}
		}()

		return handler(ctx, req)
	}
}
