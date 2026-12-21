package push_test

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	noopmetric "go.opentelemetry.io/otel/metric/noop"
	nooptrace "go.opentelemetry.io/otel/trace/noop"
	"google.golang.org/grpc"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/gen/proto/push/v1"
	"github.com/MishkaGql/template/internal/core/infra/gateway"
)

type pushServer struct {
	pushv1.UnimplementedPushServiceServer
	handle func(context.Context, *pushv1.SendPushRequest) error
}

func (s pushServer) SendPush(ctx context.Context, req *pushv1.SendPushRequest) (*pushv1.SendPushResponse, error) {
	return &pushv1.SendPushResponse{}, s.handle(ctx, req)
}

func newTestClient(
	t *testing.T,
	timeout time.Duration,
	handler func(context.Context, *pushv1.SendPushRequest) error,
) *gateway.PushClient {
	t.Helper()

	var listen net.ListenConfig
	listener, err := listen.Listen(t.Context(), "tcp", "127.0.0.1:0")
	assert.NilError(t, err)
	server := grpc.NewServer()
	pushv1.RegisterPushServiceServer(server, pushServer{handle: handler})
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		if err := <-done; !errors.Is(err, grpc.ErrServerStopped) {
			assert.NilError(t, err)
		}
	})

	client, err := gateway.NewPushClient(
		listener.Addr().String(),
		timeout,
		noopmetric.NewMeterProvider().Meter("push-test"),
		nooptrace.NewTracerProvider().Tracer("push-test"),
	)
	assert.NilError(t, err)
	t.Cleanup(func() { assert.NilError(t, client.Close()) })
	return client
}
