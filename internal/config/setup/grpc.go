package setup

import (
	"fmt"
	"log/slog"

	"buf.build/go/protovalidate"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	grpcHealth "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/MishkaGql/template/gen/proto/trip/v1"
	"github.com/MishkaGql/template/internal/api/grpc/interceptor"
	"github.com/MishkaGql/template/internal/api/grpc/trip"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
)

func NewGRPC(
	service *tripapp.Service,
	cancelPending func(uuid.UUID),
	logger *slog.Logger,
	meter metric.Meter,
	tracer trace.Tracer,
) (*grpc.Server, *health.Server, error) {
	serverDuration := interceptor.NewServerMetrics(meter)
	validator, err := protovalidate.New()
	if err != nil {
		return nil, nil, fmt.Errorf("create proto validator: %w", err)
	}

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Tracing(tracer),
			interceptor.Observe(serverDuration, logger),
			interceptor.Recover(logger),
			interceptor.Validator(validator),
		),
	)

	tripv1.RegisterTripServiceServer(
		server,
		trip.NewHandler(service, cancelPending, logger),
	)

	healthServer := health.NewServer()
	healthServer.SetServingStatus(
		tripv1.TripService_ServiceDesc.ServiceName,
		grpcHealth.HealthCheckResponse_SERVING,
	)

	grpcHealth.RegisterHealthServer(server, healthServer)
	reflection.Register(server)

	return server, healthServer, nil
}
