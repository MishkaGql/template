package container

import (
	"fmt"
	"log/slog"

	"buf.build/go/protovalidate"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"

	tripv1 "github.com/MishkaGql/template/gen/proto/trip/v1"
	"github.com/MishkaGql/template/internal/config"
	serverInterceptors "github.com/MishkaGql/template/internal/core/api/grpc/interceptors"
	tripgrpc "github.com/MishkaGql/template/internal/core/api/grpc/trip"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	clientInterceptors "github.com/MishkaGql/template/internal/core/infra/gateway/grpc/interceptors"

	_ "google.golang.org/grpc/balancer/roundrobin"
)

func NewGRPCServer(
	cfg config.GRPCServerConfig,
	tripService *tripapp.Service,
	cancelPending func(uuid.UUID),
	log *slog.Logger,
) (*grpc.Server, *health.Server, error) {
	validator, err := protovalidate.New()
	if err != nil {
		return nil, nil, fmt.Errorf("create protovalidate validator: %w", err)
	}

	server := grpc.NewServer(
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime: cfg.MinTime,
		}),

		grpc.KeepaliveParams(
			keepalive.ServerParameters{
				MaxConnectionIdle: cfg.MaxConnectionIdle,
				Time:              cfg.Time,
				Timeout:           cfg.Timeout,
			},
		),

		grpc.ChainUnaryInterceptor(
			serverInterceptors.Tracing(),
			serverInterceptors.Observe(serverInterceptors.NewServerMetrics(), log),
			serverInterceptors.Recover(log),
			serverInterceptors.Validator(validator, log),
		),
	)
	tripv1.RegisterTripServiceServer(
		server,
		tripgrpc.NewHandler(tripService, cancelPending, log),
	)

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)

	reflection.Register(server)

	return server, healthServer, nil
}

func NewGRPCClient(addr string, cfg config.GRPCClientConfig, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	baseOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(cfg.ServiceConfig()),
		grpc.WithChainUnaryInterceptor(
			clientInterceptors.ClientInterceptor(clientInterceptors.NewClientMetrics()),
		),
	}

	baseOpts = append(baseOpts, opts...)

	client, err := grpc.NewClient(addr, baseOpts...)
	if err != nil {
		return nil, fmt.Errorf("create gRPC client connection: %w", err)
	}

	return client, nil
}
