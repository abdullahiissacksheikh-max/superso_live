package hostworker

import (
	"context"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestQuietLeaseCancellation(t *testing.T) {
	for _, mode := range []string{"revoked", "epoch", "partition", "expired", "healthy"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			a := newAttempt(t, func(w http.ResponseWriter, r *http.Request) {
				if _, err := io.Copy(io.Discard, r.Body); err != nil {
					return
				}
				n := calls.Add(1)
				expires := time.Now().Add(15 * time.Second)
				epoch := 7
				if n > 1 {
					switch mode {
					case "epoch":
						epoch++
					case "expired":
						expires = time.Now().Add(-time.Second)
					case "partition":
						select {
						case <-r.Context().Done():
						case <-time.After(heartbeatProbe + 2*time.Second):
						}
						return
					}
				}
				send(w, map[string]any{"expires_at": expires, "policy_epoch": epoch, "cancel_requested": n > 1 && mode == "revoked"})
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if err := a.heartbeat(ctx); err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() { defer close(done); a.watchLease(ctx, cancel) }()
			select {
			case <-ctx.Done():
				if mode == "healthy" || calls.Load() != 2 {
					t.Fatalf("unexpected cancellation after %d requests", calls.Load())
				}
			// A partition is detected within one tick plus heartbeatProbe.
			case <-time.After(heartbeatProbe + 1500*time.Millisecond):
				if mode != "healthy" || calls.Load() < 3 {
					t.Fatalf("monitor failed, requests=%d", calls.Load())
				}
				cancel()
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("monitor leaked")
			}
		})
	}
}
