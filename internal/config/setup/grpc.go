package setup

import (
	"log/slog"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	grpcHealth "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	tripv1 "github.com/MishkaGql/template/gen/trip/v1"
	grpcTrip "github.com/MishkaGql/template/internal/api/grpc/trip"
	"github.com/MishkaGql/template/internal/config/observability/rpctracing"
	application "github.com/MishkaGql/template/internal/core/application/trip"
)

func NewGRPC(service application.UseCases, cancelPending func(uuid.UUID), logger *slog.Logger, rpc *rpctracing.Telemetry) (*grpc.Server, *health.Server) {
	server := grpc.NewServer(grpc.ChainUnaryInterceptor(rpc.ServerInterceptors()...))
	tripv1.RegisterTripServiceServer(server, grpcTrip.NewHandler(service, cancelPending, logger))

	healthServer := health.NewServer()
	healthServer.SetServingStatus(tripv1.TripService_ServiceDesc.ServiceName, grpcHealth.HealthCheckResponse_SERVING)
	grpcHealth.RegisterHealthServer(server, healthServer)
	reflection.Register(server)
	return server, healthServer
}
