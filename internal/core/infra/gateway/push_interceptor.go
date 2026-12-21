package gateway

import (
	"context"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	grpcsemconv "go.opentelemetry.io/otel/semconv/v1.38.0"
	"go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func PushInterceptor(tracer trace.Tracer, histogram metric.Float64Histogram) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		conn *grpc.ClientConn,
		invoke grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		rpcMethod := strings.TrimPrefix(method, "/")
		ctx, span := tracer.Start(
			ctx, rpcMethod,
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(semconv.RPCSystemNameGRPC, semconv.RPCMethod(rpcMethod)),
		)
		defer span.End()

		carrier := propagation.MapCarrier{}
		otel.GetTextMapPropagator().Inject(ctx, carrier)

		md, _ := metadata.FromOutgoingContext(ctx)
		if md == nil {
			md = metadata.MD{}
		}
		for key, value := range carrier {
			md.Set(key, value)
		}
		ctx = metadata.NewOutgoingContext(ctx, md)

		start := time.Now()
		err := invoke(ctx, method, req, reply, conn, opts...)
		elapsed := time.Since(start)
		code := status.Code(err)
		statusAttr := grpcsemconv.RPCGRPCStatusCodeKey.Int(int(code))

		span.SetAttributes(statusAttr)
		if code != codes.OK {
			span.SetAttributes(semconv.ErrorTypeKey.String(code.String()))
			span.SetStatus(otelcodes.Error, code.String())
		}
		histogram.Record(ctx, elapsed.Seconds(), metric.WithAttributes(semconv.RPCMethod(rpcMethod), statusAttr))

		return err
	}
}
