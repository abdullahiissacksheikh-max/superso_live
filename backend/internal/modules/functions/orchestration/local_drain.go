package orchestration

import (
	"context"
	"sync"
)

// LocalDrain bounds concurrent claim attempts and their physical work in ONE
// process. It is never proof of readiness, authority, or durable settlement.
// All copies share the same state. The zero value denies reservations.
type LocalDrain struct{ state *drainState }
type drainState struct {
	mu               sync.Mutex
	capacity, active int
	stopping         bool
	empty            chan struct{}
}

// NewLocalDrain takes the already qualified local limit. Disabled plans keep
// zero capacity. No registration, qualification or claim occurs here.
func NewLocalDrain(capacity int) LocalDrain {
	if capacity < 0 {
		capacity = 0
	}
	return LocalDrain{&drainState{capacity: capacity, empty: make(chan struct{})}}
}

// Reserve before initiating a claim. On success the caller must invoke the
// returned function once a claim is definitively absent or physical teardown
// has been confirmed. Do not release on cancellation or uncertain completion.
// A reservation racing drain either fails or is counted until release.
func (d LocalDrain) Reserve(ctx context.Context) (release func(), ok bool) {
	s := d.state
	if s == nil || ctx == nil {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopping || s.active >= s.capacity || ctx.Err() != nil {
		return nil, false
	}
	s.active++
	return sync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.active--
		if s.stopping && s.active == 0 {
			close(s.empty)
		}
	}), true
}

// Drain closes admission permanently, even if the waiter is already canceled.
// A timeout never frees a slot. Multiple waiters may join or retry independently.
// Success reports only local quiescence, never a safe host restart by itself.
func (d LocalDrain) Drain(ctx context.Context) error {
	s := d.state
	if s == nil {
		return ErrUnqualified
	}
	s.mu.Lock()
	if !s.stopping {
		s.stopping = true
		if s.active == 0 {
			close(s.empty)
		}
	}
	s.mu.Unlock()
	if ctx == nil {
		return ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-s.empty:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
