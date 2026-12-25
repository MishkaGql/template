package gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"github.com/MishkaGql/template/gen/proto/push/v1"
)

type PushClient struct {
	api     pushv1.PushServiceClient
	timeout time.Duration
}

func NewPushClient(timeout time.Duration, client *grpc.ClientConn) *PushClient {
	return &PushClient{
		api:     pushv1.NewPushServiceClient(client),
		timeout: timeout,
	}
}

func (c *PushClient) RequestPosition(ctx context.Context, tripID, driverID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if _, err := c.api.SendPush(ctx, &pushv1.SendPushRequest{
		RequestId:   uuid.NewString(),
		RecipientId: driverID.String(),
		Kind:        pushv1.PushKind_PUSH_KIND_REQUEST_POSITION,
		Data:        map[string]string{"trip_id": tripID.String()},
	}); err != nil {
		return fmt.Errorf("request position (%s): %w", status.Code(err), err)
	}

	return nil
}
