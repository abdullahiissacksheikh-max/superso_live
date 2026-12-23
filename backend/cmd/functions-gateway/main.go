// Private Functions custody process. No application or migration startup.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"superso.io/core/internal/modules/functions/gatewayrpc"
	"syscall"
)

func main() {
	if len(os.Args) == 6 && os.Args[1] == "tick" {
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
		defer cancel()
		if err := tick(ctx, os.Args[2], os.Args[3], os.Args[4], os.Args[5]); err != nil {
			if err == errRetained {
				os.Exit(75)
			}
			os.Exit(78)
		}
		return
	}
	if len(os.Args) == 4 && (os.Args[1] == "reconcile" || os.Args[1] == "reconcile-staging" || os.Args[1] == "reconcile-production") {
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
		defer cancel()
		expected := "development"
		if os.Args[1] == "reconcile-staging" {
			expected = "staging"
		}
		if os.Args[1] == "reconcile-production" {
			expected = "production"
		}
		if err := reconcile(ctx, os.Args[2], os.Args[3], expected, ""); err != nil {
			if err == errRetained {
				os.Exit(75)
			}
			os.Exit(78)
		}
		return
	}
	if len(os.Args) != 3 || (os.Args[1] != "check" && os.Args[1] != "run") {
		fmt.Fprintln(os.Stderr, "usage: functions-gateway check|run /absolute/private/credential-directory OR reconcile|reconcile-staging|reconcile-production /absolute/private/profile approved-sha256 OR tick development|staging|production profile approval-file state-directory")
		os.Exit(64)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := gatewayrpc.Run(ctx, os.Args[2], os.Args[1] == "check"); err != nil {
		fmt.Fprintln(os.Stderr, "Functions custody unavailable or reconciliation required")
		os.Exit(78)
	}
}
