package interceptors

import (
	"context"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	oldsemconv "go.opentelemetry.io/otel/semconv/v1.38.0"
	newsemconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	grpccodes "google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/MishkaGql/template/internal/telemetry"
)

func ClientInterceptor(histogram metric.Float64Histogram) grpc.UnaryClientInterceptor {
	tracer := telemetry.Tracer()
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
			ctx,
			rpcMethod,
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(
				newsemconv.RPCSystemNameGRPC,
				newsemconv.RPCMethod(rpcMethod),
			),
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
		statusAttr := oldsemconv.RPCGRPCStatusCodeKey.Int(int(code))
		span.SetAttributes(statusAttr)

		if code != grpccodes.OK {
			span.SetStatus(otelcodes.Error, code.String())
		}

		histogram.Record(
			ctx,
			elapsed.Seconds(),
			metric.WithAttributes(newsemconv.RPCMethod(rpcMethod), statusAttr),
		)

		return err
	}
}
