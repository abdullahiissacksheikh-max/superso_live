package logcapture

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Actual owned SQL policy; simulated qualification and append acknowledgment.
// No guest execution, durable receipt or physical isolation is demonstrated.
func TestGuestInputFinalizationBindsAndClearsCapture(t *testing.T) {
	_, c, appender := captureFixture(t)
	for _, mode := range []string{"success", "wrong-nonce", "wrong-job", "wrong-attempt", "wrong-request", "canceled", "ack-error"} {
		t.Run(mode, func(t *testing.T) {
			appender.chunks = nil
			appender.reject = false
			s, err := New(context.Background(), c)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.Append(context.Background(), c.Binding, "stdout", []byte("safe tail")); err != nil {
				t.Fatal(err)
			}
			b := cloneBinding(c.Binding)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch mode {
			case "wrong-nonce":
				b.Nonce = "different"
			case "wrong-job":
				b.JobID = uuid.New()
			case "wrong-attempt":
				id := uuid.New()
				b.ExecutionAttemptID = &id
			case "wrong-request":
				b.RequestSHA256 = strings.Repeat("e", 64)
			case "canceled":
				cancel()
			case "ack-error":
				appender.reject = true
			}
			err = s.FinishGuestInput(ctx, b)
			if mode == "success" {
				if err != nil || strings.Join(appender.chunks, "") != "safe tail" {
					t.Fatal("tail not published", err)
				}
			} else if err == nil {
				t.Fatal("invalid finalization accepted")
			}
			if !s.closed || s.stream.pending != nil || s.stream.output != nil {
				t.Fatal("capture retained plaintext")
			}
			if s.FinishGuestInput(context.Background(), c.Binding) == nil {
				t.Fatal("closed capture finalized twice")
			}
			s.Abort()
			s.Abort()
		})
	}
	var missing *Session
	if missing.FinishGuestInput(context.Background(), c.Binding) == nil {
		t.Fatal("nil capture accepted")
	}
}
