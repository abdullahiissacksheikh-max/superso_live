// Command index-worker runs the private physical-index DDL sidecar.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/database/repository"
)

func main() {
	if !run() {
		fmt.Fprintln(os.Stderr, "index worker configuration or service failure")
		os.Exit(1)
	}
}
func run() bool {
	var worker repository.IndexWorker
	path := flag.String("socket", "", "private Unix socket path")
	flag.IntVar(&worker.APIUID, "api-uid", -1, "expected API Unix user ID")
	flag.StringVar(&worker.OwnerRole, "owner-role", "", "expected NOLOGIN table owner")
	flag.StringVar(&worker.WorkerRole, "worker-role", "", "expected dedicated PostgreSQL role")
	flag.StringVar(&worker.APIRole, "api-role", "", "expected API PostgreSQL role")
	flag.Parse()
	dsn := os.Getenv("SUPERSO_INDEX_WORKER_DSN")
	if flag.NArg() != 0 || dsn == "" || worker.WorkerRole == "" || worker.APIRole == "" || worker.OwnerRole == "" {
		return false
	}
	for _, key := range []string{"DATABASE_URL", "MIGRATION_DATABASE_URL", "MEDIA_WORKER_DATABASE_URL", "MEDIA_TEST_DATABASE_URL"} {
		if _, present := os.LookupEnv(key); present {
			return false
		}
	}
	if worker.APIUID < 0 {
		return false
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.Connect(dsn)
	if err != nil {
		return false
	}
	defer db.Close()
	db.SetMaxIdleConns(0)
	worker.DB = db.DB
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	listener, err := worker.Listen(startup, *path)
	cancel()
	if err != nil {
		return false
	}
	return worker.Serve(ctx, listener) == nil
}
