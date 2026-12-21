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

	httptrip "github.com/MishkaGql/template/internal/api/http/trip"
	kafkatrip "github.com/MishkaGql/template/internal/api/kafka/trip"
	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/config/setup"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/infra/gateway"
	"github.com/MishkaGql/template/internal/core/infra/kafka"
	"github.com/MishkaGql/template/internal/core/infra/kafka/publisher"
	"github.com/MishkaGql/template/internal/core/infra/repository"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
	"github.com/MishkaGql/template/internal/core/worker/positions"
)

type Container struct {
	Pool      *pgxpool.Pool
	Positions *positions.Pool
	Router    http.Handler
	GRPC      *grpc.Server
	Health    *health.Server
	Consumer  *kafkatrip.Consumer

	otelProvider *setup.Telemetry
	push         *gateway.PushClient
	producer     *kgo.Client
}

func New(ctx context.Context, cfg *config.Config) (_ *Container, err error) {
	// ИНФРАСТРУКТУРНЫЕ ЗАВИСИМОСТИ

	otelProvider, err := setup.NewTelemetry(ctx)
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

	meter, tracer := otelProvider.Meter, otelProvider.Tracer
	var pingDB func(context.Context) error
	c.Pool, pingDB, err = setup.NewPool(ctx, cfg.DB, meter, tracer)
	if err != nil {
		return nil, err
	}

	// АРХИТЕКТУРНЫЕ ЗАВИСИМОСТИ
	baseLogger, err := setup.NewLogger(cfg.LogLevel)
	if err != nil {
		return nil, err
	}
	logger := baseLogger.With("service", otelProvider.ServiceName)
	slog.SetDefault(logger.With("trace_id", "", "span_id", ""))

	c.push, err = gateway.NewPushClient(
		cfg.Positions.PushAddr,
		cfg.Positions.RequestTimeout,
		meter,
		tracer,
	)
	if err != nil {
		return nil, err
	}
	c.producer, err = setup.NewKafkaProducer(cfg.Broker)
	if err != nil {
		return nil, err
	}

	recordPublisher := publisher.NewPublisher(c.producer, cfg.Broker.RecordDeliveryTimeout, meter, tracer)
	tripPublisher := kafka.NewTripPublisher(recordPublisher, cfg.Broker.TripEventsTopic, logger, meter)

	repo := repository.NewRepository(c.Pool, cfg.DB.QueryTimeout)
	tx := db.NewTxManager(c.Pool, cfg.DB.TxTimeout)
	service := tripapp.NewService(repo, tx, logger, meter, tripPublisher)

	consumerClient, err := setup.NewKafkaConsumer(cfg.Broker)
	if err != nil {
		return nil, err
	}
	c.Consumer = kafkatrip.NewConsumer(
		consumerClient,
		service,
		recordPublisher.Publish,
		cfg.Broker,
		logger,
		meter,
		tracer,
	)

	c.Positions, err = positions.New(
		cfg.Positions,
		repo,
		c.push,
		logger,
		meter,
		tracer,
	)
	if err != nil {
		return nil, err
	}

	handler := httptrip.NewHandler(service, pingDB, logger, c.Positions.Cancel)

	c.Router, err = setup.NewRouter(handler, logger, meter, tracer)
	if err != nil {
		return nil, err
	}

	c.GRPC, c.Health, err = setup.NewGRPC(service, c.Positions.Cancel, logger, meter, tracer)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Container) Close(ctx context.Context) (err error) {
	if telemetryErr := c.otelProvider.Shutdown(ctx); telemetryErr != nil {
		err = fmt.Errorf("flush and close telemetry: %w", telemetryErr)
	}

	if c.Consumer != nil {
		if consumerErr := c.Consumer.Close(ctx); consumerErr != nil {
			err = errors.Join(err, fmt.Errorf("close Kafka consumer: %w", consumerErr))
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

	return err
}
