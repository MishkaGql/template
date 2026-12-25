package interceptor

import (
	"context"
	"strings"

	"go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"

	"github.com/MishkaGql/template/internal/telemetry"
)

func Tracing() grpc.UnaryServerInterceptor {
	tracer := telemetry.Tracer()

	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		method := strings.TrimPrefix(info.FullMethod, "/")
		ctx, span := tracer.Start(
			ctx,
			method,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(semconv.RPCSystemNameGRPC, semconv.RPCMethod(method)),
		)
		defer span.End()

		return handler(ctx, req)
	}
}
