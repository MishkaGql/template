package container

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"

	presentationTrip "github.com/MishkaGql/template/internal/api/http/trip"
	"github.com/MishkaGql/template/internal/api/kafka/consumer/tripcommands"
	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/config/metrics"
	"github.com/MishkaGql/template/internal/config/observability"
	"github.com/MishkaGql/template/internal/config/observability/rpctracing"
	"github.com/MishkaGql/template/internal/config/setup"
	applicationTrip "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/infra/gateway/push"
	"github.com/MishkaGql/template/internal/core/infra/kafka"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
	infrastructureTrip "github.com/MishkaGql/template/internal/core/infra/repository/trip"
	"github.com/MishkaGql/template/internal/core/worker/positions"
)

type Container struct {
	Pool      *pgxpool.Pool
	Positions *positions.Pool
	Router    http.Handler
	GRPC      *grpc.Server
	Health    *health.Server
	Consumer  *kafka.Consumer

	otelProvider *observability.Provider
	push         *push.Client
	producer     *kgo.Client
}

func New(ctx context.Context, cfg *config.Config) (_ *Container, err error) {
	// ИНФРАСТРУКТУРНЫЕ ЗАВИСИМОСТИ

	otelProvider, err := setup.NewObservability(ctx)
	if err != nil {
		return nil, err
	}

	c := &Container{otelProvider: otelProvider}
	defer func() {
		if err != nil {
			closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.ShutdownCloseTimeout)
			defer cancel()
			if closeErr := c.Close(closeCtx); closeErr != nil {
				err = errors.Join(err, fmt.Errorf("close container: %w", closeErr))
			}
		}
	}()

	meterProvider := otelProvider.MeterProvider()
	serviceMetrics, err := metrics.NewService(meterProvider)
	if err != nil {
		return nil, err
	}

	var pingDB func(context.Context) error
	c.Pool, pingDB, err = setup.OpenDB(ctx, cfg.DB, meterProvider)
	if err != nil {
		return nil, err
	}

	// АРХИТЕКТУРНЫЕ ЗАВИСИМОСТИ
	baseLogger := setup.NewLogger(cfg.LogLevel)
	logger := baseLogger.With("service", observability.ServiceName)
	slog.SetDefault(logger)

	rpc, err := rpctracing.New(meterProvider.Meter("grpc"), logger)
	if err != nil {
		return nil, err
	}
	c.push, err = push.New(cfg.Positions.PushAddr, cfg.Positions.RequestTimeout, rpc.ClientInterceptor)
	if err != nil {
		return nil, err
	}
	c.producer, err = setup.NewKafkaProducer(cfg.Broker)
	if err != nil {
		return nil, err
	}
	meter := meterProvider.Meter("kafka")
	publisher, err := kafka.NewPublisher(c.producer, cfg.Broker.Timeout, cfg.Broker.EventsTopic, logger, meter)
	if err != nil {
		return nil, err
	}

	repo := infrastructureTrip.NewRepository(c.Pool, cfg.DB.QueryTimeout)
	tx := db.NewPgxTxManager(c.Pool)
	service := applicationTrip.NewService(repo, tx, logger, serviceMetrics).WithCompletionPublisher(publisher)

	commands := applicationTrip.NewCommands(service, repo)
	commandHandler, err := tripcommands.New(commands, publisher, cfg.Broker.DLQTopic, cfg.Broker.CommandTimeout, logger, meter)
	if err != nil {
		return nil, err
	}
	c.Consumer, err = kafka.NewConsumer(cfg.Broker, commandHandler, logger, meter)
	if err != nil {
		return nil, fmt.Errorf("create Kafka consumer: %w", err)
	}

	c.Positions, err = positions.New(
		cfg.Positions,
		repo,
		c.push,
		logger,
		meterProvider.Meter("positions"),
	)
	if err != nil {
		return nil, err
	}

	handler := presentationTrip.NewHandler(service, pingDB, logger, c.Positions.Cancel)

	c.Router, err = setup.NewRouter(handler, baseLogger, serviceMetrics)
	if err != nil {
		return nil, err
	}

	c.GRPC, c.Health = setup.NewGRPC(service, c.Positions.Cancel, logger, rpc)
	return c, nil
}

func (c *Container) Close(ctx context.Context) (err error) {
	telemetryDone := make(chan error, 1)
	go func() { telemetryDone <- c.otelProvider.Shutdown(ctx) }()

	if c.Consumer != nil {
		if consumerErr := c.Consumer.Close(ctx); consumerErr != nil {
			err = fmt.Errorf("close Kafka consumer: %w", consumerErr)
		}
	}
	if c.producer != nil {
		c.producer.Close()
	}
	if c.push != nil {
		if pushErr := c.push.Close(); pushErr != nil {
			err = errors.Join(err, fmt.Errorf("close Push Service connection: %w", pushErr))
		}
	}

	if c.Pool != nil {
		c.Pool.Close()
	}

	if telemetryErr := <-telemetryDone; telemetryErr != nil {
		err = errors.Join(err, fmt.Errorf("flush and close telemetry: %w", telemetryErr))
	}
	return err
}
