package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
)

type DBConfig struct {
	URL             string        `env:"DATABASE_URL" validate:"required"`
	MaxConns        int32         `env:"DATABASE_MAX_CONNS,notEmpty" validate:"gte=1,gtefield=MinConns"`
	MinConns        int32         `env:"DATABASE_MIN_CONNS,notEmpty" validate:"gte=0"`
	MaxConnLifetime time.Duration `env:"DATABASE_MAX_CONN_LIFETIME" validate:"required,gt=0"`
	ConnectTimeout  time.Duration `env:"DATABASE_CONNECT_TIMEOUT" validate:"required,gt=0"`
	QueryTimeout    time.Duration `env:"DATABASE_QUERY_TIMEOUT" validate:"required,gt=0"`
	TxTimeout       time.Duration `env:"DATABASE_TX_TIMEOUT" validate:"required,gtfield=QueryTimeout"`
	Jitter          time.Duration `env:"DATABASE_CONNECTIONS_JITTER,notEmpty" validate:"gte=0"`
	PingTimeout     time.Duration `env:"DATABASE_PING_TIMEOUT" validate:"required,gt=0"`
}

type HTTPConfig struct {
	Addr              string        `env:"HTTP_ADDR" validate:"required"`
	ReadHeaderTimeout time.Duration `env:"HTTP_READ_HEADER_TIMEOUT" validate:"required,gt=0"`
	ReadTimeout       time.Duration `env:"HTTP_READ_TIMEOUT" validate:"required,gtefield=ReadHeaderTimeout"`
	WriteTimeout      time.Duration `env:"HTTP_WRITE_TIMEOUT" validate:"required,gt=0"`
	IdleTimeout       time.Duration `env:"HTTP_IDLE_TIMEOUT" validate:"required,gt=0"`
}

type PositionConfig struct {
	CheckInterval  time.Duration `env:"POSITION_CHECK_INTERVAL" envDefault:"30s" validate:"gt=0"`
	StaleAfter     time.Duration `env:"POSITION_STALE_AFTER" envDefault:"60s" validate:"gt=0"`
	Workers        int           `env:"POSITION_WORKERS" envDefault:"4" validate:"gt=0"`
	QueueSize      int           `env:"POSITION_QUEUE_SIZE" envDefault:"100" validate:"gt=0"`
	RequestTimeout time.Duration `env:"PUSH_REQUEST_TIMEOUT" envDefault:"1s" validate:"gt=0"`
}

type BrokerConfig struct {
	Brokers               []string      `env:"BROKER_BROKERS" validate:"required,min=1,dive,required"`
	TripEventsTopic       string        `env:"TRIP_EVENTS_TOPIC" validate:"required"`
	TripCommandsTopic     string        `env:"TRIP_COMMANDS_TOPIC" validate:"required"`
	TripDLQTopic          string        `env:"TRIP_COMMANDS_DLQ_TOPIC" validate:"required"`
	ConsumerGroup         string        `env:"CONSUMER_GROUP" validate:"required"`
	RecordDeliveryTimeout time.Duration `env:"BROKER_RECORD_DELIVERY_TIMEOUT,notEmpty" validate:"gt=0"`
	PingTimeout           time.Duration `env:"BROKER_PING_TIMEOUT,notEmpty" validate:"gt=0"`
	RequestTimeout        time.Duration `env:"BROKER_REQUEST_TIMEOUT" envDefault:"2s" validate:"required,gt=0"`
	CommandTimeout        time.Duration `env:"TRIP_COMMAND_TIMEOUT" envDefault:"5s" validate:"required,gt=0"`
}

type GRPCServerConfig struct {
	Addr              string        `env:"GRPC_ADDR" validate:"required"`
	MaxConnectionIdle time.Duration `env:"GRPC_MAX_CONNECTION_IDLE" validate:"required,gt=0"`
	Time              time.Duration `env:"GRPC_KEEPALIVE_TIME" validate:"required,gt=0"`
	Timeout           time.Duration `env:"GRPC_KEEPALIVE_TIMEOUT" validate:"required,gt=0"`
	MinTime           time.Duration `env:"GRPC_MIN_TIME" validate:"required,gt=0"`
}

type GRPCClientConfig struct {
	PushAddr string `env:"PUSH_GRPC_ADDR" validate:"required"`
}

func (g *GRPCClientConfig) ServiceConfig() string {
	return `{
		"loadBalancingPolicy": "round_robin",
		"healthCheckConfig": {
			"serviceName": ""
		}
	}`
}

type Config struct {
	Positions       PositionConfig   `validate:"required"`
	Broker          BrokerConfig     `validate:"required"`
	DB              DBConfig         `validate:"required"`
	HTTP            HTTPConfig       `validate:"required"`
	GRPCServer      GRPCServerConfig `validate:"required"`
	GRPCClient      GRPCClientConfig `validate:"required"`
	LogLevel        string           `env:"LOG_LEVEL" validate:"required,oneof=debug warn info error"`
	ShutdownTimeout time.Duration    `env:"SHUTDOWN_TIMEOUT" validate:"required,gt=0"`
	ServiceName     string           `env:"OTEL_SERVICE_NAME" validate:"required"`
}

func MustLoad(validate *validator.Validate) *Config {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		panic(fmt.Sprintf("parse config failed: %v ", err))
	}

	if err := validate.Struct(&cfg); err != nil {
		panic(fmt.Sprintf("validate config failed: %v", err))
	}

	return &cfg
}
