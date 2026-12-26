package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/nativeassembly"
	"superso.io/core/internal/modules/realtime/engine"
)

// A trusted deployment-specific composition must be compiled into the API.
// No configuration string may register executable authorities.
type functionsFactory func(context.Context, *sql.DB, string) (nativeassembly.Supervised, error)

func linkedFunctions(ctx context.Context, db *sql.DB, stage string) (nativeassembly.Supervised, error) {
	return nativeassembly.LoadProfile(ctx, db, stage, os.Getenv("FUNCTIONS_NATIVE_PROFILE_FILE"), os.Getenv("FUNCTIONS_NATIVE_PROFILE_SHA256"))
}

var errFunctionsUnavailable = errors.New("native Functions profile unavailable")

func functionsMode(mode string, control bool, factory functionsFactory) (bool, error) {
	switch mode {
	case "", "false":
		return false, nil
	case "true":
		if control && factory != nil {
			return true, nil
		}
	}
	return false, errFunctionsUnavailable
}

type accepting struct {
	net.Listener
	ready chan struct{}
	once  sync.Once
}

func (l *accepting) Accept() (net.Conn, error) {
	l.once.Do(func() { close(l.ready) })
	return l.Listener.Accept()
}

func privateControl(address string) bool {
	ip, err := netip.ParseAddrPort(address)
	return err == nil && ip.Port() != 0 && ip.Addr().Zone() == "" && (ip.Addr().IsPrivate() || ip.Addr().IsLoopback())
}

func runNativeFunctions(ctx context.Context, s nativeassembly.Supervised, db *sql.DB, cursors *cursor.Signer, hub *engine.Hub, owner, public fiber.Router, master string) (<-chan error, error) {
	owned := true
	defer func() {
		if owned {
			s.Close()
		}
	}()
	if !privateControl(s.Address) || s.Config.Services.DB != db || db == nil || cursors == nil || s.Receipts == nil {
		return nil, errFunctionsUnavailable
	}
	s.Config.Cursors = cursors
	listen, err := new(net.ListenConfig).Listen(ctx, "tcp", s.Address)
	if err != nil {
		return nil, errFunctionsUnavailable
	}
	l := &accepting{Listener: listen, ready: make(chan struct{})}
	jobs, err := s.Install(ctx, hub, owner, public, master)
	if err != nil {
		l.Close()
		return nil, errFunctionsUnavailable
	}
	owned = false
	done := make(chan error, 1)
	run, cancel := context.WithCancel(ctx)
	go func() {
		defer cancel()
		defer close(done)
		defer s.Close()
		done <- s.RunWithHTTP(run, jobs, l, func(batch nativeassembly.Batch, err error) {
			if err != nil || batch.Physical.Blocked > 0 {
				slog.Warn("Functions reconciliation incomplete", "physical_blocked", batch.Physical.Blocked, "queued_timed_out", batch.Queued.TimedOut)
			}
		})
	}()
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	select {
	case <-l.ready:
		return done, nil
	case <-done:
	case <-timer.C:
	case <-ctx.Done():
	}
	cancel()
	return nil, errFunctionsUnavailable
}

// ControlScope records the server observed by SQL. PgBouncer can report
// the same backend, so pin the configured client destination separately,
// before either --preflight or normal startup opens any connection.
func nativeStageEndpoint(raw, stage string) bool {
	user, path := "superso_stage_local", "/superso_staging"
	if stage == "production" {
		user, path = "superso_live", "/superso_production"
	}
	for _, key := range []string{"PGSERVICE", "PGSERVICEFILE", "PGHOST", "PGHOSTADDR", "PGPORT"} {
		if os.Getenv(key) != "" {
			return false
		}
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") ||
		u.Host != "127.0.0.1:5432" || u.User == nil || u.User.Username() != user ||
		u.EscapedPath() != path || u.Fragment != "" {
		return false
	}
	// No driver-specific service lookup, fallback hosts or query overrides.
	switch u.RawQuery {
	case "sslmode=disable", "sslmode=require", "sslmode=verify-ca", "sslmode=verify-full":
		return true
	}
	return false
}

func validateNativeProfile(stage, databaseURL string) error {
	if (stage == "staging" || stage == "production") && !nativeStageEndpoint(databaseURL, stage) {
		return errFunctionsUnavailable
	}
	workers, err := workerPolicy(stage, os.Getenv("SUPERSO_BACKGROUND_WORKERS"))
	if err != nil || !workers.Enabled("infrastructure") {
		return errFunctionsUnavailable
	}
	profile, err := nativeassembly.ReadProfile(os.Getenv("FUNCTIONS_NATIVE_PROFILE_FILE"), os.Getenv("FUNCTIONS_NATIVE_PROFILE_SHA256"), stage)
	if err != nil || !privateControl(profile.ControlAddress) || !privateControl(profile.GatewayAddress) {
		return errFunctionsUnavailable
	}
	return nil
}

func prepareNativeFunctions(on bool, db *sql.DB, stage string) (nativeassembly.Supervised, error) {
	if !on {
		return nativeassembly.Supervised{}, nil
	}
	setup, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	profile, err := linkedFunctions(setup, db, stage)
	if err != nil {
		return nativeassembly.Supervised{}, errFunctionsUnavailable
	}
	if profile.Authority.CheckWorkerControl(setup, db) != nil {
		profile.Close()
		return nativeassembly.Supervised{}, errFunctionsUnavailable
	}
	return profile, nil
}
