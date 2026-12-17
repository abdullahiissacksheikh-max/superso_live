package guestbridge

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

// Trusted synthetic byte transport only; no guest/handler/builder/VMM runs.
type inputClosureSink struct {
	logs
	finish, abort int
	hook          func(context.Context, Binding) error
}

func (s *inputClosureSink) FinishGuestInput(ctx context.Context, b Binding) error {
	s.finish++
	if s.hook != nil {
		return s.hook(ctx, b)
	}
	return nil
}
func (s *inputClosureSink) Abort() { s.abort++ }

func TestGuestLogInputClosure(t *testing.T) {
	for _, mode := range []string{"success", "flush-error", "post-flush-revocation", "post-flush-cancel", "trailing-byte", "bad-result", "stop-error", "detached-binding"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			hc, gc := pair(t)
			h, stopped := hostFixture(f, hc)
			sink := &inputClosureSink{}
			h.Logs = sink
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			sink.hook = func(_ context.Context, b Binding) error {
				switch mode {
				case "flush-error":
					return ErrUnavailable
				case "post-flush-revocation":
					h.Guard.(*guard).denyAt = 1
				case "post-flush-cancel":
					cancel()
				case "detached-binding":
					*b.ExecutionID = uuid.New()
					*b.ExecutionAttemptID = uuid.New()
					*b.DeploymentID = uuid.New()
				}
				return nil
			}
			if mode == "stop-error" {
				stopped.fail = true
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer gc.Close()
				_, _ = fnruntime.ReadFrame(gc)
				frame := Frame{Type: "result", LeaseID: f.a.Binding.LeaseID, Nonce: f.a.Binding.Nonce, Sequence: 1, Result: json.RawMessage(`{"protocol":"superso.functions/1","output":null}`)}
				if mode == "bad-result" {
					frame.Result = json.RawMessage(`{"ready":true}`)
				}
				_ = writeJSON(gc, frame)
				if mode == "trailing-byte" {
					_, _ = gc.Write([]byte{1})
				}
				_ = gc.CloseWrite()
			}()
			before, _ := json.Marshal(h.Binding)
			r, err := h.Run(ctx, f.s)
			<-done
			after, _ := json.Marshal(h.Binding)
			if string(before) != string(after) {
				t.Fatal("callback changed trusted binding")
			}
			success := mode == "success" || mode == "detached-binding"
			if success && (err != nil || len(r) == 0 || sink.abort != 0) {
				t.Fatal("valid input closure denied", err)
			}
			if !success && (err == nil || r != nil || sink.abort != 1) {
				t.Fatal("failure retained result/capture", err)
			}
			wantFinish := 1
			if mode == "bad-result" || mode == "trailing-byte" {
				wantFinish = 0
			}
			if sink.finish != wantFinish || stopped.n != 1 {
				t.Fatal("closure/teardown count", sink.finish, stopped.n)
			}
		})
	}
}
