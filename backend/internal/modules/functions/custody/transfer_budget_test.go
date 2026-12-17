package custody

import (
	"context"
	"testing"
)

func TestTransferBudgetIsExplicitBoundedAndReleaseOnce(t *testing.T) {
	for _, n := range []int{-1, 0, 5} {
		if _, e := NewTransferBudget(n); e == nil {
			t.Fatal("invalid transfer capacity")
		}
	}
	b, e := NewTransferBudget(1)
	if e != nil {
		t.Fatal(e)
	}
	r, e := b.Acquire(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = b.Acquire(context.Background()); e == nil {
		t.Fatal("overcommitted transfer memory")
	}
	r()
	r()
	r, e = b.Acquire(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	r()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = b.Acquire(ctx); e == nil {
		t.Fatal("canceled transfer accepted")
	}
	var missing *TransferBudget
	if _, e = missing.Acquire(context.Background()); e == nil {
		t.Fatal("missing transfer budget accepted")
	}
}
