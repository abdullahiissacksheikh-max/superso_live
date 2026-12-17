package service

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestExpiryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, done := make(chan struct{}, 1), make(chan struct{})
	var calls atomic.Int32
	go func() {
		defer close(done)
		runExpiry(ctx, time.Millisecond, func(c context.Context) {
			calls.Add(1)
			entered <- struct{}{}
			<-c.Done()
		})
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("no sweep")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker retained")
	}
	runExpiry(ctx, time.Nanosecond, func(context.Context) { t.Fatal("started after cancellation") })
	if calls.Load() != 1 {
		t.Fatal("unexpected additional sweep")
	}
}
