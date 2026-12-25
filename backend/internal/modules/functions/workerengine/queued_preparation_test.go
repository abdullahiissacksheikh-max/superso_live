package workerengine_test

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"github.com/google/uuid"
	"os"
	"path/filepath"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/persistence"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
	"sync"
	"testing"
	"time"
)

func queueExpiry(t *testing.T, f fixture, resource uuid.UUID) (*sp.Authority, func()) {
	t.Helper()
	dir := t.TempDir()
	pub, key, _ := ed25519.GenerateKey(nil)
	deployment := uuid.New()
	a, e := sp.Open(dir, deployment, pub)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { a.Close() })
	issue := func() {
		t.Helper()
		var v w.PreparationExpiry
		if e := f.db.QueryRow(`SELECT project_id,function_id,coalesce(build_id,deployment_id),id,kind,environment,deadline_at FROM functions_jobs WHERE build_id=$1 OR deployment_id=$1`, resource).Scan(&v.ProjectID, &v.FunctionID, &v.ResourceID, &v.JobID, &v.Kind, &v.Environment, &v.Deadline); e != nil {
			t.Fatal(e)
		}
		v.Deadline = v.Deadline.UTC()
		raw, _ := json.Marshal(v)
		now := time.Now().Unix()
		st := sp.Statement{Deployment: deployment.String(), Purpose: "expire-preparation", Binding: artifact.Digest(raw), Issued: now, Expires: now + 60, Result: json.RawMessage("true")}
		msg, _ := json.Marshal(st)
		receipt, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(key, append([]byte(sp.Domain), msg...))})
		if os.WriteFile(filepath.Join(dir, st.Purpose+"-"+st.Binding+".json"), receipt, 0600) != nil {
			t.Fatal("receipt")
		}
	}
	return a, issue
}
func expireBuild(t *testing.T, f fixture) {
	t.Helper()
	for _, q := range []string{
		`UPDATE functions_builds SET deadline_at=clock_timestamp()-interval '1 second' WHERE id=$1`,
		`UPDATE functions_reservations r SET expires_at=b.deadline_at FROM functions_builds b WHERE r.build_id=b.id AND b.id=$1`,
		`UPDATE functions_jobs j SET deadline_at=b.deadline_at FROM functions_builds b WHERE j.build_id=b.id AND b.id=$1`,
	} {
		if _, e := f.db.Exec(q, f.build); e != nil {
			t.Fatal(e)
		}
	}
}
func TestPreparationBuildTimeoutSettlement(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	a, issue := queueExpiry(t, f, f.build)
	issue()
	check := func(want int) {
		t.Helper()
		out, e := f.store.TimeoutPreparations(ctx, a, 10)
		if e != nil || out.Settled != 0 || out.Blocked != want {
			t.Fatal(out, e)
		}
	}
	check(0)
	expireBuild(t, f)
	check(1) // wrong deadline
	issue()
	exec := func(q string) {
		t.Helper()
		if _, e := f.db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	exec("UPDATE functions_jobs SET generation=1")
	check(1)
	exec("UPDATE functions_jobs SET generation=0")
	exec("UPDATE functions_reservations SET charged_storage_bytes=1")
	check(1)
	exec("UPDATE functions_reservations SET charged_storage_bytes=0")
	exec("ALTER TABLE functions_audit RENAME TO unavailable_audit")
	if result, e := f.store.TimeoutPreparations(ctx, a, 10); e == nil || result.Settled != 0 {
		t.Fatal("missing audit should roll back")
	}
	exec("ALTER TABLE unavailable_audit RENAME TO functions_audit")
	var wg sync.WaitGroup
	settled := make(chan int, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, e := f.store.TimeoutPreparations(ctx, a, 10)
			if e != nil || r.Blocked != 0 {
				t.Error(e, r)
			}
			settled <- r.Settled
		}()
	}
	wg.Wait()
	close(settled)
	total := 0
	for n := range settled {
		total += n
	}
	if total != 1 {
		t.Fatalf("total %d", total)
	}
	check(0)
	var ok bool
	e := f.db.QueryRow(`SELECT b.state='timed_out' AND b.error_code='TIMEOUT' AND j.state='terminal' AND r.settled_at IS NOT NULL
 AND q.reserved_storage_bytes=0 AND NOT EXISTS(SELECT FROM functions_usage_records)
 AND (SELECT count(*) FROM functions_audit WHERE action='build.queue_timeout' AND resource_id=b.id)=1
 FROM functions_builds b JOIN functions_jobs j ON j.build_id=b.id JOIN functions_reservations r ON r.build_id=b.id
 JOIN functions_quotas q ON q.project_id=b.project_id WHERE b.id=$1`, f.build).Scan(&ok)
	if e != nil || !ok {
		t.Fatal("settlement", e)
	}
}
func TestPreparationRequiresNoPhysicalHistory(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	l, e := f.store.Claim(ctx, f.peer, request())
	if e != nil || l == nil {
		t.Fatal("claim", e)
	}
	expireBuild(t, f)
	if _, e = f.db.Exec(`UPDATE functions_jobs SET state='queued',generation=0,attempt_count=0,lease_id=NULL,worker_id=NULL,lease_expires_at=NULL`); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec("UPDATE functions_builds SET state='queued'"); e != nil {
		t.Fatal(e)
	}
	a, issue := queueExpiry(t, f, f.build)
	issue()
	result, e := f.store.TimeoutPreparations(ctx, a, 1)
	if e != nil || result.Blocked != 1 || result.Settled != 0 {
		t.Fatal("physical history lost", result, e)
	}
}
func TestPreparationReadinessDeadline(t *testing.T) {
	f, id := readinessSetupWithDeadline(t, 1)
	a, issue := queueExpiry(t, f, id)
	issue()
	var remaining float64
	if e := f.db.QueryRow("SELECT extract(epoch FROM deadline_at-clock_timestamp()) FROM functions_jobs WHERE deployment_id=$1", id).Scan(&remaining); e != nil || remaining > 2 {
		t.Fatal("deadline", remaining, e)
	}
	time.Sleep(time.Duration(remaining*float64(time.Second)) + 20*time.Millisecond)
	ctx := context.Background()
	keys := f.store.ReadinessKeys
	f.store.ReadinessKeys = nil
	if r, e := f.store.TimeoutPreparations(ctx, a, 1); e != nil || r.Blocked != 1 || r.Settled != 0 {
		t.Fatal("unsigned readiness", r, e)
	}
	f.store.ReadinessKeys = keys
	if r, e := f.store.TimeoutPreparations(ctx, a, 1); e != nil || r.Settled != 1 || r.Blocked != 0 {
		t.Fatal("probe timeout", r, e)
	}
	var ok bool
	e := f.db.QueryRow(`SELECT d.state='failed' AND d.error_code='TIMEOUT' AND j.state='terminal'
 AND NOT EXISTS(SELECT FROM functions_usage_records)
 AND (SELECT count(*) FROM functions_audit WHERE action='readiness.queue_timeout' AND resource_id=d.id)=1
 FROM functions_deployments d JOIN functions_jobs j ON j.deployment_id=d.id WHERE d.id=$1`, id).Scan(&ok)
	if e != nil || !ok {
		t.Fatal("readiness failure", e)
	}
}

