package trip

import (
	"slices"
	"strconv"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	application "github.com/MishkaGql/template/internal/core/application/trip"
)

func toInput(command createTripCommand) application.Input {
	return application.Input{
		UserID:   command.UserID,
		DriverID: command.DriverID,
		Price:    *command.Price,
		StartPoint: application.Coordinates{
			Latitude:  *command.StartPoint.Latitude,
			Longitude: *command.StartPoint.Longitude,
		},
		EndPoint: application.Coordinates{
			Latitude:  *command.EndPoint.Latitude,
			Longitude: *command.EndPoint.Longitude,
		},
	}
}

func toDLQRecord(record *kgo.Record, topic, reason string, cause error) *kgo.Record {
	return &kgo.Record{
		Topic: topic,
		Key:   record.Key,
		Value: record.Value,
		Headers: append(slices.Clone(record.Headers),
			stringHeader("dlq.reason", reason),
			stringHeader("dlq.error", cause.Error()),
			stringHeader("dlq.original_topic", record.Topic),
			stringHeader("dlq.original_partition", strconv.Itoa(int(record.Partition))),
			stringHeader("dlq.original_offset", strconv.Itoa(int(record.Offset))),
			stringHeader("dlq.occurred_at", time.Now().UTC().Format(time.RFC3339Nano)),
		),
	}
}

func stringHeader(key, value string) kgo.RecordHeader {
	return kgo.RecordHeader{
		Key:   key,
		Value: []byte(value),
	}
}
