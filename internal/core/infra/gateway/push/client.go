package push

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pushv1 "github.com/MishkaGql/template/gen/push/v1"
)

type Client struct {
	api     pushv1.PushServiceClient
	conn    *grpc.ClientConn
	timeout time.Duration
}

func New(addr string, timeout time.Duration, interceptor grpc.UnaryClientInterceptor) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(interceptor))
	if err != nil {
		return nil, fmt.Errorf("create Push Service connection: %w", err)
	}
	return &Client{api: pushv1.NewPushServiceClient(conn), conn: conn, timeout: timeout}, nil
}

func (c *Client) RequestPosition(ctx context.Context, tripID, driverID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	_, err := c.api.SendPush(ctx, &pushv1.SendPushRequest{
		RequestId:   uuid.NewString(),
		RecipientId: driverID.String(),
		Kind:        pushv1.PushKind_PUSH_KIND_REQUEST_POSITION,
		Data:        map[string]string{"trip_id": tripID.String()},
	})
	if err != nil {
		return fmt.Errorf("request position (%s): %w", status.Code(err), err)
	}
	return nil
}

func (c *Client) Close() error { return c.conn.Close() }
