package workerengine_test

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerrate"
)

// Disposable database only. This covers the failed build path, not full
// operational permissions. Row locks require UPDATE on at least one column.
// Usage and analytics upserts run inside settlement triggers.
// Assignment hashes encrypted secret rows. Do not install this fixture as a live grant policy.
const failedBuildGrants = `
CREATE ROLE private_control LOGIN NOSUPERUSER NOINHERIT NOCREATEDB NOCREATEROLE NOBYPASSRLS;
GRANT USAGE ON SCHEMA public TO private_control;
GRANT SELECT(id,status) ON admins TO private_control;
GRANT SELECT,INSERT,UPDATE(project_id,environment,function_id,occurred_at,quantity,pool,outcome) ON functions_analytics_events TO private_control;
GRANT SELECT,INSERT,UPDATE(quantity,updated_at) ON functions_usage_daily TO private_control;
GRANT SELECT(id,created_at,updated_at,pool,certificate_fingerprint,capabilities,last_heartbeat_at,revoked_at,state,request_rate_timestamps,last_claim_admitted_at) ON functions_workers TO private_control;
GRANT SELECT ON projects,functions_runtimes,functions_attempts,functions_builds,functions_configurations,functions_deployments,functions_executions,functions_functions,functions_grants,functions_job_leases,functions_jobs,functions_objects,functions_operations,functions_quotas,functions_reservations,functions_secret_refs,functions_secret_versions,functions_secrets,functions_sources,functions_versions,functions_audit,functions_idempotency TO private_control;
GRANT UPDATE(last_heartbeat_at,updated_at,last_claim_admitted_at,request_rate_timestamps) ON functions_workers TO private_control;
GRANT UPDATE(updated_at) ON projects,functions_functions,functions_runtimes,functions_sources,functions_objects TO private_control;
GRANT UPDATE(state,generation,worker_id,lease_id,attempt_id,lease_expires_at,attempt_count,updated_at) ON functions_jobs TO private_control;
GRANT UPDATE(state,lease_expires_at,claim_reply_sealed,claim_reply_key_id,claim_reply_expires_at,
 finished_at,duration_ms,cold_start_ms,cpu_ms,peak_memory_bytes,memory_mib_ms,logs_closed_at,
 logs_incomplete,updated_at,usage_rollup_meters) ON functions_job_leases TO private_control;
GRANT UPDATE(state,error_code,logs_incomplete,updated_at) ON functions_builds TO private_control;
GRANT UPDATE(settled_at,updated_at) ON functions_reservations TO private_control;
GRANT UPDATE(running,queued,reserved_storage_bytes,updated_at) ON functions_quotas TO private_control;
GRANT INSERT ON functions_job_leases,functions_audit,functions_usage_records,functions_idempotency TO private_control;
`

func restrictedControl(t *testing.T, f fixture) *sql.DB {
	t.Helper()
	if _, err := f.db.Exec(failedBuildGrants); err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(f.socket) {
		t.Fatal("expected a private Unix socket directory")
	}
	u := url.Values{"host": {f.socket}, "port": {"5432"}, "user": {"private_control"}, "sslmode": {"disable"}}
	c, e := sql.Open("pgx",
		"postgresql:///postgres?"+u.Encode())
	if e != nil {
		t.Fatal("pgx")
	}
	t.Cleanup(func() { c.Close() })
	var user string
	if c.QueryRow("select current_user").Scan(&user) != nil || user != "private_control" {
		t.Fatal("session")
	}
	for _, s := range []string{"CREATE TABLE public.probe(i integer)",
		"SELECT password_hash FROM admins",
		"UPDATE functions_workers SET revoked_at=NULL WHERE false",
		"UPDATE functions_workers SET capabilities=NULL WHERE false",
		"UPDATE functions_workers SET state='active' WHERE false",
		"UPDATE functions_workers SET certificate_fingerprint=NULL WHERE false",
		"DELETE FROM functions_workers WHERE false",
		"UPDATE functions_quotas SET max_concurrency=1 WHERE false",
		"UPDATE functions_jobs SET project_id=NULL WHERE false",
		"UPDATE projects SET environment=NULL WHERE false",
	} {
		var pg *pgconn.PgError
		if _, err := c.Exec(s); !errors.As(err, &pg) || pg.Code != "42501" {
			t.Fatal("unexpected permission", s)
		}
	}
	return c
}

