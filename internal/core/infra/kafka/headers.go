package kafka

import (
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"
)

type HeaderCarrier struct{ Record *kgo.Record }

func (c HeaderCarrier) Get(key string) string {
	for i := len(c.Record.Headers) - 1; i >= 0; i-- {
		if header := c.Record.Headers[i]; strings.EqualFold(header.Key, key) {
			return string(header.Value)
		}
	}
	return ""
}

func (c HeaderCarrier) Set(key, value string) {
	c.Record.Headers = append(c.Record.Headers, kgo.RecordHeader{Key: key, Value: []byte(value)})
}

func (c HeaderCarrier) Keys() []string {
	keys := make([]string, 0, len(c.Record.Headers))
	for _, header := range c.Record.Headers {
		keys = append(keys, header.Key)
	}
	return keys
}
