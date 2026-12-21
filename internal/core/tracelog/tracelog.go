package tracelog

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/trace"
)

func WithTrace(ctx context.Context, log *slog.Logger) *slog.Logger {
	spanCtx := trace.SpanContextFromContext(ctx)
	if !spanCtx.IsValid() {
		return log.With("trace_id", "", "span_id", "")
	}

	return log.With(
		slog.String("trace_id", spanCtx.TraceID().String()),
		slog.String("span_id", spanCtx.SpanID().String()),
	)
}
