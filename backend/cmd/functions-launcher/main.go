// functions-launcher serves one pre-approved worker identity on a local socket.
// It has no database, network, control credentials or guest input interpreter.
package main

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"superso.io/core/internal/modules/functions/hostworker"
	"syscall"
)

func main() {
	if len(os.Args) != 2 {
		os.Exit(64)
	}
	uid, e := strconv.ParseUint(os.Args[1], 10, 32)
	if e != nil || uid == 0 || uid == 4294967295 || strconv.FormatUint(uid, 10) != os.Args[1] {
		os.Exit(64)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if hostworker.ServeLauncher(ctx, uint32(uid)) != nil {
		os.Exit(78)
	}
}
