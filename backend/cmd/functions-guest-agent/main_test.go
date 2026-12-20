package main

import (
	"runtime"
	"testing"
	"time"
)

func TestGuestInitWaitsForHostAfterExchange(t *testing.T) {
	invalid := exchange([]string{"guest", "unapproved"})
	if invalid == nil {
		t.Fatal("invalid arguments accepted")
	}
	for _, err := range []error{nil, invalid} {
		done := make(chan struct{})
		waits := 0
		go func() {
			defer close(done)
			finish(1, err, func() {
				waits++
				if waits == 2 {
					runtime.Goexit()
				}
			})
			t.Error("PID 1 returned")
		}()
		select {
		case <-done:
			if waits != 2 {
				t.Fatal("did not stay parked")
			}
		case <-time.After(time.Second):
			t.Fatal("park timeout")
		}
		rc := finish(2, err, func() { t.Fatal("not init") })
		if err != nil && rc != 78 || err == nil && rc != 0 {
			t.Fatal("unexpected non-init status")
		}
	}
}
