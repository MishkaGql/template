package interceptor

import (
	"context"
	"log/slog"
	"runtime/debug"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/MishkaGql/template/internal/core/tracelog"
)

func Recover(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				tracelog.WithTrace(ctx, logger).Error(
					"gRPC panic",
					"panic", recovered,
					"stack", string(debug.Stack()),
				)
				resp, err = nil, status.Error(codes.Internal, "Internal server error")
			}
		}()

		return handler(ctx, req)
	}
}
