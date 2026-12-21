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
	"github.com/MishkaGql/template/internal/config/setup"
	"github.com/MishkaGql/template/internal/container"
)

func main() {
	validate := validator.New(validator.WithRequiredStructEnabled())
	cfg := config.MustLoad(validate)

	if err := run(cfg); err != nil {
		slog.Error("server stopped with error", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped")
}

func run(cfg *config.Config) error {
	ctx := context.Background()
	c, err := container.New(ctx, cfg)
	if err != nil {
		return err
	}

	httpServer := setup.NewHTTPServer(cfg.HTTP, c.Router)

	var listen net.ListenConfig
	httpListener, err := listen.Listen(ctx, "tcp", cfg.HTTP.Addr)
	if err != nil {
		return errors.Join(fmt.Errorf("listen HTTP: %w", err), closeContainer(ctx, c, cfg.ShutdownCloseTimeout))
	}

	grpcListener, err := listen.Listen(ctx, "tcp", cfg.GRPCAddr)
	if err != nil {
		return errors.Join(fmt.Errorf("listen gRPC: %w", err), httpListener.Close(),
			closeContainer(ctx, c, cfg.ShutdownCloseTimeout))
	}

	notifyCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pollCtx, stopPolling := context.WithCancel(ctx)
	defer stopPolling()

	consumerDone := make(chan struct{})
	serveErrors := make(chan error, 3)

	go func() {
		defer close(consumerDone)
		if err := c.Consumer.Run(pollCtx); err != nil {
			serveErrors <- fmt.Errorf("consume Kafka: %w", err)
		}
	}()

	c.Positions.Start(ctx)

	go func() {
		slog.Info("HTTP server started", "addr", httpListener.Addr().String())
		if err := httpServer.Serve(httpListener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErrors <- fmt.Errorf("serve HTTP: %w", err)
		}
	}()

	go func() {
		slog.Info("gRPC server started", "addr", grpcListener.Addr().String())
		if err := c.GRPC.Serve(grpcListener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			serveErrors <- fmt.Errorf("serve gRPC: %w", err)
		}
	}()

	var serveErr error
	select {
	case <-notifyCtx.Done():
		slog.Info("server received shutdown signal")
	case serveErr = <-serveErrors:
	}
	stop()
	stopPolling()

	shutdownCtx, cancel := context.WithTimeout(ctx, cfg.ShutdownTimeout)
	defer cancel()
	deadline, _ := shutdownCtx.Deadline()
	forceShutdown := time.AfterFunc(time.Until(deadline), func() {
		slog.Error("shutdown deadline exceeded, forcing exit")
		os.Exit(1)
	})
	defer forceShutdown.Stop()

	var httpErr, grpcErr, consumerErr error
	var stopping sync.WaitGroup

	stopping.Go(func() {
		httpErr = shutdownHTTP(shutdownCtx, httpServer)
	})

	stopping.Go(func() {
		c.Health.Shutdown()
		grpcErr = shutdownGRPC(shutdownCtx, c.GRPC)
	})

	stopping.Go(func() {
		select {
		case <-consumerDone:
		case <-shutdownCtx.Done():
			consumerErr = fmt.Errorf("drain Kafka consumer: %w", shutdownCtx.Err())
		}
	})

	stopping.Wait()
	poolErr := c.Positions.Stop(shutdownCtx)
	if poolErr != nil {
		poolErr = fmt.Errorf("stop positions: %w", poolErr)
	}

	return errors.Join(serveErr, httpErr, grpcErr, consumerErr, poolErr,
		closeContainer(shutdownCtx, c, cfg.ShutdownCloseTimeout))
}

func closeContainer(ctx context.Context, c *container.Container, timeout time.Duration) error {
	closeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := c.Close(closeCtx); err != nil {
		return fmt.Errorf("close container: %w", err)
	}
	return nil
}

func shutdownHTTP(ctx context.Context, server *http.Server) error {
	if err := server.Shutdown(ctx); err != nil {
		slog.Warn("forcing HTTP shutdown", "error", err)
		return fmt.Errorf("shutdown HTTP: %w", errors.Join(err, server.Close()))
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
		slog.Warn("forcing gRPC shutdown", "error", ctx.Err())
		server.Stop()
		return fmt.Errorf("shutdown gRPC: %w", ctx.Err())
	}
}
