package hostworker

import (
	"context"
	"io"
	"testing"
	"time"
)

func TestPeerLossInterruptsSilentGuest(t *testing.T) {
	for _, mode := range []string{"disconnect", "half-close", "healthy"} {
		t.Run(mode, func(t *testing.T) {
			launcher, worker := localPair(t)
			guest, peer := localPair(t)
			defer peer.Close()
			ctx, release, e := watchPeer(context.Background(), launcher)
			if e != nil {
				t.Fatal(e)
			}
			defer release()
			if _, e = worker.Write([]byte{'C'}); e != nil {
				t.Fatal(e)
			}
			time.Sleep(75 * time.Millisecond)
			var cmd [1]byte
			if _, e = io.ReadFull(launcher, cmd[:]); e != nil || cmd[0] != 'C' || ctx.Err() != nil {
				t.Fatal("monitor interfered with control channel")
			}
			// Match the native connector's blocking CONNECT ack and cancellation path.
			if e = guest.SetDeadline(time.Now().Add(5 * time.Second)); e != nil {
				t.Fatal(e)
			}
			stop := context.AfterFunc(ctx, func() { guest.Close() })
			defer stop()
			result := make(chan error, 1)
			go func() { var b [1]byte; _, err := io.ReadFull(guest, b[:]); result <- err }()
			switch mode {
			case "healthy":
				_, e = peer.Write([]byte{1})
			case "disconnect":
				e = worker.Close()
			case "half-close":
				e = worker.CloseWrite()
			}
			if e != nil {
				t.Fatal(e)
			}
			select {
			case err := <-result:
				if (mode == "healthy") != (err == nil) || (mode == "healthy") != (ctx.Err() == nil) {
					t.Fatal("unexpected guest state", err)
				}
			case <-time.After(500 * time.Millisecond):
				t.Fatal("stalled guest")
			}
		})
	}
}
