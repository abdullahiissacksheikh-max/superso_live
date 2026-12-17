// functions-guest-agent is an image-only entrypoint. It never accepts arbitrary
// executable paths or an insecure host transport fallback.
package main

import (
	"context"
	"os"
	"os/signal"
	"superso.io/core/internal/modules/functions/guestbridge"
	"syscall"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "/superso/adapter" {
		os.Exit(78)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()
	if guestbridge.RunGuest(ctx) != nil {
		os.Exit(78)
	}
}
