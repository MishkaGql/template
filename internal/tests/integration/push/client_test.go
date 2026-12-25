package push_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gotest.tools/v3/assert"

	"github.com/MishkaGql/template/gen/proto/push/v1"
)

func TestRequestPosition_SendsPush(t *testing.T) {
	tripID, driverID := uuid.New(), uuid.New()
	requests := make(chan *pushv1.SendPushRequest, 1)
	client := newTestClient(t, time.Second, func(_ context.Context, req *pushv1.SendPushRequest) error {
		requests <- req
		return nil
	})

	assert.NilError(t, client.RequestPosition(t.Context(), tripID, driverID))

	req := <-requests
	_, err := uuid.Parse(req.GetRequestId())
	assert.NilError(t, err)
	assert.Equal(t, req.GetRecipientId(), driverID.String())
	assert.Equal(t, req.GetKind(), pushv1.PushKind_PUSH_KIND_REQUEST_POSITION)
	assert.DeepEqual(t, req.GetData(), map[string]string{"trip_id": tripID.String()})
}

func TestRequestPosition_ReturnsGRPCStatus_ServerError(t *testing.T) {
	for _, code := range []codes.Code{
		codes.InvalidArgument,
		codes.Internal,
		codes.Unavailable,
		codes.DeadlineExceeded,
		codes.ResourceExhausted,
	} {
		t.Run(code.String(), func(t *testing.T) {
			client := newTestClient(t, time.Second, func(_ context.Context, _ *pushv1.SendPushRequest) error {
				return status.Error(code, "stub failure")
			})
			err := client.RequestPosition(t.Context(), uuid.New(), uuid.New())
			assert.Equal(t, status.Code(err), code)

			var rpcErr interface{ GRPCStatus() *status.Status }
			assert.Assert(t, errors.As(err, &rpcErr))
			assert.Equal(t, rpcErr.GRPCStatus().Code(), code)
		})
	}
}

func TestRequestPosition_CodeDeadlineExceeded_ServerTimeout(t *testing.T) {
	client := newTestClient(t, 100*time.Millisecond, func(ctx context.Context, _ *pushv1.SendPushRequest) error {
		<-ctx.Done()
		return status.FromContextError(ctx.Err()).Err()
	})
	err := client.RequestPosition(t.Context(), uuid.New(), uuid.New())
	assert.Equal(t, status.Code(err), codes.DeadlineExceeded)
}
