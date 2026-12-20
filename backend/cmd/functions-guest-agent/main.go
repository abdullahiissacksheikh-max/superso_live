// functions-guest-agent only runs the fixed adapter installed on the guest image.
package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"superso.io/core/internal/modules/functions/guestbridge"
)

func exchange(args []string) error {
	if len(args) != 2 || args[1] != "/superso/adapter" {
		return errors.New("invalid guest arguments")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()
	return guestbridge.RunGuest(ctx)
}

// Exiting Linux global init panics even on status zero. RunGuest closes
// its listeners and streams on return. The guest must never accept another
// assignment. Only the host supervisor owns the VM deadline and teardown.
func finish(pid int, err error, park func()) int {
	if pid == 1 {
		if err != nil {
			_, _ = os.Stderr.WriteString("superso guest exchange failed\n")
		}
		for {
			park()
		}
	}
	if err != nil {
		return 78
	}
	return 0
}

func main() {
	os.Exit(finish(os.Getpid(), exchange(os.Args), func() { time.Sleep(time.Hour) }))
}
