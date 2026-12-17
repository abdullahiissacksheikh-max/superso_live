package workerpool

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/orchestration"
)

type recorder struct {
	calls int
	fail  bool
}

func (s *recorder) Stop(ctx context.Context, b guestbridge.Binding) error {
	s.calls++
	if _, ok := ctx.Deadline(); !ok || ctx.Err() != nil || s.fail {
		return errors.New("stop failed")
	}
	return nil
}
func fakeHost(s guestbridge.Stopper) Transfer {
	return NewTransfer(guestbridge.Host{Binding: guestbridge.Binding{JobID: uuid.New(), LeaseID: uuid.New()}, Stopper: s})
}
func TestEmptyAndDenied(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	pool := orchestration.NewLocalDrain(1)
	calls := 0
	poll := func(context.Context) (ClaimResult, error) {
		calls++
		if _, ok := pool.Reserve(ctx); ok {
			t.Fatal("claim before reservation")
		}
		return ClaimResult{Empty: true}, nil
	}
	for i := 0; i < 2; i++ {
		if raw, err := RunOne(ctx, pool, poll); err != nil || raw != nil {
			t.Fatal("empty")
		}
	}
	if err := pool.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := RunOne(ctx, pool, poll); err != ErrNoSlot || calls != 2 {
		t.Fatal("claimed after drain")
	}
}
func TestStopOnCanceledTransfer(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool := orchestration.NewLocalDrain(1)
	s := new(recorder)
	// No guard: the actual host must still stop, without guest or network I/O.
	raw, err := RunOne(ctx, pool, func(context.Context) (ClaimResult, error) {
		cancel()
		return ClaimResult{Host: fakeHost(s)}, nil
	})
	if err != guestbridge.ErrUnavailable || raw != nil || s.calls != 1 {
		t.Fatal("cleanup")
	}
	wait, done := context.WithTimeout(context.Background(), time.Second)
	defer done()
	if err := pool.Drain(wait); err != nil {
		t.Fatal(err)
	}
}
func TestUnknownRetainsSlot(t *testing.T) {
	for _, name := range []string{"lost", "zero", "bad-empty", "conflict", "failed-stop", "typed-nil", "missing-binding", "late-error"} {
		t.Run(name, func(t *testing.T) {
			pool := orchestration.NewLocalDrain(1)
			ctx := context.Background()
			s := new(recorder)
			want := 0
			raw, err := RunOne(ctx, pool, func(context.Context) (ClaimResult, error) {
				switch name {
				case "lost":
					return ClaimResult{}, context.DeadlineExceeded
				case "zero":
					return ClaimResult{}, nil
				case "bad-empty":
					return ClaimResult{Empty: true, Assignment: guestbridge.SignedAssignment{KeyID: "unexpected"}}, nil
				case "conflict":
					want = 1
					return ClaimResult{Empty: true, Host: fakeHost(s)}, nil
				case "failed-stop":
					s.fail = true
					want = 1
					return ClaimResult{Host: fakeHost(s)}, nil
				case "typed-nil":
					return ClaimResult{Host: fakeHost((*recorder)(nil))}, nil
				case "missing-binding":
					return ClaimResult{Host: NewTransfer(guestbridge.Host{Stopper: s})}, nil
				default:
					want = 1
					return ClaimResult{Host: fakeHost(s)}, context.Canceled
				}
			})
			if raw != nil || err != ErrUncertain || s.calls != want {
				t.Fatal("uncertain transfer")
			}
			if _, ok := pool.Reserve(ctx); ok {
				t.Fatal("slot returned")
			}
		})
	}
}

func TestCopiedClaimConsumedOnce(t *testing.T) {
	for _, parallel := range []bool{false, true} {
		pool := orchestration.NewLocalDrain(2)
		s := new(recorder)
		delivery := ClaimResult{Host: fakeHost(s)}
		run := func(result ClaimResult) error {
			_, err := RunOne(context.Background(), pool, func(context.Context) (ClaimResult, error) { return result, nil })
			return err
		}
		replies := make(chan error, 2)
		if parallel {
			for i := 0; i < 2; i++ {
				go func() { replies <- run(delivery) }()
			}
		} else {
			replies <- run(delivery)
			replies <- run(delivery)
		}
		a, b := <-replies, <-replies
		if s.calls != 1 || !((a == ErrUncertain && b == guestbridge.ErrUnavailable) || (b == ErrUncertain && a == guestbridge.ErrUnavailable)) {
			t.Fatal("transfer replay")
		}
		if _, ok := pool.Reserve(context.Background()); !ok {
			t.Fatal("confirmed teardown leaked")
		}
		if _, ok := pool.Reserve(context.Background()); ok {
			t.Fatal("duplicate released")
		}
	}
}
