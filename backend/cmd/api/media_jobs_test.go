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

func TestMediaMaintenancePolicy(t *testing.T) {
	for _, tc := range []struct {
		selection string
		count     int
		fail      bool
	}{{"management", 0, false}, {"management,infrastructure", 0, false}, {"media_sweeper", 5, false}, {"media_sweeper", 0, true}} {
		policy, err := workerPolicy("staging", tc.selection)
		if err != nil {
			t.Fatal(err)
		}
		var calls atomic.Int32
		run := func(context.Context) { calls.Add(1) }
		recovered := false
		jobs, err := startMediaMaintenance(context.Background(), policy, func(context.Context) error {
			recovered = true
			if tc.fail {
				return context.Canceled
			}
			return nil
		}, run, run, run, run, run)
		if recovered != (tc.selection == "media_sweeper") || (err != nil) != tc.fail || len(jobs) != tc.count {
			t.Fatal("incorrect worker admission", tc.selection)
		}
		timeout, cancel := context.WithTimeout(context.Background(), time.Second)
		err = waitMediaJobs(timeout, jobs)
		cancel()
		if err != nil || int(calls.Load()) != tc.count {
			t.Fatal("worker lifecycle", tc.selection)
		}
	}
}
