package metrics

import "go.opentelemetry.io/otel/metric"

type RPC struct {
	ServerDuration metric.Float64Histogram
	ClientDuration metric.Float64Histogram
}

func NewRPC(meter metric.Meter) (RPC, error) {
	server, err := meter.Float64Histogram("rpc.server.duration", metric.WithUnit("s"))
	if err != nil {
		return RPC{}, err
	}
	client, err := meter.Float64Histogram("rpc.client.duration", metric.WithUnit("s"))
	if err != nil {
		return RPC{}, err
	}
	return RPC{ServerDuration: server, ClientDuration: client}, nil
}
