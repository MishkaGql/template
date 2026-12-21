package kafka_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/poll"
)

func (f *fixture) commandRecord(t *testing.T, name string) *kgo.Record {
	t.Helper()

	payload, err := fs.ReadFile(os.DirFS("testdata"), name+".json")
	assert.NilError(t, err)

	var command struct {
		DriverID string `json:"driver_id"`
	}
	assert.NilError(t, json.Unmarshal(payload, &command))

	return &kgo.Record{
		Topic:   f.cfg.TripCommandsTopic,
		Key:     []byte(command.DriverID),
		Value:   payload,
		Headers: []kgo.RecordHeader{{Key: "content-type", Value: []byte("application/json")}},
	}
}

func recordHeader(record *kgo.Record, key string) string {
	for i := len(record.Headers) - 1; i >= 0; i-- {
		if strings.EqualFold(record.Headers[i].Key, key) {
			return string(record.Headers[i].Value)
		}
	}
	return ""
}

func (f *fixture) waitForCommit(ctx context.Context, t *testing.T, last *kgo.Record) {
	t.Helper()

	waitCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	poll.WaitOn(t, func(poll.LogT) poll.Result {
		offsets, err := f.admin.FetchOffsetsForTopics(waitCtx, f.cfg.CommandsGroup, f.cfg.TripCommandsTopic)
		if err != nil {
			return poll.Continue("fetch offsets: %v", err)
		}
		offset, ok := offsets.Lookup(last.Topic, last.Partition)
		if ok && offset.At == last.Offset+1 {
			return poll.Success()
		}
		return poll.Continue("committed offset %d, want %d", offset.At, last.Offset+1)
	}, poll.WithTimeout(25*time.Second))
}

func (f *fixture) readResults(ctx context.Context, t *testing.T) map[string]*kgo.Record {
	t.Helper()

	polled := make(map[string]*kgo.Record)
	poll, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	for len(polled) < 2 {
		fetches := f.client.PollRecords(poll, 2)
		assert.NilError(t, fetches.Err())
		fetches.EachRecord(func(record *kgo.Record) { polled[record.Topic] = record })
	}

	return polled
}
