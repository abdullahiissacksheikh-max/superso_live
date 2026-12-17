package workerpool

// AUTHORED NOT RUN. Claims/transport/results below are trusted synthetic memory
// callbacks. No guest, adapter, VM, provider, DB, daemon or settlement executes.
import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/orchestration"
)

func loopFixtureOptions() LoopOptions {
	return LoopOptions{Workers: 2, PollInterval: 10 * time.Millisecond, AttemptTimeout: time.Second, ShutdownTimeout: 50 * time.Millisecond, MaxResultBytes: 1024,
		Claim:   func(context.Context) (ClaimResult, error) { return ClaimResult{Empty: true}, nil },
		Handoff: func(context.Context, guestbridge.SignedAssignment, json.RawMessage) error { return nil }}
}
func waitLoopSignal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("synthetic callback did not signal")
	}
}
func receiveLoop(t *testing.T, ch <-chan error) error {
	t.Helper()
	select {
	case err := <-ch:
		return err
	case <-time.After(time.Second):
		t.Fatal("loop did not return within fixture bound")
		return nil
	}
}

// A synthetic transport seam still reserves/releases the actual local pool.
// It is never passed by the exported RunLoop, which always uses real RunOne.
func syntheticLoopOne(raw json.RawMessage) oneAttempt {
	return func(ctx context.Context, pool orchestration.LocalDrain, claim Claim) (json.RawMessage, error) {
		release, ok := pool.Reserve(ctx)
		if !ok {
			return nil, ErrNoSlot
		}
		result, err := claim(ctx)
		if err != nil {
			return nil, err
		} // uncertainty keeps its slot
		release()
		if result.Empty {
			return nil, nil
		}
		return raw, nil
	}
}

