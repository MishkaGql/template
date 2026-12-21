package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
)

type DBConfig struct {
	URL               string        `env:"DATABASE_URL" validate:"required"`
	MaxConns          int32         `env:"DATABASE_MAX_CONNS" validate:"required,gt=1"`
	MinConns          int32         `env:"DATABASE_MIN_CONNS" validate:"required,gt=0"`
	MaxConnLifetime   time.Duration `env:"DATABASE_MAX_CONN_LIFETIME" validate:"required,gt=0"`
	ConnectTimeout    time.Duration `env:"DATABASE_CONNECT_TIMEOUT" validate:"required,gt=0"`
	QueryTimeout      time.Duration `env:"DATABASE_QUERY_TIMEOUT" validate:"required,gt=0"`
	TxTimeout         time.Duration `env:"DATABASE_TX_TIMEOUT" envDefault:"10s" validate:"gt=0"`
	Jitter            time.Duration `env:"DATABASE_CONNECTIONS_JITTER" validate:"required,gte=0"`
	PingTimeout       time.Duration `env:"DATABASE_PING_TIMEOUT" validate:"required,gte=0"`
	HealthCheckPeriod time.Duration `env:"DATABASE_HEALTHCHECK_PERIOD" validate:"required,gt=0"`
}

type HTTPConfig struct {
	Addr              string        `env:"HTTP_ADDR" validate:"required"`
	ReadHeaderTimeout time.Duration `env:"HTTP_READ_HEADER_TIMEOUT" validate:"required,gt=0"`
	ReadTimeout       time.Duration `env:"HTTP_READ_TIMEOUT" validate:"required,gt=0"`
	WriteTimeout      time.Duration `env:"HTTP_WRITE_TIMEOUT" validate:"required,gt=0"`
	IdleTimeout       time.Duration `env:"HTTP_IDLE_TIMEOUT" validate:"required,gt=0"`
}

type PositionConfig struct {
	CheckInterval  time.Duration `env:"POSITION_CHECK_INTERVAL" envDefault:"30s" validate:"gt=0"`
	StaleAfter     time.Duration `env:"POSITION_STALE_AFTER" envDefault:"60s" validate:"gt=0"`
	Workers        int           `env:"POSITION_WORKERS" envDefault:"4" validate:"gt=0"`
	QueueSize      int           `env:"POSITION_QUEUE_SIZE" envDefault:"100" validate:"gt=0"`
	PushAddr       string        `env:"PUSH_GRPC_ADDR" validate:"required"`
	RequestTimeout time.Duration `env:"PUSH_REQUEST_TIMEOUT" envDefault:"1s" validate:"gt=0"`
}

type BrokerConfig struct {
	Brokers               []string      `env:"BROKER_BROKERS" validate:"required,min=1,dive,required"`
	TripEventsTopic       string        `env:"TRIP_EVENTS_TOPIC" validate:"required"`
	TripCommandsTopic     string        `env:"TRIP_COMMANDS_TOPIC" validate:"required"`
	TripDLQTopic          string        `env:"TRIP_COMMANDS_DLQ_TOPIC" validate:"required"`
	CommandsGroup         string        `env:"CONSUMER_GROUP" validate:"required"`
	RecordDeliveryTimeout time.Duration `env:"BROKER_REQUEST_TIMEOUT" envDefault:"2s" validate:"gt=0"`
	CommandTimeout        time.Duration `env:"TRIP_COMMAND_TIMEOUT" envDefault:"5s" validate:"gt=0"`
}

type Config struct {
	Positions            PositionConfig `validate:"required"`
	Broker               BrokerConfig   `validate:"required"`
	DB                   DBConfig       `validate:"required"`
	HTTP                 HTTPConfig     `validate:"required"`
	GRPCAddr             string         `env:"GRPC_ADDR" envDefault:":9091" validate:"required"`
	LogLevel             string         `env:"LOG_LEVEL" validate:"required,oneof=debug warn info error"`
	ShutdownTimeout      time.Duration  `env:"SHUTDOWN_TIMEOUT" validate:"required,gt=0"`
	ShutdownCloseTimeout time.Duration  `env:"SHUTDOWN_CLOSE_TIMEOUT" envDefault:"3s" validate:"gt=0"`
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
