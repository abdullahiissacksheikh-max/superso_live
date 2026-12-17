package service

import (
	"context"
	"time"
)

func runExpiry(ctx context.Context, interval time.Duration, sweep func(context.Context)) {
	timer := time.NewTicker(interval)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if ctx.Err() != nil {
				return
			}
			sweep(ctx)
		}
	}
}
