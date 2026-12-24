package container

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"google.golang.org/grpc"
	grpchealth "google.golang.org/grpc/health"

	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/container/closer"
	healthhttp "github.com/MishkaGql/template/internal/core/api/http/health"
	triphttp "github.com/MishkaGql/template/internal/core/api/http/trip"
	tripkafka "github.com/MishkaGql/template/internal/core/api/kafka/trip"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	gateway "github.com/MishkaGql/template/internal/core/infra/gateway/grpc/push"
	"github.com/MishkaGql/template/internal/core/infra/kafka/publisher"
	kafka "github.com/MishkaGql/template/internal/core/infra/kafka/trip"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
	repository "github.com/MishkaGql/template/internal/core/infra/repository/trip"
	"github.com/MishkaGql/template/internal/core/worker/positions"
)

const closeTimeout = 15 * time.Second

type Container struct {
	Closer       *closer.Closer
	HTTPServer   *http.Server
	GRPCServer   *grpc.Server
	Health       *grpchealth.Server
	TripConsumer *tripkafka.Consumer
	Positions    *positions.Pool
}

func New(
	ctx context.Context,
	cfg *config.Config,
	log *slog.Logger,
) (_ *Container, err error) {
	resources := closer.New()

	defer func() {
		if err != nil {
			rollbackCtx, cancel := context.WithTimeout(
				context.WithoutCancel(ctx),
				closeTimeout,
			)
			defer cancel()

			resources.CloseAll(rollbackCtx, log)
		}
	}()

	// Telemetry
	if _, err := NewTelemetry(ctx, resources); err != nil {
		return nil, err
	}

	// PostgreSQL
	pool, pingDB, err := NewPool(ctx, cfg.DB)
	if err != nil {
		return nil, err
	}

	resources.Add("db pool", func(_ context.Context) error {
		pool.Close()
		return nil
	})

	tx := db.NewTxManager(pool, cfg.DB.TxTimeout)

	// Kafka producer
	producerClient, pingKafka, err := NewKafkaProducer(ctx, cfg.Broker)
	if err != nil {
		return nil, err
	}

	resources.Add("kafka producer client", func(_ context.Context) error {
		producerClient.Close()
		return nil
	})

	basePublisher := publisher.NewPublisher(producerClient, cfg.Broker.RecordDeliveryTimeout)

	// Kafka consumer
	consumerClient, err := NewKafkaConsumer(ctx, cfg.Broker)
	if err != nil {
		return nil, err
	}

	resources.Add("kafka consumer client", func(_ context.Context) error {
		consumerClient.CloseAllowingRebalance()
		return nil
	})

	// gRPC client
	grpcClient, err := NewGRPCClient(cfg.GRPCClient.PushAddr, cfg.GRPCClient)
	if err != nil {
		return nil, err
	}

	resources.Add("grpc client", func(_ context.Context) error {
		return grpcClient.Close()
	})

	// Application
	pushClient := gateway.NewPushClient(cfg.Positions.RequestTimeout, grpcClient)

	tripPublisher := kafka.NewTripPublisher(
		basePublisher,
		cfg.Broker.TripEventsTopic,
		log,
	)

	tripRepo := repository.NewRepository(
		pool,
		cfg.DB.QueryTimeout,
	)

	tripService := tripapp.NewService(
		tripRepo,
		tx,
		log,
		tripPublisher,
	)

	tripConsumer := tripkafka.NewConsumer(
		consumerClient,
		tripService,
		basePublisher,
		cfg.Broker,
		log,
	)

	positionPool, err := positions.New(
		cfg.Positions,
		tripRepo,
		pushClient,
		log,
	)
	if err != nil {
		return nil, err
	}

	// gRPC server
	grpcServer, grpcHealth, err := NewGRPCServer(
		cfg.GRPCServer,
		tripService,
		positionPool.Cancel,
		log,
	)
	if err != nil {
		return nil, err
	}

	// HTTP server
	healthHandler := healthhttp.NewHandler(
		[]func(context.Context) error{
			pingDB,
			pingKafka,
		},
		grpcHealth,
	)

	tripHandler := triphttp.NewHandler(
		tripService,
		log,
		positionPool.Cancel,
	)

	router, err := NewRouter(tripHandler, healthHandler, log)
	if err != nil {
		return nil, err
	}

	httpServer := NewHTTPServer(cfg.HTTP, router, log)

	return &Container{
		Closer:       resources,
		HTTPServer:   httpServer,
		GRPCServer:   grpcServer,
		Health:       grpcHealth,
		TripConsumer: tripConsumer,
		Positions:    positionPool,
	}, nil
}
