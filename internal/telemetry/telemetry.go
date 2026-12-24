package telemetry

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

const scope = "tripgo"

func Meter() metric.Meter {
	return otel.Meter(scope)
}

func Tracer() trace.Tracer {
	return otel.Tracer(scope)
}
