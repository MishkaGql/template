package config

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

func setValidEnv(t *testing.T) {
	t.Helper()
	envs := map[string]string{
		"DATABASE_URL":                   "postgres://localhost/test",
		"DATABASE_MAX_CONNS":             "10",
		"DATABASE_MIN_CONNS":             "2",
		"DATABASE_MAX_CONN_LIFETIME":     "30m",
		"DATABASE_CONNECT_TIMEOUT":       "5s",
		"DATABASE_QUERY_TIMEOUT":         "10s",
		"DATABASE_TX_TIMEOUT":            "15s",
		"DATABASE_CONNECTIONS_JITTER":    "1s",
		"DATABASE_PING_TIMEOUT":          "3s",
		"HTTP_ADDR":                      ":8080",
		"HTTP_READ_HEADER_TIMEOUT":       "5s",
		"HTTP_READ_TIMEOUT":              "10s",
		"HTTP_WRITE_TIMEOUT":             "15s",
		"HTTP_IDLE_TIMEOUT":              "60s",
		"PUSH_GRPC_ADDR":                 "localhost:9090",
		"BROKER_BROKERS":                 "localhost:9092",
		"TRIP_EVENTS_TOPIC":              "events",
		"TRIP_COMMANDS_TOPIC":            "commands",
		"TRIP_COMMANDS_DLQ_TOPIC":        "dlq",
		"CONSUMER_GROUP":                 "test-group",
		"BROKER_RECORD_DELIVERY_TIMEOUT": "5s",
		"BROKER_PING_TIMEOUT":            "3s",
		"BROKER_REQUEST_TIMEOUT":         "2s",
		"TRIP_COMMAND_TIMEOUT":           "5s",
		"GRPC_ADDR":                      ":9090",
		"GRPC_MAX_CONNECTION_IDLE":       "30m",
		"GRPC_KEEPALIVE_TIME":            "5m",
		"GRPC_KEEPALIVE_TIMEOUT":         "20s",
		"GRPC_MIN_TIME":                  "5m",
		"LOG_LEVEL":                      "info",
		"SHUTDOWN_TIMEOUT":               "10s",
		"OTEL_SERVICE_NAME":              "test-service",
	}
	for k, v := range envs {
		t.Setenv(k, v)
	}
}

func TestGRPCServiceConfig_ValidJSON(t *testing.T) {
	var config map[string]any
	assert.NoError(t, json.Unmarshal(
		[]byte((&GRPCClientConfig{}).ServiceConfig()), &config,
	),
	)
}

func TestMustLoad_Success(t *testing.T) {
	setValidEnv(t)

	cfg := MustLoad(validator.New())

	assert.NotNil(t, cfg)
	assert.Equal(t, "test-service", cfg.ServiceName)

	assert.Equal(t, 10*time.Second, cfg.HTTP.ReadTimeout)
	assert.Equal(t, 15*time.Second, cfg.DB.TxTimeout)
}

func TestMustLoad_DefaultsApplied(t *testing.T) {
	setValidEnv(t)

	t.Setenv("POSITION_CHECK_INTERVAL", "")
	t.Setenv("POSITION_WORKERS", "")
	t.Setenv("POSITION_QUEUE_SIZE", "")

	cfg := MustLoad(validator.New())

	assert.Equal(t, 30*time.Second, cfg.Positions.CheckInterval)
	assert.Equal(t, 4, cfg.Positions.Workers)
	assert.Equal(t, 100, cfg.Positions.QueueSize)
}

func TestMustLoad_Panic(t *testing.T) {
	setValidEnv(t)

	t.Run("TxTimeoutGtQueryTimeout", func(t *testing.T) {
		t.Setenv("DATABASE_TX_TIMEOUT", "5s")

		assert.Panics(t, func() {
			MustLoad(validator.New())
		})
	})

	t.Run("ReadTimeoutGtReadHeaderTimeout", func(t *testing.T) {
		t.Setenv("HTTP_READ_TIMEOUT", "1s")

		assert.Panics(t, func() {
			MustLoad(validator.New())
		})
	})
}

func TestMustLoadMinCons(t *testing.T) {
	setValidEnv(t)

	t.Run("Success_ZeroMinConns", func(t *testing.T) {
		t.Setenv("DATABASE_MIN_CONNS", "0")

		cfg := MustLoad(validator.New())
		assert.Equal(t, int32(0), cfg.DB.MinConns)
	})

	t.Run("Panic_MinConnsEmpty", func(t *testing.T) {
		t.Setenv("DATABASE_MIN_CONNS", "")

		assert.Panics(t, func() {
			MustLoad(validator.New())
		})
	})
	t.Run("Panic_MinConnsGtMaxConns", func(t *testing.T) {
		t.Setenv("DATABASE_MIN_CONNS", "15")
		assert.Panics(t, func() {
			MustLoad(validator.New())
		})
	})
}

func TestMustLoadEnum(t *testing.T) {
	setValidEnv(t)

	t.Setenv("LOG_LEVEL", "trace")

	assert.Panics(t, func() {
		MustLoad(validator.New())
	})
}
