package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type managementWorkerFunc func(context.Context) (bool, error)

func (f managementWorkerFunc) RunOnce(ctx context.Context) (bool, error) { return f(ctx) }

func TestManagementWorkerReportsFailureAndContinues(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var attempts atomic.Int32
	reported := make(chan struct{}, 1)
	recovered := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		runManagementWorkerLoop(ctx, managementWorkerFunc(func(context.Context) (bool, error) {
			if attempts.Add(1) == 1 {
				return false, errors.New("synthetic sensitive error must not reach logger")
			}
			select {
			case <-recovered:
			default:
				close(recovered)
			}
			return false, nil
		}), time.Millisecond, func() { reported <- struct{}{} })
	}()
	for _, ch := range []<-chan struct{}{reported, recovered} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal("worker did not report and recover")
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}

func TestManagementWorkerShutdownWaitsForInflightCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started, released, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		runManagementWorkerLoop(ctx, managementWorkerFunc(func(ctx context.Context) (bool, error) {
			close(started)
			<-ctx.Done()
			<-released // simulate database transaction rollback before returning.
			return false, ctx.Err()
		}), time.Millisecond, func() { t.Error("expected cancellation was logged as failure") })
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start")
	}
	cancel()
	select {
	case <-done:
		t.Fatal("worker returned before rollback completed")
	default:
	}
	close(released)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not join")
	}
}
