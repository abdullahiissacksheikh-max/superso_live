package httpingress

import (
	"context"
	"errors"
	"io"
	"reflect"
	"sync"

	"golang.org/x/sync/semaphore"
)

var ErrBodyBudgetInvalid = errors.New("invalid raw-body budget request")
var ErrBodyBudgetUnavailable = errors.New("raw-body budget unavailable")
var ErrBodyTooLarge = errors.New("raw body exceeds limit")
var ErrBodyClosed = errors.New("owned raw body closed")

// BodyBudget is H01-specific and bounds simultaneous owned raw buffers, not parser copies, transport
// prefetch, pooled framework buffers or total RSS. It has no permissive defaults,
// waiter queue, background goroutines or framework integration.
type BodyBudget struct {
	mu           sync.Mutex
	slots, bytes *semaphore.Weighted
	maxBytes     int64
}

func NewBodyBudget(maxConcurrent int, maxBytes int64) (*BodyBudget, error) {
	if maxConcurrent <= 0 || maxBytes <= 0 {
		return nil, ErrBodyBudgetInvalid
	}
	return &BodyBudget{slots: semaphore.NewWeighted(int64(maxConcurrent)), bytes: semaphore.NewWeighted(maxBytes), maxBytes: maxBytes}, nil
}

func nilBodyValue(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return r.IsNil()
	}
	return false
}

func (b *BodyBudget) reserve(ctx context.Context, weight int64) (func(), error) {
	if b == nil || b.slots == nil || b.bytes == nil || b.maxBytes <= 0 {
		return nil, ErrBodyBudgetUnavailable
	}
	if nilBodyValue(ctx) || weight <= 0 {
		return nil, ErrBodyBudgetInvalid
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if weight > b.maxBytes {
		return nil, ErrBodyBudgetUnavailable
	}
	// Serialize the dual TryAcquire/rollback operation: no caller observes a
	// successful slot without its corresponding complete byte reservation.
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !b.slots.TryAcquire(1) {
		return nil, ErrBodyBudgetUnavailable
	}
	if !b.bytes.TryAcquire(weight) {
		b.slots.Release(1)
		return nil, ErrBodyBudgetUnavailable
	}
	var once sync.Once
	release := func() {
		once.Do(func() { b.mu.Lock(); defer b.mu.Unlock(); b.bytes.Release(weight); b.slots.Release(1) })
	}
	return release, nil
}

type ownedBodyState struct {
	mu      sync.Mutex
	storage []byte
	n       int
	release func()
	closed  bool
}

// OwnedBody shares one lifetime state even if the handle is copied. The caller
// must Close on every success path, normally by immediate defer. Context
// cancellation after Read succeeds does not revoke an active borrow or release
// ownership automatically. No bytes may outlive their synchronous WithBytes use.
type OwnedBody struct{ state *ownedBodyState }

func (b *OwnedBody) Len() int {
	if b == nil || b.state == nil {
		return 0
	}
	s := b.state
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0
	}
	return s.n
}

// WithBytes lends the exact raw slice under the lifetime lock. This is a trusted
// synchronous borrow: fn MUST NOT retain its alias, launch asynchronous users,
// or reenter Close/Len/WithBytes on this handle (or a copied handle). The owner
// must still Close after fn errors/panics. Unlock is deferred on panic so the
// owner's deferred Close can clear/release. Concurrent Close waits for fn.
func (b *OwnedBody) WithBytes(fn func([]byte) error) error {
	if b == nil || b.state == nil || fn == nil {
		return ErrBodyBudgetInvalid
	}
	s := b.state
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrBodyClosed
	}
	return fn(s.storage[:s.n])
}

func (b *OwnedBody) Close() error {
	if b == nil || b.state == nil {
		return nil
	}
	s := b.state
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	clear(s.storage)
	s.storage = nil
	s.n = 0
	s.release()
	s.release = nil
	return nil
}

// Read reserves one slot and limit+1 bytes BEFORE allocating or calling r.Read.
// It detects overflow, never truncates, and accepts a true empty raw stream;
// JSON/auth/nonempty policy is separate. No goroutine tries to interrupt r:
// cancellation is checked before/after EACH Read, but cannot unblock an arbitrary
// blocked Reader. Its credit remains held until that active Read returns. A
// transport integration must provide a real read deadline/Close to unblock it.
// This method does not close caller-owned r, drain excess bytes or salvage a
// connection. The future adapter must close undrained failed HTTP requests.
func (b *BodyBudget) Read(ctx context.Context, r io.Reader, limit int) (*OwnedBody, error) {
	if nilBodyValue(ctx) || nilBodyValue(r) || limit <= 0 || limit > MaxEventEnvelopeBytes || limit == int(^uint(0)>>1) {
		return nil, ErrBodyBudgetInvalid
	}
	weight := int64(limit) + 1
	release, err := b.reserve(ctx, weight)
	if err != nil {
		return nil, err
	}
	var storage []byte
	transferred := false
	defer func() {
		if !transferred {
			clear(storage)
			release()
		}
	}()
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	storage = make([]byte, limit+1)
	n, emptyReads := 0, 0
	for {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		got, readErr := r.Read(storage[n:])
		if got < 0 || got > len(storage)-n {
			return nil, ErrBodyBudgetInvalid
		}
		n += got
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		if n > limit {
			return nil, ErrBodyTooLarge
		}
		if readErr != nil {
			if readErr != io.EOF {
				return nil, readErr
			}
			body := &OwnedBody{state: &ownedBodyState{storage: storage, n: n, release: release}}
			transferred = true
			return body, nil
		}
		if got == 0 {
			emptyReads++
			if emptyReads >= 100 {
				return nil, io.ErrNoProgress
			}
		} else {
			emptyReads = 0
		}
	}
}