func TestPreparationSweepRotatesBlockedHead(t *testing.T) {
	f := setup(t)
	f.store.PreparationCursor = &persistence.SweepCursor{}
	expireBuild(t, f)
	// A prior row has no verifiable reservation. It remains blocked but must
	// not prevent the next independently approved job from timing out.
	_, e := f.db.Exec(`WITH original AS (
 INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at)
 SELECT project_id,environment,function_id,source_id,runtime_id,'queued',deadline_at-interval '1 minute'
 FROM functions_builds WHERE id=$1 RETURNING *
 )
 INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at)
 SELECT project_id,environment,'build',function_id,id,'queued',deadline_at-interval '1 second',deadline_at FROM original`, f.build)
	if e != nil {
		t.Fatal(e)
	}
	a, issue := queueExpiry(t, f, f.build)
	issue()
	for i, want := range []w.RecoveryResult{{Blocked: 1}, {Settled: 1}, {Blocked: 1}} {
		r, e := f.store.TimeoutPreparations(context.Background(), a, 1)
		if e != nil || r != want {
			t.Fatalf("step %d result %+v: %v", i, r, e)
		}
	}
}

// The sweep must see production projects. Otherwise a stuck production build
// keeps its quota reservation forever.
func TestPreparationSweepSelectsProductionProjects(t *testing.T) {
	f := setup(t)
	expireBuild(t, f)
	a, _ := queueExpiry(t, f, f.build)
	if _, e := f.db.Exec(`DO $$ DECLARE r record; BEGIN
 SET LOCAL session_replication_role = replica;
 FOR r IN SELECT c.relname FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid AND a.attname='environment' AND NOT a.attisdropped
  WHERE c.relnamespace='public'::regnamespace AND c.relkind='r' AND c.relname LIKE 'functions\_%' LOOP
  EXECUTE format('UPDATE public.%I SET environment=$1 WHERE environment=$2', r.relname) USING 'production','development';
 END LOOP;
 UPDATE projects SET environment='production';
END $$`); e != nil {
		t.Fatal(e)
	}
	// Selected but unapproved, so it is counted as blocked rather than skipped.
	out, e := f.store.TimeoutPreparations(context.Background(), a, 10)
	if e != nil || out.Settled != 0 || out.Blocked != 1 {
		t.Fatal(out, e)
	}
}
