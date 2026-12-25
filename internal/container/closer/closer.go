package closer

import (
	"context"
	"log/slog"
	"slices"
	"sync"
)

type resource struct {
	name  string
	close func(context.Context) error
}

type Closer struct {
	resources []resource
	once      sync.Once
}

func New() *Closer {
	return &Closer{}
}

func (c *Closer) Add(name string, fn func(context.Context) error) {
	c.resources = append(c.resources, resource{
		name:  name,
		close: fn,
	})
}

func (c *Closer) CloseAll(ctx context.Context, log *slog.Logger) {
	c.once.Do(func() {
		for _, resource := range slices.Backward(c.resources) {
			if err := resource.close(ctx); err != nil {
				log.ErrorContext(ctx,
					"close resource failed",
					"error", err,
					"resource", resource.name,
				)
			}
		}
	})
}