func TestWorkerPoolLoopRejectsInvalidOptionsBeforeClaim(t *testing.T) {
	for _, kind := range []string{"workers-zero", "workers-large", "poll", "attempt", "shutdown", "result-limit", "nil-claim", "nil-handoff", "nil-context"} {
		t.Run(kind, func(t *testing.T) {
			o := loopFixtureOptions()
			var calls atomic.Int32
			o.Claim = func(context.Context) (ClaimResult, error) { calls.Add(1); return ClaimResult{Empty: true}, nil }
			ctx := context.Background()
			switch kind {
			case "workers-zero":
				o.Workers = 0
			case "workers-large":
				o.Workers = 65
			case "poll":
				o.PollInterval = 0
			case "attempt":
				o.AttemptTimeout = 0
			case "shutdown":
				o.ShutdownTimeout = 0
			case "result-limit":
				o.MaxResultBytes = 0
			case "nil-claim":
				o.Claim = nil
			case "nil-handoff":
				o.Handoff = nil
			case "nil-context":
				ctx = nil
			}
			if err := RunLoop(ctx, orchestration.NewLocalDrain(2), o); !errors.Is(err, ErrLoopOptions) || calls.Load() != 0 {
				t.Fatal(err, calls.Load())
			}
		})
	}
}
func TestWorkerPoolLoopEmptyPollGracefulStopClosesAdmission(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool := orchestration.NewLocalDrain(1)
	o := loopFixtureOptions()
	o.Workers = 1
	called := make(chan struct{}, 1)
	o.Claim = func(context.Context) (ClaimResult, error) {
		select {
		case called <- struct{}{}:
		default:
		}
		return ClaimResult{Empty: true}, nil
	}
	done := make(chan error, 1)
	go func() { done <- RunLoop(ctx, pool, o) }()
	waitLoopSignal(t, called)
	cancel()
	if err := receiveLoop(t, done); err != nil {
		t.Fatal(err)
	}
	if _, ok := pool.Reserve(context.Background()); ok {
		t.Fatal("shutdown reopened admission")
	}
}
func TestWorkerPoolLoopFixedConcurrencyAndAdmittedGrace(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool := orchestration.NewLocalDrain(2)
	o := loopFixtureOptions()
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	defer close(release)
	var active, maximum atomic.Int32
	var prematurelyCanceled atomic.Bool
	o.Claim = func(call context.Context) (ClaimResult, error) {
		n := active.Add(1)
		defer active.Add(-1)
		for old := maximum.Load(); n > old; old = maximum.Load() {
			if maximum.CompareAndSwap(old, n) {
				break
			}
		}
		entered <- struct{}{}
		select {
		case <-release:
		case <-call.Done():
			prematurelyCanceled.Store(true)
		}
		return ClaimResult{Empty: true}, nil
	}
	done := make(chan error, 1)
	go func() { done <- RunLoop(ctx, pool, o) }()
	waitLoopSignal(t, entered)
	waitLoopSignal(t, entered)
	cancel()
	// Parent cancellation alone does not cancel already admitted callbacks.
	select {
	case err := <-done:
		t.Fatal("returned before admitted work", err)
	case <-time.After(5 * time.Millisecond):
	}
	release <- struct{}{}
	release <- struct{}{}
	if err := receiveLoop(t, done); err != nil || maximum.Load() != 2 || prematurelyCanceled.Load() {
		t.Fatal(err, maximum.Load(), prematurelyCanceled.Load())
	}
}
func TestWorkerPoolLoopRealUncertainClaimRetainsPoolAndNeverRetries(t *testing.T) {
	o := loopFixtureOptions()
	o.Workers = 1
	o.ShutdownTimeout = 10 * time.Millisecond
	var calls atomic.Int32
	o.Claim = func(context.Context) (ClaimResult, error) {
		calls.Add(1)
		return ClaimResult{}, errors.New("simulated lost claim")
	}
	pool := orchestration.NewLocalDrain(1)
	err := RunLoop(context.Background(), pool, o)
	if !errors.Is(err, ErrUncertain) || calls.Load() != 1 {
		t.Fatal(err, calls.Load())
	}
	if _, ok := pool.Reserve(context.Background()); ok {
		t.Fatal("uncertain slot reused")
	}
}
func TestWorkerPoolLoopHandoffUsesMatchingOwnedAssignmentAndResult(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	o := loopFixtureOptions()
	o.Workers = 1
	payload := []byte("assignment")
	signature := []byte{1}
	raw := json.RawMessage(`{"actual":false}`)
	o.Claim = func(context.Context) (ClaimResult, error) {
		return ClaimResult{Assignment: guestbridge.SignedAssignment{KeyID: "synthetic", Payload: payload, Signature: signature}}, nil
	}
	var calls int
	o.Handoff = func(call context.Context, a guestbridge.SignedAssignment, got json.RawMessage) error {
		calls++
		if _, ok := call.Deadline(); !ok {
			t.Error("handoff missing deadline")
		}
		if a.KeyID != "synthetic" || string(a.Payload) != "assignment" || len(a.Signature) != 1 || string(got) != string(raw) {
			t.Error("handoff identity mismatch")
		}
		a.Payload[0] = 'X'
		a.Signature[0] = 9
		got[0] = '['
		cancel()
		return nil
	}
	err := runLoop(ctx, orchestration.NewLocalDrain(1), o, syntheticLoopOne(raw))
	if err != nil || calls != 1 || string(payload) != "assignment" || signature[0] != 1 || string(raw) != `{"actual":false}` {
		t.Fatal(err, calls, string(payload), signature, string(raw))
	}
}
func TestWorkerPoolLoopHandoffNoSlotErrorIsFatalNotContention(t *testing.T) {
	o := loopFixtureOptions()
	o.Workers = 1
	var calls atomic.Int32
	o.Claim = func(context.Context) (ClaimResult, error) { return ClaimResult{}, nil }
	o.Handoff = func(context.Context, guestbridge.SignedAssignment, json.RawMessage) error {
		calls.Add(1)
		return ErrNoSlot
	}
	err := runLoop(context.Background(), orchestration.NewLocalDrain(1), o, syntheticLoopOne(json.RawMessage(`null`)))
	if !errors.Is(err, ErrUncertain) || calls.Load() != 1 {
		t.Fatal(err, calls.Load())
	}
}
func TestWorkerPoolLoopShutdownWaitsForResultHandoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	o := loopFixtureOptions()
	o.Workers = 1
	entered := make(chan struct{}, 1)
	finish := make(chan struct{})
	defer close(finish)
	o.Claim = func(context.Context) (ClaimResult, error) { return ClaimResult{}, nil }
	o.Handoff = func(call context.Context, _ guestbridge.SignedAssignment, _ json.RawMessage) error {
		entered <- struct{}{}
		select {
		case <-finish:
			return nil
		case <-call.Done():
			return call.Err()
		}
	}
	done := make(chan error, 1)
	go func() {
		done <- runLoop(ctx, orchestration.NewLocalDrain(1), o, syntheticLoopOne(json.RawMessage(`false`)))
	}()
	waitLoopSignal(t, entered)
	cancel()
	select {
	case err := <-done:
		t.Fatal("handoff not joined", err)
	case <-time.After(5 * time.Millisecond):
	}
	finish <- struct{}{}
	if err := receiveLoop(t, done); err != nil {
		t.Fatal(err)
	}
}
func TestWorkerPoolLoopNoncooperativeCallbackReturnsUncertainNotSuccess(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	o := loopFixtureOptions()
	o.Workers = 1
	o.ShutdownTimeout = 10 * time.Millisecond
	entered := make(chan struct{}, 1)
	finish := make(chan struct{})
	defer close(finish)
	o.Claim = func(context.Context) (ClaimResult, error) {
		entered <- struct{}{}
		<-finish
		return ClaimResult{Empty: true}, nil
	}
	done := make(chan error, 1)
	go func() { done <- RunLoop(ctx, orchestration.NewLocalDrain(1), o) }()
	waitLoopSignal(t, entered)
	cancel()
	if err := receiveLoop(t, done); !errors.Is(err, ErrUncertain) {
		t.Fatal("unjoined callback reported success", err)
	}
}
func TestWorkerPoolLoopPanicIsSanitizedUncertain(t *testing.T) {
	o := loopFixtureOptions()
	o.Workers = 1
	o.ShutdownTimeout = 10 * time.Millisecond
	o.Claim = func(context.Context) (ClaimResult, error) { panic("synthetic private callback panic") }
	err := RunLoop(context.Background(), orchestration.NewLocalDrain(1), o)
	if !errors.Is(err, ErrUncertain) {
		t.Fatal(err)
	}
}
func TestWorkerPoolLoopResultBoundAndEmptyNonNilDenyHandoff(t *testing.T) {
	for _, raw := range []json.RawMessage{make(json.RawMessage, 0), json.RawMessage(`null`)} {
		o := loopFixtureOptions()
		o.Workers = 1
		o.MaxResultBytes = 3
		var handoffs int
		o.Claim = func(context.Context) (ClaimResult, error) { return ClaimResult{}, nil }
		o.Handoff = func(context.Context, guestbridge.SignedAssignment, json.RawMessage) error { handoffs++; return nil }
		if err := runLoop(context.Background(), orchestration.NewLocalDrain(1), o, syntheticLoopOne(raw)); !errors.Is(err, ErrUncertain) || handoffs != 0 {
			t.Fatal(err, handoffs)
		}
	}
}
func TestWorkerPoolLoopCanceledBeforeStartNeverClaims(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	o := loopFixtureOptions()
	var calls int
	o.Claim = func(context.Context) (ClaimResult, error) { calls++; return ClaimResult{Empty: true}, nil }
	pool := orchestration.NewLocalDrain(1)
	if err := RunLoop(ctx, pool, o); err != nil || calls != 0 {
		t.Fatal(err, calls)
	}
	if _, ok := pool.Reserve(context.Background()); ok {
		t.Fatal("pre-canceled loop did not close pool")
	}
}

