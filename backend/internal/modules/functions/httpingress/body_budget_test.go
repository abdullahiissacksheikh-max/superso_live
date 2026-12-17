package httpingress

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type bodyReadFunc func([]byte) (int, error)

func (f bodyReadFunc) Read(p []byte) (int, error) { return f(p) }

type nilBodyReader struct{}

func (*nilBodyReader) Read([]byte) (int, error) { panic("typed nil must not be called") }

type nilBodyContext struct{ context.Context }

func (*nilBodyContext) Err() error { panic("typed nil context must not be called") }

func newTestBodyBudget(t *testing.T, slots int, capacity int64) *BodyBudget {
	t.Helper()
	b, e := NewBodyBudget(slots, capacity)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func readTestBody(t *testing.T, b *BodyBudget, s string, limit int) *OwnedBody {
	t.Helper()
	out, e := b.Read(context.Background(), strings.NewReader(s), limit)
	if e != nil {
		t.Fatal(e)
	}
	return out
}

func TestBodyBudgetPositiveConfigAndInvalidInputs(t *testing.T) {
	for _, tt := range []struct {
		slots int
		bytes int64
	}{{0, 1}, {-1, 1}, {1, 0}, {1, -1}} {
		if _, e := NewBodyBudget(tt.slots, tt.bytes); !errors.Is(e, ErrBodyBudgetInvalid) {
			t.Fatal("invalid configuration accepted", tt)
		}
	}
	b := newTestBodyBudget(t, 1, 8)
	var nr *nilBodyReader
	var nc *nilBodyContext
	for _, tt := range []struct {
		name  string
		ctx   context.Context
		r     io.Reader
		limit int
	}{
		{"nil-reader", context.Background(), nil, 1}, {"typednil-reader", context.Background(), nr, 1}, {"nil-context", nil, strings.NewReader("x"), 1}, {"typednil-context", nc, strings.NewReader("x"), 1},
		{"zero", context.Background(), strings.NewReader("x"), 0}, {"negative", context.Background(), strings.NewReader("x"), -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if out, e := b.Read(tt.ctx, tt.r, tt.limit); out != nil || !errors.Is(e, ErrBodyBudgetInvalid) {
				t.Fatal("invalid read accepted", e)
			}
		})
	}
	for _, budget := range []*BodyBudget{nil, {}} {
		if out, e := budget.Read(context.Background(), strings.NewReader("x"), 1); out != nil || !errors.Is(e, ErrBodyBudgetUnavailable) {
			t.Fatal("missing budget accepted", e)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	if out, e := b.Read(ctx, bodyReadFunc(func([]byte) (int, error) { called = true; return 0, io.EOF }), 1); out != nil || !errors.Is(e, context.Canceled) || called {
		t.Fatal("canceled input reached reader", e)
	}
	// Explicit huge operator capacities allocate no slot array or body at construction.
	huge := newTestBodyBudget(t, int(^uint(0)>>1), int64(^uint64(0)>>1))
	readTestBody(t, huge, "x", 1).Close()
}

func TestBodyBudgetExactOverflowAndEnvelopeCeiling(t *testing.T) {
	b := newTestBodyBudget(t, 1, int64(MaxEventEnvelopeBytes)+1)
	for _, size := range []int{0, 1, 8, MaxEventEnvelopeBytes} {
		t.Run("bytes-"+strconv.Itoa(size), func(t *testing.T) {
			limit := size
			if limit == 0 {
				limit = 1
			}
			text := strings.Repeat("x", size)
			body := readTestBody(t, b, text, limit)
			if body.Len() != size {
				t.Fatal("length changed")
			}
			if e := body.WithBytes(func(raw []byte) error {
				if string(raw) != text {
					t.Fatal("raw bytes changed")
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
			body.Close()
		})
	}
	if out, e := b.Read(context.Background(), strings.NewReader(strings.Repeat("x", MaxEventEnvelopeBytes+1)), MaxEventEnvelopeBytes); out != nil || !errors.Is(e, ErrBodyTooLarge) {
		t.Fatal("overflow truncated", e)
	}
	for _, limit := range []int{MaxEventEnvelopeBytes + 1, int(^uint(0) >> 1)} {
		called := false
		if out, e := b.Read(context.Background(), bodyReadFunc(func([]byte) (int, error) { called = true; return 0, io.EOF }), limit); out != nil || !errors.Is(e, ErrBodyBudgetInvalid) || called {
			t.Fatal("huge limit allocated/read", e)
		}
	}
	readTestBody(t, b, "x", 1).Close()
}

func TestBodyBudgetDualReservationAndRollback(t *testing.T) {
	b := newTestBodyBudget(t, 2, 4)
	first := readTestBody(t, b, "abc", 3)
	called := false
	if out, e := b.Read(context.Background(), bodyReadFunc(func([]byte) (int, error) { called = true; return 0, io.EOF }), 1); out != nil || !errors.Is(e, ErrBodyBudgetUnavailable) || called {
		t.Fatal("byte denial reached reader", e)
	}
	first.Close()
	a, c := readTestBody(t, b, "a", 1), readTestBody(t, b, "b", 1)
	if out, e := b.Read(context.Background(), strings.NewReader("c"), 1); out != nil || !errors.Is(e, ErrBodyBudgetUnavailable) {
		t.Fatal("slot limit bypass", e)
	}
	a.Close()
	c.Close()
	readTestBody(t, b, "abc", 3).Close()
}

func TestBodyBudgetReadErrorPanicAndNoProgressCleanup(t *testing.T) {
	b := newTestBodyBudget(t, 1, 5)
	sentinel := errors.New("trusted read failure")
	for _, kind := range []string{"error", "overflow", "negative-count", "long-count", "panic"} {
		t.Run(kind, func(t *testing.T) {
			var observed []byte
			r := bodyReadFunc(func(p []byte) (int, error) {
				observed = p
				copy(p, []byte("secret"))
				switch kind {
				case "error":
					return 1, sentinel
				case "overflow":
					return len(p), io.EOF
				case "negative-count":
					return -1, nil
				case "long-count":
					return len(p) + 1, nil
				case "panic":
					panic("trusted read panic")
				}
				return 0, io.EOF
			})
			func() {
				defer func() {
					x := recover()
					if kind == "panic" && x == nil {
						t.Fatal("panic not propagated")
					}
					if kind != "panic" && x != nil {
						t.Fatal(x)
					}
				}()
				out, e := b.Read(context.Background(), r, 4)
				if kind != "panic" && (out != nil || e == nil) {
					t.Fatal("bad read accepted")
				}
			}()
			if !bytes.Equal(observed, make([]byte, len(observed))) {
				t.Fatal("failed-read buffer not cleared")
			}
			readTestBody(t, b, "ok", 4).Close()
		})
	}
	calls := 0
	if out, e := b.Read(context.Background(), bodyReadFunc(func([]byte) (int, error) { calls++; return 0, nil }), 4); out != nil || !errors.Is(e, io.ErrNoProgress) || calls > 100 {
		t.Fatal("no progress spin", e, calls)
	}
	readTestBody(t, b, "ok", 4).Close()
}

func TestBodyBudgetShortReadsAndEOFTogether(t *testing.T) {
	b := newTestBodyBudget(t, 1, 5)
	left := []byte("abcd")
	zero := true
	r := bodyReadFunc(func(p []byte) (int, error) {
		if zero {
			zero = false
			return 0, nil
		}
		if len(left) == 0 {
			return 0, io.EOF
		}
		p[0] = left[0]
		left = left[1:]
		if len(left) == 0 {
			return 1, io.EOF
		}
		return 1, nil
	})
	body, e := b.Read(context.Background(), r, 4)
	if e != nil {
		t.Fatal(e)
	}
	defer body.Close()
	if e = body.WithBytes(func(p []byte) error {
		if string(p) != "abcd" {
			t.Fatal("short read lost bytes")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}

func TestBodyBudgetCanceledBlockedReadKeepsCredit(t *testing.T) {
	b := newTestBodyBudget(t, 1, 5)
	ctx, cancel := context.WithCancel(context.Background())
	entered, resume := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(resume) }) }
	defer unblock()
	var observed []byte
	r := bodyReadFunc(func(p []byte) (int, error) { observed = p; copy(p, "data"); close(entered); <-resume; return 4, io.EOF })
	done := make(chan error, 1)
	go func() { _, e := b.Read(ctx, r, 4); done <- e }()
	select {
	case <-entered:
	case e := <-done:
		t.Fatal("read ended before blocking", e)
	case <-time.After(5 * time.Second):
		t.Fatal("reader not entered")
	}
	cancel()
	select {
	case e := <-done:
		t.Fatal("returned before active Reader ended", e)
	default:
	}
	if out, e := b.Read(context.Background(), strings.NewReader("x"), 1); out != nil || !errors.Is(e, ErrBodyBudgetUnavailable) {
		t.Fatal("cancellation reused live credit", e)
	}
	unblock()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("owned Reader did not complete")
	}
	if !bytes.Equal(observed, make([]byte, len(observed))) {
		t.Fatal("canceled bytes not cleared")
	}
	readTestBody(t, b, "ok", 4).Close()
}

func TestBodyBudgetBorrowCloseAndCopiedHandleLifetime(t *testing.T) {
	b := newTestBodyBudget(t, 1, 5)
	body := readTestBody(t, b, "data", 4)
	copyHandle := *body
	entered, resume := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(resume) }) }
	defer unblock()
	borrowDone, closed := make(chan error, 1), make(chan error, 1)
	var observed []byte
	go func() {
		borrowDone <- body.WithBytes(func(p []byte) error { observed = p; close(entered); <-resume; return nil })
	}()
	<-entered
	go func() { closed <- copyHandle.Close() }()
	if out, e := b.Read(context.Background(), strings.NewReader("x"), 1); out != nil || !errors.Is(e, ErrBodyBudgetUnavailable) {
		t.Fatal("close reused borrowed credit", e)
	}
	select {
	case <-closed:
		t.Fatal("closed during active borrow")
	default:
	}
	unblock()
	if e := <-borrowDone; e != nil {
		t.Fatal(e)
	}
	if e := <-closed; e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(observed, make([]byte, len(observed))) || body.Len() != 0 {
		t.Fatal("closed body not cleared")
	}
	if e := body.WithBytes(func([]byte) error { return nil }); !errors.Is(e, ErrBodyClosed) {
		t.Fatal("closed borrow accepted", e)
	}
	if e := body.Close(); e != nil {
		t.Fatal(e)
	}
	copyHandle.Close()
	readTestBody(t, b, "ok", 4).Close()
}

func TestBodyBudgetBorrowPanicErrorAndExplicitOwnerClose(t *testing.T) {
	b := newTestBodyBudget(t, 1, 5)
	body := readTestBody(t, b, "data", 4)
	sentinel := errors.New("borrow failed")
	if e := body.WithBytes(func([]byte) error { return sentinel }); !errors.Is(e, sentinel) {
		t.Fatal(e)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("borrow panic not propagated")
			}
		}()
		_ = body.WithBytes(func([]byte) error { panic("trusted borrow panic") })
	}()
	body.Close() // panic unlocked; the actual owner can always perform its defer.
	readTestBody(t, b, "ok", 4).Close()
	var empty *OwnedBody
	if e := empty.WithBytes(func([]byte) error { return nil }); !errors.Is(e, ErrBodyBudgetInvalid) {
		t.Fatal(e)
	}
	empty.Close()
}

func TestBodyBudgetConcurrentReadersAndRepeatedClose(t *testing.T) {
	b := newTestBodyBudget(t, 4, 4*17)
	var wg sync.WaitGroup
	var active atomic.Int64
	var peak atomic.Int64
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				body, e := b.Read(context.Background(), strings.NewReader("trusted raw"), 16)
				if errors.Is(e, ErrBodyBudgetUnavailable) {
					continue
				}
				if e != nil {
					t.Error(e)
					return
				}
				n := active.Add(1)
				for {
					old := peak.Load()
					if n <= old || peak.CompareAndSwap(old, n) {
						break
					}
				}
				if e = body.WithBytes(func(p []byte) error {
					if string(p) != "trusted raw" {
						t.Error("concurrent bytes changed")
					}
					return nil
				}); e != nil {
					t.Error(e)
				}
				active.Add(-1)
				body.Close()
				body.Close()
			}
		}()
	}
	wg.Wait()
	if peak.Load() < 1 || peak.Load() > 4 || active.Load() != 0 {
		t.Fatal("concurrency budget exceeded", peak.Load())
	}
	readTestBody(t, b, "x", 16).Close()
}
