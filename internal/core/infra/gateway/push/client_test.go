package push

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pushv1 "github.com/MishkaGql/template/gen/push/v1"
)

func TestRequestPosition(t *testing.T) {
	tripID, driverID := uuid.New(), uuid.New()
	requests := make(chan *pushv1.SendPushRequest, 1)
	client := newTestClient(t, time.Second, func(_ context.Context, req *pushv1.SendPushRequest) error {
		requests <- req
		return nil
	})

	require.NoError(t, client.RequestPosition(t.Context(), tripID, driverID))
	req := <-requests
	_, err := uuid.Parse(req.GetRequestId())
	require.NoError(t, err)
	require.Equal(t, driverID.String(), req.GetRecipientId())
	require.Equal(t, pushv1.PushKind_PUSH_KIND_REQUEST_POSITION, req.GetKind())
	require.Equal(t, map[string]string{"trip_id": tripID.String()}, req.GetData())
}

func TestRequestPosition_Status(t *testing.T) {
	for _, code := range []codes.Code{codes.InvalidArgument, codes.Internal, codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted} {
		t.Run(code.String(), func(t *testing.T) {
			client := newTestClient(t, time.Second, func(_ context.Context, _ *pushv1.SendPushRequest) error {
				return status.Error(code, "stub failure")
			})
			err := client.RequestPosition(t.Context(), uuid.New(), uuid.New())
			require.Equal(t, code, status.Code(err))
			var rpcErr interface{ GRPCStatus() *status.Status }
			require.ErrorAs(t, err, &rpcErr)
			require.Equal(t, code, rpcErr.GRPCStatus().Code())
		})
	}
}

func TestRequestPosition_Deadline(t *testing.T) {
	client := newTestClient(t, 100*time.Millisecond, func(ctx context.Context, _ *pushv1.SendPushRequest) error {
		<-ctx.Done()
		return status.FromContextError(ctx.Err()).Err()
	})
	err := client.RequestPosition(t.Context(), uuid.New(), uuid.New())
	require.Equal(t, codes.DeadlineExceeded, status.Code(err))
}

type pushServer struct {
	pushv1.UnimplementedPushServiceServer
	handle func(context.Context, *pushv1.SendPushRequest) error
}

func (s pushServer) SendPush(ctx context.Context, req *pushv1.SendPushRequest) (*pushv1.SendPushResponse, error) {
	return &pushv1.SendPushResponse{}, s.handle(ctx, req)
}

func newTestClient(t *testing.T, timeout time.Duration, handler func(context.Context, *pushv1.SendPushRequest) error) *Client {
	t.Helper()

	var listen net.ListenConfig
	listener, err := listen.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	server := grpc.NewServer()
	pushv1.RegisterPushServiceServer(server, pushServer{handle: handler})
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		if err := <-done; !errors.Is(err, grpc.ErrServerStopped) {
			require.NoError(t, err)
		}
	})

	client, err := New(listener.Addr().String(), timeout, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	return client
}
