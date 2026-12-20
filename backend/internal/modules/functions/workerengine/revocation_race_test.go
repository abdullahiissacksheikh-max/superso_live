package workerengine_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Exercise database serialization with two disposable tenant fixtures.
// Recovery evidence here comes from the test fixture, never a host receipt.
func TestRevocationDuringRestrictedHeartbeat(t *testing.T) {
	for _, action := range []string{"rollback", "commit"} {
		t.Run(action, func(t *testing.T) {
			f := setup(t)
			other := reviewQueuedProject(t, f, "op03")
			c := restrictedControl(t, f)
			c.SetMaxOpenConns(1)
			var heartbeatPID int
			if err := c.QueryRow("SELECT pg_backend_pid()").Scan(&heartbeatPID); err != nil {
				t.Fatal("heartbeat session")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			f.store.DB = c
			f.store.PoolSlots["build"] = 1
			f.store.Metering = fixtureMetering{}
			f.store.Teardown = fixtureTeardown{}
			second := workerengine.Peer{Pool: "build"}
			if e := f.db.QueryRow("INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('e',64),'{}') RETURNING id,certificate_fingerprint").Scan(&second.ID, &second.CertificateFingerprint); e != nil {
				t.Fatal("second peer")
			}
			registry := workerapi.SQLRegistry{DB: c}
			limiter := workerapi.SQLRequestLimiter{DB: c}
			admit := func(p workerengine.Peer, claim bool) {
				w, e := registry.Authenticate(ctx, p.CertificateFingerprint)
				if e != nil || w.ID != p.ID || w.Pool != p.Pool || limiter.Consume(ctx, w, claim) != nil {
					t.Fatal("admission")
				}
			}
			admit(f.peer, true)
			l, e := f.store.Claim(ctx, f.peer, request())
			if e != nil || l == nil {
				t.Fatal("initial claim")
			}
			if _, e = f.store.Assignment(ctx, second, l.JobID, proof(l)); !errors.Is(e, workerengine.ErrStale) {
				t.Fatal("cross-peer assignment")
			}
			admit(f.peer, false)
			var before time.Time
			if e = c.QueryRow("SELECT lease_expires_at FROM functions_job_leases WHERE id=$1 AND state='leased'", l.LeaseID).Scan(&before); e != nil {
				t.Fatal("lease not active")
			}
			tx, e := f.db.BeginTx(ctx, nil)
			if e != nil {
				t.Fatal("begin")
			}
			defer tx.Rollback()
			if _, e = tx.ExecContext(ctx, "UPDATE functions_workers SET state='revoked',revoked_at=clock_timestamp() WHERE id=$1", f.peer.ID); e != nil {
				t.Fatal("revoke")
			}
			done := make(chan error, 1)
			go func() {
				_, e := f.store.Heartbeat(ctx, f.peer, l.JobID, workerengine.HeartbeatRequest{Proof: proof(l), Phase: "running"})
				done <- e
			}()
			for {
				var blocked bool
				if e = tx.QueryRowContext(ctx, "SELECT pg_backend_pid() = ANY(pg_blocking_pids($1))", heartbeatPID).Scan(&blocked); e != nil {
					t.Fatal("observe")
				}
				if blocked {
					break
				}
				select {
				case <-done:
					t.Fatal("heartbeat did not block on revocation")
				case <-time.After(time.Millisecond):
				}
			}
			if action == "commit" {
				if tx.Commit() != nil {
					t.Fatal("commit")
				}
				if !errors.Is(<-done, workerengine.ErrDenied) {
					t.Fatal("revoked heartbeat")
				}
				if _, e = registry.Authenticate(ctx, f.peer.CertificateFingerprint); !errors.Is(e, workerapi.ErrUnauthorized) {
					t.Fatal("revoked registry")
				}
				if _, e = f.store.Assignment(ctx, f.peer, l.JobID, proof(l)); !errors.Is(e, workerengine.ErrDenied) {
					t.Fatal("revoked assignment")
				}
				var unchanged bool
				if e = c.QueryRow("SELECT j.state='leased' AND l.state='leased' AND j.lease_expires_at=$2 AND l.lease_expires_at=$2 FROM functions_job_leases l JOIN functions_jobs j ON l.job_id=j.id WHERE l.id=$1", l.LeaseID, before).Scan(&unchanged); e != nil || !unchanged {
					t.Fatal("denied heartbeat changed state")
				}
				if _, e = f.db.Exec("UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '6 seconds' WHERE id=$1", l.LeaseID); e != nil {
					t.Fatal("backdate")
				}
				if r, e := f.store.RecoverExpired(ctx, fixtureRecovery{deny: true}, 1); e != nil || r.Blocked != 1 || r.Settled != 0 {
					t.Fatal("unproved recovery")
				}
			} else {
				if tx.Rollback() != nil || <-done != nil {
					t.Fatal("rolled back heartbeat")
				}
				var running bool
				if c.QueryRow("SELECT state='running' AND lease_expires_at>$2 FROM functions_job_leases WHERE id=$1", l.LeaseID, before).Scan(&running) != nil || !running {
					t.Fatal("renewal")
				}
			}
			admit(second, true)
			if held, e := f.store.Claim(ctx, second, request()); e != nil || held != nil {
				t.Fatal("premature slot release")
			}
			if action == "commit" {
				if r, e := f.store.RecoverExpired(ctx, fixtureRecovery{}, 1); e != nil || r.Settled != 1 || r.Blocked != 0 {
					t.Fatal("recovery")
				}
				if r, e := f.store.RecoverExpired(ctx, fixtureRecovery{}, 1); e != nil || r.Settled != 0 || r.Blocked != 0 {
					t.Fatal("repeat recovery")
				}
			} else {
				if ack, e := f.store.Complete(ctx, f.peer, l.JobID, failed(l)); e != nil || !ack.Accepted {
					t.Fatal("completion")
				}
			}
			time.Sleep(1050 * time.Millisecond)
			admit(second, true)
			next, e := f.store.Claim(ctx, second, request())
			if e != nil || next == nil || next.JobID == l.JobID {
				t.Fatal("slot reuse")
			}
			var distinct int
			if e = c.QueryRow("SELECT count(DISTINCT project_id) FROM functions_jobs WHERE id IN ($1,$2) AND project_id IN ($3,$4)", next.JobID, l.JobID, f.project, other).Scan(&distinct); e != nil || distinct != 2 {
				t.Fatal("tenant distribution")
			}
			var charged bool
			if e = f.db.QueryRow("SELECT count(*)=4 AND count(DISTINCT meter)=4 FROM functions_usage_records WHERE lease_id=$1", l.LeaseID).Scan(&charged); e != nil || !charged {
				t.Fatal("usage")
			}
		})
	}
}
