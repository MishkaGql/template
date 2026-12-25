package container

import (
	"context"
	"time"
)

func withPingFn(timeout time.Duration, ping func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		pingCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		return ping(pingCtx)
	}
}
