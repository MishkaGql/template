package push_test

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/gen/proto/push/v1"
	"github.com/MishkaGql/template/internal/core/infra/gateway/grpc/push"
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

	listener := bufconn.Listen(1024 * 1024)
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

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
	)
	assert.NilError(t, err)
	t.Cleanup(func() { assert.NilError(t, conn.Close()) })
	return gateway.NewPushClient(timeout, conn)
}
