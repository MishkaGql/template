package setup

import (
	"testing"
)

func TestNew_CodeInternalError_UnreachableCollector(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:59999")

	provider, err := NewObservability(t.Context())
	if err != nil {
		t.Fatalf("New не должен падать без коллектора: %v", err)
	}

	if err := provider.Shutdown(t.Context()); err != nil {
		t.Logf("shutdown вернул ошибку (допустимо): %v", err)
	}
}
