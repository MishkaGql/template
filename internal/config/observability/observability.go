package observability

import (
	"context"
	"errors"

	"go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

const ServiceName = "trips-service"

type Provider struct {
	traces  *sdktrace.TracerProvider
	metrics *metric.MeterProvider
}

func NewProvider(traces *sdktrace.TracerProvider, metrics *metric.MeterProvider) *Provider {
	return &Provider{traces: traces, metrics: metrics}
}

func (p *Provider) TracerProvider() *sdktrace.TracerProvider {
	return p.traces
}

func (p *Provider) MeterProvider() *metric.MeterProvider {
	return p.metrics
}

func (p *Provider) Shutdown(ctx context.Context) error {
	return errors.Join(p.traces.Shutdown(ctx), p.metrics.Shutdown(ctx))
}
