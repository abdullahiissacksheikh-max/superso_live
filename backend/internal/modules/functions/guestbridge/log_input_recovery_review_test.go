package guestbridge

import (
	"context"
	"encoding/json"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

type recoveryEOFWitness struct {
	ControlConn
	seen  bool
	onEOF func()
}

func (c *recoveryEOFWitness) Read(b []byte) (int, error) {
	n, e := c.ControlConn.Read(b)
	if e == io.EOF {
		c.seen = true
		if c.onEOF != nil {
			c.onEOF()
		}
	}
	return n, e
}

type recoveryClosureSink struct {
	events     *[]string
	finish     func(context.Context, Binding) error
	appendFail bool
}

func (s *recoveryClosureSink) Append(context.Context, Binding, string, []byte) error {
	*s.events = append(*s.events, "append")
	if s.appendFail {
		return ErrUnavailable
	}
	return nil
}
func (s *recoveryClosureSink) FinishGuestInput(c context.Context, b Binding) error {
	*s.events = append(*s.events, "finish")
	return s.finish(c, b)
}
func (s *recoveryClosureSink) Abort() { *s.events = append(*s.events, "abort") }

type recoveryClosureStop struct {
	events *[]string
	t      *testing.T
}

func (s recoveryClosureStop) Stop(c context.Context, _ Binding) error {
	*s.events = append(*s.events, "stop")
	deadline, ok := c.Deadline()
	if !ok || c.Err() != nil || !deadline.After(time.Now()) {
		s.t.Error("cleanup did not receive independent live bounded context")
	}
	return nil
}

// Trusted synthetic framing only: no adapter, handler, runner, VM or provider.
func TestRecoveryGuestLogClosureGuardsAndOrder(t *testing.T) {
	for _, mode := range []string{"success", "revoked-at-eof", "deadline-in-finalizer", "append-failure", "wrong-frame-lease", "eof-without-result"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			hc, gc := pair(t)
			witness := &recoveryEOFWitness{ControlConn: hc}
			h, _ := hostFixture(f, witness)
			events := []string{}
			h.Stopper = recoveryClosureStop{&events, t}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "deadline-in-finalizer" {
				ctx, cancel = context.WithTimeout(ctx, time.Second)
				defer cancel()
			}
			g := h.Guard.(*guard)
			if mode == "revoked-at-eof" {
				witness.onEOF = func() { g.denyAt = 1 }
			}
			sink := &recoveryClosureSink{events: &events, appendFail: mode == "append-failure"}
			sink.finish = func(c context.Context, b Binding) error {
				if !witness.seen {
					t.Error("capture finalized before transport EOF")
				}
				if g.n != 3 {
					t.Error("capture finalized before expected current guard", g.n)
				}
				if !reflect.DeepEqual(b, h.Binding) {
					t.Error("wrong immutable original binding")
				}
				if mode == "deadline-in-finalizer" {
					<-c.Done()
				}
				return nil
			}
			h.Logs = sink
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer gc.Close()
				_, _ = fnruntime.ReadFrame(gc)
				if mode == "eof-without-result" {
					_ = gc.CloseWrite()
					return
				}
				if mode == "append-failure" {
					_ = writeJSON(gc, Frame{Type: "log", LeaseID: f.a.Binding.LeaseID, Nonce: f.a.Binding.Nonce, Sequence: 1, Stream: "stdout", Data: []byte("trusted synthetic text")})
					return
				}
				frame := Frame{Type: "result", LeaseID: f.a.Binding.LeaseID, Nonce: f.a.Binding.Nonce, Sequence: 1, Result: json.RawMessage(`{"protocol":"superso.functions/1","output":null}`)}
				if mode == "wrong-frame-lease" {
					frame.LeaseID = uuid.New()
				}
				_ = writeJSON(gc, frame)
				_ = gc.CloseWrite()
			}()
			result, err := h.Run(ctx, f.s)
			<-done
			want := []string{"stop", "abort"}
			switch mode {
			case "success":
				want = []string{"finish", "stop"}
			case "deadline-in-finalizer":
				want = []string{"finish", "stop", "abort"}
			case "append-failure":
				want = []string{"append", "stop", "abort"}
			}
			if !reflect.DeepEqual(events, want) {
				t.Fatalf("closure order %v, want %v", events, want)
			}
			if mode == "success" {
				if err != nil || len(result) == 0 || g.n != 4 {
					t.Fatal("valid closure failed or post-flush guard absent", err, g.n)
				}
			} else if err == nil || result != nil {
				t.Fatal("invalid closure retained result", err)
			}
		})
	}
}
