package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"google.golang.org/grpc"

	"github.com/MishkaGql/template/internal/config"
	"github.com/MishkaGql/template/internal/container"
)

func main() {
	validate := validator.New(validator.WithRequiredStructEnabled())
	cfg := config.MustLoad(validate)
	log := container.MustLogger(cfg.LogLevel, cfg.ServiceName)

	if err := run(cfg, log); err != nil {
		log.Error("application stopped with error", "error", err)
		os.Exit(1)
	}

	log.Info("application stopped")
}

func run(cfg *config.Config, log *slog.Logger) error {
	ctx := context.Background()

	signalCtx, stopSignals := signal.NotifyContext(
		ctx,
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stopSignals()

	c, err := container.New(signalCtx, cfg, log)
	if err != nil {
		return err
	}

	defer func() {
		closeCtx, cancel := context.WithTimeout(
			ctx,
			cfg.ShutdownTimeout-5*time.Second,
		)
		defer cancel()

		c.Closer.CloseAll(closeCtx, log)
	}()

	httpListener, err := net.Listen("tcp", cfg.HTTP.Addr)
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}
	defer func() { _ = httpListener.Close() }()

	grpcListener, err := net.Listen("tcp", cfg.GRPCServer.Addr)
	if err != nil {
		return fmt.Errorf("listen gRPC: %w", err)
	}
	defer func() { _ = grpcListener.Close() }()

	// Background workers
	workerCtx, stopWorkers := context.WithCancel(ctx)
	defer stopWorkers()

	serveErrors := make(chan error, 3)
	consumerDone := make(chan struct{})

	c.Positions.Start(workerCtx)

	go func() {
		defer close(consumerDone)

		if err := c.TripConsumer.Run(workerCtx); err != nil {
			if workerCtx.Err() != nil &&
				errors.Is(err, context.Canceled) {
				return
			}

			serveErrors <- fmt.Errorf("consume Kafka: %w", err)
		}
	}()

	// HTTP server
	go func() {
		log.Info("HTTP server started", "addr", httpListener.Addr().String())

		if err := c.HTTPServer.Serve(httpListener); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serveErrors <- fmt.Errorf("serve HTTP: %w", err)
		}
	}()

	// gRPC server
	go func() {
		log.Info("gRPC server started", "addr", grpcListener.Addr().String())

		if err := c.GRPCServer.Serve(grpcListener); err != nil &&
			!errors.Is(err, grpc.ErrServerStopped) {
			serveErrors <- fmt.Errorf("serve gRPC: %w", err)
		}
	}()

	// Wait for shutdown
	var serveErr error

	select {
	case <-signalCtx.Done():
		log.Info("shutdown signal received")

	case serveErr = <-serveErrors:
		log.Error("component failed", "error", serveErr)
	}

	stopSignals()
	stopWorkers()
	c.Health.Shutdown()

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(
		ctx,
		cfg.ShutdownTimeout-5*time.Second,
	)
	defer cancel()

	var (
		wg           sync.WaitGroup
		httpErr      error
		grpcErr      error
		consumerErr  error
		positionsErr error
	)

	wg.Go(func() {
		httpErr = shutdownHTTP(shutdownCtx, c.HTTPServer)
	})

	wg.Go(func() {
		grpcErr = shutdownGRPC(shutdownCtx, c.GRPCServer)
	})

	wg.Go(func() {
		select {
		case <-consumerDone:
		case <-shutdownCtx.Done():
			consumerErr = fmt.Errorf(
				"stop Kafka consumer: %w",
				shutdownCtx.Err(),
			)
		}
	})

	wg.Go(func() {
		if err := c.Positions.Stop(shutdownCtx); err != nil {
			positionsErr = fmt.Errorf("stop positions: %w", err)
		}
	})

	wg.Wait()

	return errors.Join(
		serveErr,
		httpErr,
		grpcErr,
		consumerErr,
		positionsErr,
	)
}

func shutdownHTTP(ctx context.Context, server *http.Server) error {
	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf(
			"shutdown HTTP: %w",
			errors.Join(err, server.Close()),
		)
	}

	return nil
}

func shutdownGRPC(ctx context.Context, server *grpc.Server) error {
	done := make(chan struct{})

	go func() {
		defer close(done)
		server.GracefulStop()
	}()

	select {
	case <-done:
		return nil

	case <-ctx.Done():
		server.Stop()
		return fmt.Errorf("shutdown gRPC: %w", ctx.Err())
	}
}
