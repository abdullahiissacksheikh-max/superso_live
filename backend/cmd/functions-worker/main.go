// functions-worker runs a single qualified pool slot. No migrations or dotenv.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"superso.io/core/internal/modules/functions/hostworker"
	"syscall"
)

func main() {
	if len(os.Args) != 3 || (os.Args[1] != "check" && os.Args[1] != "run") {
		fmt.Fprintln(os.Stderr, "usage: functions-worker check|run /absolute/private/credential-directory")
		os.Exit(64)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := hostworker.Run(ctx, os.Args[2], os.Args[1] == "check"); err != nil {
		fmt.Fprintln(os.Stderr, "Functions pool unavailable or reconciliation required")
		os.Exit(78)
	}
}
