package orchestration

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestLocalDrainDisabled(t *testing.T) {
	ctx := context.Background()
	for _, d := range []LocalDrain{{}, NewLocalDrain(0), NewLocalDrain(-1)} {
		if _, ok := d.Reserve(ctx); ok {
			t.Fatal("disabled")
		}
	}
	if (LocalDrain{}).Drain(ctx) != ErrUnqualified {
		t.Fatal("uninitialized")
	}
	d := NewLocalDrain(1)
	if _, ok := d.Reserve(nil); ok {
		t.Fatal("missing context")
	}
	if d.Drain(nil) != ErrInvalid {
		t.Fatal("missing drain context")
	}
	if _, ok := d.Reserve(ctx); ok {
		t.Fatal("nil wait reopened admission")
	}
}

func TestLocalDrainOutstandingWork(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	d := NewLocalDrain(2)
	alias := d
	dead, stop := context.WithCancel(ctx)
	stop()
	if _, ok := d.Reserve(dead); ok {
		t.Fatal("canceled")
	}
	a, ok := d.Reserve(ctx)
	if !ok {
		t.Fatal("first")
	}
	b, ok := alias.Reserve(ctx)
	if !ok {
		t.Fatal("second")
	}
	if _, ok := d.Reserve(ctx); ok {
		t.Fatal("over capacity")
	}
	if alias.Drain(dead) != context.Canceled {
		t.Fatal("canceled drain")
	}
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func() { defer group.Done(); a() }()
	}
	group.Wait()
	if _, ok := d.Reserve(ctx); ok {
		t.Fatal("reopened")
	}
	select {
	case <-d.state.empty:
		t.Fatal("second still active")
	default:
	}
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { results <- d.Drain(ctx) }()
	}
	b()
	b()
	for i := 0; i < 2; i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := alias.Reserve(ctx); ok {
		t.Fatal("after drain")
	}
}

func TestLocalDrainReuseBeforeShutdown(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	d := NewLocalDrain(1)
	for i := 0; i < 3; i++ {
		release, ok := d.Reserve(ctx)
		if !ok {
			t.Fatal(i)
		}
		release()
	}
	if err := d.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if err := d.Drain(ctx); err != nil {
		t.Fatal(err)
	}
}