func TestWorkerPoolLoopAdapterErrorsNeverEscape(t *testing.T) {
	o := loopFixtureOptions()
	o.Workers = 1
	o.Claim = func(context.Context) (ClaimResult, error) { return ClaimResult{}, nil }
	o.Handoff = func(context.Context, guestbridge.SignedAssignment, json.RawMessage) error {
		return errors.New("synthetic private credential/response")
	}
	if err := runLoop(context.Background(), orchestration.NewLocalDrain(1), o, syntheticLoopOne(json.RawMessage(`null`))); err != ErrUncertain {
		t.Fatal("adapter error was retained or returned")
	}
}

func TestWorkerPoolLoopAttemptDeadlineSupervisesNoncooperativeClaim(t *testing.T) {
	o := loopFixtureOptions()
	o.Workers = 1
	o.AttemptTimeout = 10 * time.Millisecond
	o.ShutdownTimeout = 10 * time.Millisecond
	entered := make(chan struct{}, 1)
	finish := make(chan struct{})
	defer close(finish)
	o.Claim = func(context.Context) (ClaimResult, error) {
		entered <- struct{}{}
		<-finish
		return ClaimResult{Empty: true}, nil
	}
	done := make(chan error, 1)
	go func() { done <- RunLoop(context.Background(), orchestration.NewLocalDrain(1), o) }()
	waitLoopSignal(t, entered)
	if err := receiveLoop(t, done); !errors.Is(err, ErrUncertain) {
		t.Fatal("expired callback silently stalled/claimed success", err)
	}
}
