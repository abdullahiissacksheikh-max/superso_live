package workerpool

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/orchestration"
)

// ResultHandoff transfers a confirmed RunOne result to a trusted fenced durable
// settlement adapter. Local physical quiescence does not settle it. Handoff must
// honor its context; any error is unresolved and is never automatically resent.
// Assignment/result are owned copies for this one call. No Host/Stopper is exposed.
type ResultHandoff func(context.Context, guestbridge.SignedAssignment, json.RawMessage) error

type LoopOptions struct {
	// The caller must supply an enabled, sufficiently sized LocalDrain. Its
	// public API does not distinguish an invalid/closed pool from contention.
	// This loop neither installs startup wiring nor qualifies that capacity.
	Workers         int
	PollInterval    time.Duration
	AttemptTimeout  time.Duration
	ShutdownTimeout time.Duration
	MaxResultBytes  int
	Claim           Claim
	Handoff         ResultHandoff
}

var ErrLoopOptions = errors.New("functions worker loop options unavailable")

func (o LoopOptions) valid() bool {
	return o.Workers >= 1 && o.Workers <= 64 && o.PollInterval >= 10*time.Millisecond && o.PollInterval <= time.Minute && o.AttemptTimeout >= 10*time.Millisecond && o.AttemptTimeout <= time.Hour && o.ShutdownTimeout >= 10*time.Millisecond && o.ShutdownTimeout <= time.Minute && o.MaxResultBytes >= 1 && o.MaxResultBytes <= 1024*1024 && o.Claim != nil && o.Handoff != nil
}

// RunLoop uses an already supplied local pool; it creates no readiness, lease,
// capacity qualification or daemon. Do not replace the pool after uncertainty.
// Parent cancellation stops new claims and closes admission permanently. Work
// already admitted gets its attempt deadline and bounded shutdown grace, rather
// than receiving immediate cancellation as if local abort proved physical stop.
// nil means only all loop workers joined, handoffs returned nil and local Drain
// succeeded. It is not runtime qualification or independent durable proof.
// Trusted callbacks that ignore deadlines can outlive a failed bounded return;
// callers must reconcile them, never assume shutdown or start a replacement.
func RunLoop(ctx context.Context, pool orchestration.LocalDrain, o LoopOptions) error {
	return runLoop(ctx, pool, o, RunOne)
}

type oneAttempt func(context.Context, orchestration.LocalDrain, Claim) (json.RawMessage, error)

func runLoop(ctx context.Context, pool orchestration.LocalDrain, o LoopOptions, one oneAttempt) error {
	if ctx == nil || !o.valid() || one == nil {
		return ErrLoopOptions
	}
	if ctx.Err() != nil {
		drainCtx, cancel := context.WithTimeout(context.Background(), o.ShutdownTimeout)
		defer cancel()
		if e := pool.Drain(drainCtx); e != nil {
			return ErrUncertain
		}
		return nil
	}
	work, cancelWork := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelWork()
	var stopping atomic.Bool
	stop := make(chan struct{})
	var stopOnce sync.Once
	beginStop := func() { stopOnce.Do(func() { stopping.Store(true); close(stop) }) }
	var failureMu sync.Mutex
	var failure error
	recordFailure := func(err error) {
		failureMu.Lock()
		// Never retain adapter errors: they may contain credentials or payloads.
		failure = ErrUncertain
		failureMu.Unlock()
		beginStop()
	}
	var wg sync.WaitGroup
	for i := 0; i < o.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if recover() != nil {
					recordFailure(ErrUncertain)
				}
			}()
			for {
				if stopping.Load() || ctx.Err() != nil {
					return
				}
				err := func() error {
					attempt, cancel := context.WithTimeout(work, o.AttemptTimeout)
					defer cancel()
					// A trusted callback ignoring its deadline cannot silently stall supervision.
					watchDone := make(chan struct{})
					stopWatch := context.AfterFunc(attempt, func() { defer close(watchDone); recordFailure(ErrUncertain) })
					defer func() {
						if !stopWatch() {
							<-watchDone
						}
					}()
					var assignment guestbridge.SignedAssignment
					definitiveEmpty := false
					raw, err := one(attempt, pool, func(call context.Context) (ClaimResult, error) {
						// This definitive empty response precedes the trusted Claim call. It is
						// never used for a timeout/lost response after that call has started.
						if stopping.Load() || ctx.Err() != nil {
							definitiveEmpty = true
							return ClaimResult{Empty: true}, nil
						}
						result, e := o.Claim(call)
						if len(result.Assignment.KeyID) > 128 || len(result.Assignment.Payload) > 300*1024 || len(result.Assignment.Signature) > 64 {
							result.Assignment = guestbridge.SignedAssignment{}
							return result, ErrUncertain
						}
						result.Assignment = copyAssignment(result.Assignment)
						assignment = copyAssignment(result.Assignment)
						definitiveEmpty = e == nil && result.Empty
						return result, e
					})
					admissionBusy := err == ErrNoSlot
					if err == nil && len(raw) == 0 && (!definitiveEmpty || raw != nil) {
						err = ErrUncertain
					}
					if err == nil && len(raw) > 0 {
						if len(raw) > o.MaxResultBytes || attempt.Err() != nil {
							err = ErrUncertain
						} else {
							err = o.Handoff(attempt, assignment, append(json.RawMessage(nil), raw...))
							if attempt.Err() != nil {
								err = ErrUncertain
							}
						}
					}
					if admissionBusy {
						return nil
					}
					return err
				}()
				if err != nil {
					recordFailure(err)
					return
				}
				// Every poll, including completed work and contention, waits. There is no
				// hot spin, error retry, or unbounded goroutine per claimed item.
				timer := time.NewTimer(o.PollInterval)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-stop:
					timer.Stop()
					return
				case <-timer.C:
				}
			}
		}()
	}
	joined := make(chan struct{})
	go func() { wg.Wait(); close(joined) }()
	select {
	case <-ctx.Done():
		beginStop()
	case <-stop:
	case <-joined:
		beginStop()
	}
	// Drain closes the shared pool admission immediately, even though its wait
	// proceeds concurrently with completion/handoff of already admitted work.
	shutdown, cancelShutdown := context.WithTimeout(context.Background(), o.ShutdownTimeout)
	defer cancelShutdown()
	drained := make(chan error, 1)
	go func() { drained <- pool.Drain(shutdown) }()
	var drainErr error
	joinedDone, drainDone := false, false
	for !joinedDone || !drainDone {
		select {
		case <-joined:
			joinedDone = true
			joined = nil
		case drainErr = <-drained:
			drainDone = true
			drained = nil
		case <-shutdown.Done():
			cancelWork()
			return errors.Join(ErrUncertain, shutdown.Err())
		}
	}
	failureMu.Lock()
	result := failure
	failureMu.Unlock()
	if result != nil || drainErr != nil {
		return ErrUncertain
	}
	return nil
}

func copyAssignment(a guestbridge.SignedAssignment) guestbridge.SignedAssignment {
	a.Payload = append([]byte(nil), a.Payload...)
	a.Signature = append([]byte(nil), a.Signature...)
	return a
}
