package rpctracing

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/MishkaGql/template/internal/config/metrics"
	"github.com/MishkaGql/template/internal/core/tracelog"
)

type Telemetry struct {
	serverDuration metric.Float64Histogram
	clientDuration metric.Float64Histogram
	logger         *slog.Logger
}

func New(meter metric.Meter, logger *slog.Logger) (*Telemetry, error) {
	instruments, err := metrics.NewRPC(meter)
	if err != nil {
		return nil, err
	}
	return &Telemetry{serverDuration: instruments.ServerDuration, clientDuration: instruments.ClientDuration, logger: logger}, nil
}

func (t *Telemetry) ServerInterceptors() []grpc.UnaryServerInterceptor {
	return []grpc.UnaryServerInterceptor{traceServer, t.observeServer, t.recoverServer}
}

func traceServer(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	ctx = otel.GetTextMapPropagator().Extract(ctx, metadataCarrier(md))
	ctx, span := otel.Tracer("grpc").Start(ctx, info.FullMethod, trace.WithSpanKind(trace.SpanKindServer))
	defer span.End()
	return handler(ctx, req)
}

func (t *Telemetry) observeServer(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	t.observe(ctx, t.serverDuration, start, info.FullMethod, err)
	tracelog.WithTrace(ctx, t.logger).Info("gRPC request", "method", info.FullMethod,
		"code", status.Code(err).String(), "duration", time.Since(start))
	return resp, err
}

func (t *Telemetry) recoverServer(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			tracelog.WithTrace(ctx, t.logger).Error("gRPC panic", "panic", recovered, "stack", string(debug.Stack()))
			resp, err = nil, status.Error(codes.Internal, "Internal server error")
		}
	}()
	return handler(ctx, req)
}

func (t *Telemetry) ClientInterceptor(ctx context.Context, method string, req, reply any, conn *grpc.ClientConn,
	invoke grpc.UnaryInvoker, opts ...grpc.CallOption,
) error {
	ctx, span := otel.Tracer("grpc").Start(ctx, method, trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()

	md, _ := metadata.FromOutgoingContext(ctx)
	if md == nil {
		md = metadata.MD{}
	}
	otel.GetTextMapPropagator().Inject(ctx, metadataCarrier(md))
	ctx = metadata.NewOutgoingContext(ctx, md)

	start := time.Now()
	err := invoke(ctx, method, req, reply, conn, opts...)
	t.observe(ctx, t.clientDuration, start, method, err)
	return err
}

func (t *Telemetry) observe(ctx context.Context, histogram metric.Float64Histogram, start time.Time, method string, err error) {
	code := status.Code(err)
	attrs := []attribute.KeyValue{attribute.String("rpc.method", method), attribute.Int("rpc.grpc.status_code", int(code))}
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attrs...)
	if code != codes.OK {
		span.SetStatus(otelcodes.Error, code.String())
	}
	histogram.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(attrs...))
}

type metadataCarrier metadata.MD

func (c metadataCarrier) Get(key string) string {
	if values := metadata.MD(c).Get(key); len(values) != 0 {
		return values[0]
	}
	return ""
}

func (c metadataCarrier) Set(key, value string) { metadata.MD(c).Set(key, value) }

func (c metadataCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for key := range c {
		keys = append(keys, key)
	}
	return keys
}
