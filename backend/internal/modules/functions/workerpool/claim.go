// Package workerpool coordinates local capacity with trusted claim and guest
// transport adapters. It never grants a lease or settles an execution.
package workerpool

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync/atomic"

	"superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/orchestration"
)

var (
	ErrNoSlot    = errors.New("functions worker admission closed")
	ErrUncertain = errors.New("functions worker reconciliation required")
)

// ClaimResult is supplied only by a trusted worker adapter. Empty must mean
// definitive absence of a claim and guest. Timeout, failed launch, failed
// authentication and lost responses must never be mapped to Empty.
// Host is exclusively transferred, including its trusted physical stopper.
type ClaimResult struct {
	Empty      bool
	Host       Transfer
	Assignment guestbridge.SignedAssignment
}

// Transfer owns one trusted host delivery. Copies of the result share a
// single consumption flag. Only the trusted adapter may mint a transfer,
// exactly once per physical launch. Distributed lease replay still requires
// the original durable fences and cannot be enforced by local memory.
type Transfer struct{ state *delivery }
type delivery struct {
	used atomic.Bool
	host guestbridge.Host
}

func NewTransfer(host guestbridge.Host) Transfer {
	return Transfer{state: &delivery{host: host}}
}

type Claim func(context.Context) (ClaimResult, error)

type stopReceipt struct {
	physical guestbridge.Stopper
	stopped  bool
}

func (r *stopReceipt) Stop(ctx context.Context, b guestbridge.Binding) error {
	if err := r.physical.Stop(ctx, b); err != nil {
		return guestbridge.ErrStopped
	}
	if ctx.Err() != nil {
		return guestbridge.ErrStopped
	}
	r.stopped = true
	return nil
}

func present(s guestbridge.Stopper) bool {
	if s == nil {
		return false
	}
	v := reflect.ValueOf(s)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return !v.IsNil()
	}
	return true
}

// RunOne reserves before the trusted claim. It returns nil,nil for a proven
// empty poll. An uncertain outcome intentionally consumes its slot and blocks
// successful drain pending external reconciliation. Never retry by constructing
// a replacement pool. A guest result still requires fenced durable settlement.
func RunOne(ctx context.Context, pool orchestration.LocalDrain, claim Claim) (json.RawMessage, error) {
	if ctx == nil || claim == nil {
		return nil, ErrNoSlot
	}
	release, ok := pool.Reserve(ctx)
	if !ok {
		return nil, ErrNoSlot
	}
	result, err := claim(ctx)
	if err == nil && result.Empty && result.Host.state == nil && result.Assignment.KeyID == "" && result.Assignment.Payload == nil && result.Assignment.Signature == nil {
		release()
		return nil, nil
	}
	// A late response can transfer a physical guest even after cancellation.
	// Run its ordinary bounded cleanup path but never accept output for a
	// contradictory or failed claim.
	if result.Host.state == nil || !result.Host.state.used.CompareAndSwap(false, true) || !present(result.Host.state.host.Stopper) {
		return nil, ErrUncertain
	}
	host := result.Host.state.host
	receipt := &stopReceipt{physical: host.Stopper}
	host.Stopper = receipt
	if err != nil || result.Empty {
		host.Guard = nil // force the existing cleanup-only path before any guest I/O
	}
	raw, runErr := host.Run(ctx, result.Assignment)
	if !receipt.stopped {
		return nil, ErrUncertain
	}
	if err != nil || result.Empty {
		return nil, ErrUncertain
	}
	release()
	if runErr != nil {
		return nil, runErr
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return raw, nil
}
