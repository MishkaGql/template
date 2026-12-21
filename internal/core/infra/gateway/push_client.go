package gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/MishkaGql/template/gen/proto/push/v1"
)

type PushClient struct {
	api     pushv1.PushServiceClient
	conn    *grpc.ClientConn
	timeout time.Duration
}

func NewPushClient(
	addr string,
	timeout time.Duration,
	meter metric.Meter,
	tracer trace.Tracer,
) (*PushClient, error) {
	duration := NewPushMetrics(meter)
	interceptor := PushInterceptor(tracer, duration)
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDisableServiceConfig(),
		grpc.WithUnaryInterceptor(interceptor),
	)
	if err != nil {
		return nil, fmt.Errorf("create Push Service connection: %w", err)
	}
	return &PushClient{
		api:     pushv1.NewPushServiceClient(conn),
		conn:    conn,
		timeout: timeout,
	}, nil
}

func (c *PushClient) RequestPosition(ctx context.Context, tripID, driverID uuid.UUID) error {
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

func (c *PushClient) Close() error { return c.conn.Close() }
