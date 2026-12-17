// functions-guest-builder is an image-only fixed offline builder. Never launch
// with tenant source on a workstation/API/worker host; RunGuest selfguards.
package main

import (
	"context"
	"os"
	"os/signal"
	"superso.io/core/internal/modules/functions/guestbuild"
	"syscall"
)

func main() {
	if len(os.Args) != 1 {
		os.Exit(78)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	if guestbuild.RunGuest(ctx) != nil {
		os.Exit(78)
	}
}
