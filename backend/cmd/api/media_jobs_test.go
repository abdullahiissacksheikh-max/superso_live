package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestMediaDrain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	release := make(chan struct{})
	var ended atomic.Int32
	run := func(c context.Context) { <-c.Done(); <-release; ended.Add(1) }
	jobs := startMediaJobs(ctx, run, run)
	cancel()
	if waitMediaJobs(ctx, jobs) != context.Canceled {
		t.Fatal("cancelled wait failed")
	}
	close(release)
	bound, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if waitMediaJobs(bound, jobs) != nil || ended.Load() != 2 {
		t.Fatal("workers did not drain")
	}
	if waitMediaJobs(bound, nil) != nil {
		t.Fatal("disabled jobs blocked")
	}
}
