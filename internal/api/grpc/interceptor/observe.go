package interceptor

import (
	"context"
	"log/slog"
	"strings"
	"time"

	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	grpcsemconv "go.opentelemetry.io/otel/semconv/v1.38.0"
	"go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/MishkaGql/template/internal/core/tracelog"
)

func Observe(histogram metric.Float64Histogram, logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)

		elapsed, code := time.Since(start), status.Code(err)
		statusAttr := grpcsemconv.RPCGRPCStatusCodeKey.Int(int(code))

		span := trace.SpanFromContext(ctx)
		span.SetAttributes(statusAttr)
		if code != codes.OK {
			span.SetAttributes(semconv.ErrorTypeKey.String(code.String()))
			span.SetStatus(otelcodes.Error, code.String())
		}

		histogram.Record(ctx, elapsed.Seconds(), metric.WithAttributes(
			semconv.RPCMethod(strings.TrimPrefix(info.FullMethod, "/")),
			statusAttr,
		))

		tracelog.WithTrace(ctx, logger).Info(
			"gRPC request",
			"method", info.FullMethod,
			"code", code.String(),
			"duration", elapsed,
		)

		return resp, err
	}
}
