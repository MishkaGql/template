package interceptor

import (
	"context"
	"log/slog"
	"strings"
	"time"

	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	oldsemconv "go.opentelemetry.io/otel/semconv/v1.38.0"
	newsemconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Observe(histogram metric.Float64Histogram, log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		elapsed := time.Since(start)

		code := status.Code(err)
		statusAttr := oldsemconv.RPCGRPCStatusCodeKey.Int(int(code))

		span := trace.SpanFromContext(ctx)
		span.SetAttributes(statusAttr)
		if code != codes.OK {
			span.SetStatus(otelcodes.Error, code.String())
		}

		histogram.Record(ctx, elapsed.Seconds(), metric.WithAttributes(
			newsemconv.RPCMethod(strings.TrimPrefix(info.FullMethod, "/")),
			statusAttr,
		))

		log.InfoContext(ctx,
			"gRPC request",
			"method", info.FullMethod,
			"code", code.String(),
			"duration", elapsed,
		)

		return resp, err
	}
}