func TestRestrictedBuildControlSettlement(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	c := restrictedControl(t, f)
	registry := workerapi.SQLRegistry{DB: c}
	for _, change := range []string{"state='draining'", "state='active',revoked_at=clock_timestamp()", "state='revoked'"} {
		if _, err := f.db.Exec("UPDATE functions_workers SET "+change+" WHERE id=$1", f.peer.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := registry.Authenticate(ctx, f.peer.CertificateFingerprint); !errors.Is(err, workerapi.ErrUnauthorized) {
			t.Fatal("inactive peer", err)
		}
		var untouched bool
		if err := c.QueryRow("SELECT last_heartbeat_at IS NULL FROM functions_workers WHERE id=$1", f.peer.ID).Scan(&untouched); err != nil || !untouched {
			t.Fatal("inactive heartbeat", err)
		}
	}
	if _, err := f.db.Exec("UPDATE functions_workers SET state='active',revoked_at=NULL WHERE id=$1", f.peer.ID); err != nil {
		t.Fatal(err)
	}

	w, err := registry.Authenticate(ctx, f.peer.CertificateFingerprint)
	if err != nil || w.ID != f.peer.ID || w.Pool != f.peer.Pool || w.CertificateFingerprint != f.peer.CertificateFingerprint {
		t.Fatal("restricted active peer authentication", err)
	}
	limiter := workerapi.SQLRequestLimiter{DB: c}
	if err := limiter.Consume(ctx, w, true); err != nil {
		t.Fatal("restricted claim admission", err)
	}
	wrongPool := w
	wrongPool.Pool = "execution"
	if err := limiter.Consume(ctx, wrongPool, false); !errors.Is(err, workerrate.ErrUnauthorized) {
		t.Fatal("wrong-pool accounting", err)
	}
	if err := limiter.Consume(ctx, w, false); err != nil {
		t.Fatal("restricted non-claim request", err)
	}
	var counted bool
	if err := c.QueryRow("SELECT cardinality(request_rate_timestamps)=2 AND last_claim_admitted_at=request_rate_timestamps[1] FROM functions_workers WHERE id=$1", w.ID).Scan(&counted); err != nil || !counted {
		t.Fatal("incorrect durable accounting", err)
	}
	var fresh bool
	if err := c.QueryRow("SELECT last_heartbeat_at IS NOT NULL FROM functions_workers WHERE id=$1", f.peer.ID).Scan(&fresh); err != nil || !fresh {
		t.Fatal("missing heartbeat", err)
	}
	f.store.DB = c
	req := request()
	l, e := f.store.Claim(ctx, f.peer, req)
	if e != nil || l == nil {
		t.Fatal("claim", e)
	}
	if _, e = f.store.Heartbeat(ctx, f.peer, l.JobID, workerengine.HeartbeatRequest{Proof: proof(l), Phase: "running"}); e != nil {
		t.Fatal("beat", e)
	}
	again, err := f.store.Claim(ctx, f.peer, req)
	if err != nil || again == nil || again.LeaseID != l.LeaseID || again.LeaseToken != l.LeaseToken {
		t.Fatal("replay changed lease")
	}
	if _, err := f.store.Assignment(ctx, f.peer, l.JobID, proof(l)); err != nil {
		t.Fatal("assignment", err)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	end := failed(l)
	for i := 0; i < 2; i++ {
		ack, e := f.store.Complete(ctx, f.peer, l.JobID, end)
		if e != nil || !ack.Accepted {
			t.Fatal("settle", e)
		}
	}
	var settled bool
	if err := f.db.QueryRow(`SELECT q.running=0 AND q.queued=0 AND q.reserved_storage_bytes=0 AND q.storage_bytes=0 AND r.settled_at IS NOT NULL
 AND b.state='failed' AND l.state='failed' AND j.state='terminal' AND l.memory_mib_ms=102400
 AND l.claim_reply_sealed IS NULL AND l.claim_reply_key_id IS NULL
 AND (SELECT count(*) FROM functions_job_leases WHERE job_id=j.id)=1
 AND (SELECT count(*)=4 AND count(DISTINCT meter)=4 AND bool_and(
      (meter,quantity) IN (('duration_ms',100),('cold_start_ms',10),('cpu_ms',25),('memory_mib_ms',102400)))
      FROM functions_usage_records WHERE lease_id=l.id)
 AND (SELECT count(*)=3 AND count(DISTINCT kind)=3 AND bool_and(
      (kind,quantity) IN (('duration_ms',100),('cpu_ms',25),('memory_mib_ms',102400)))
      FROM functions_analytics_events WHERE source_id=l.id
      AND kind IN ('duration_ms','cpu_ms','memory_mib_ms'))
 FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id
 JOIN functions_builds b ON b.id=r.build_id JOIN functions_jobs j ON j.build_id=b.id
 JOIN functions_job_leases l ON l.id=j.lease_id WHERE b.id=$1`, f.build).Scan(&settled); err != nil || !settled {
		t.Fatal("settlement or replay accounting mismatch")
	}
}

// Exercise the database admission boundary only. Host qualification and
// assignment signing are fixture dependencies, not operational evidence.
func TestRestrictedSingleBuildSlot(t *testing.T) {
	f := setup(t)
	other := reviewQueuedProject(t, f, "slot-two")
	c := restrictedControl(t, f)
	ctx := context.Background()
	f.store.DB = c
	f.store.PoolSlots["build"] = 1
	second := workerengine.Peer{Pool: "build"}
	if err := f.db.QueryRow("INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('e',64),'{}') RETURNING id,certificate_fingerprint").Scan(&second.ID, &second.CertificateFingerprint); err != nil {
		t.Fatal(err)
	}
	type result struct {
		peer  workerengine.Peer
		lease *workerengine.Lease
		err   error
	}
	start := make(chan struct{})
	out := make(chan result, 2)
	for _, peer := range []workerengine.Peer{f.peer, second} {
		go func(p workerengine.Peer) {
			<-start
			l, e := f.store.Claim(ctx, p, request())
			out <- result{p, l, e}
		}(peer)
	}
	close(start)
	win, wait := <-out, <-out
	if win.lease == nil {
		win, wait = wait, win
	}
	if win.err != nil || wait.err != nil || win.lease == nil || wait.lease != nil {
		t.Fatal("expected one admitted worker", win.err, wait.err)
	}
	var running int
	if err := c.QueryRow("SELECT count(*) FROM functions_job_leases WHERE kind='build' AND state IN ('leased','running')").Scan(&running); err != nil || running != 1 {
		t.Fatal("lease cap", running, err)
	}
	if _, err := f.store.Assignment(ctx, win.peer, win.lease.JobID, proof(win.lease)); err != nil {
		t.Fatal("winning worker assignment", err)
	}
	if _, err := f.store.Assignment(ctx, wait.peer, win.lease.JobID, proof(win.lease)); !errors.Is(err, workerengine.ErrStale) {
		t.Fatal("expected stale assignment for other worker", err)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	ack, err := f.store.Complete(ctx, win.peer, win.lease.JobID, failed(win.lease))
	if err != nil || !ack.Accepted {
		t.Fatal("slot release", err)
	}
	next, err := f.store.Claim(ctx, wait.peer, request())
	if err != nil || next == nil || next.JobID == win.lease.JobID {
		t.Fatal("slot reuse", err)
	}
	// Exercise schema drift only after completing the original assignment.
	if _, err := f.db.Exec("ALTER TABLE functions_workers ADD COLUMN future_private text"); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"SELECT future_private FROM functions_workers", "SELECT to_jsonb(w) FROM functions_workers w"} {
		var pg *pgconn.PgError
		if _, e := c.Exec(query); !errors.As(e, &pg) || pg.Code != "42501" {
			t.Fatal("worker column expansion did not fail closed", e)
		}
	}
	var distinct int
	if err := c.QueryRow("SELECT count(DISTINCT project_id) FROM functions_jobs WHERE id IN ($1,$2) AND project_id IN ($3,$4)", next.JobID, win.lease.JobID, f.project, other).Scan(&distinct); err != nil || distinct != 2 {
		t.Fatal("tenant distribution", err)
	}
}
