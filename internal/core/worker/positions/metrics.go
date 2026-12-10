package positions

import (
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

func resultLabel(result string) metric.MeasurementOption {
	return metric.WithAttributes(attribute.String("result", result))
}
