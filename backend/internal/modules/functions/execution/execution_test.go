package execution_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	apikeymigrations "superso.io/core/internal/modules/apikey/migrations"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/execution"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	"sync"
	"testing"
	"time"
)

// These trusted fixture hooks qualify static test metadata only. They do not
// prove actual JWT subjects, encrypted input, signed artifacts or real runtimes.
type fixtureAuthority struct {
	deny  bool
	delay time.Duration
}

func (a *fixtureAuthority) Authorize(_ context.Context, _ *sql.Tx, p execution.Principal, _ string) error {
	if a.deny || p.SubjectID == "unverified" {
		return errors.New("fixture subject denied")
	}
	return nil
}
func (a *fixtureAuthority) Qualify(_ context.Context, _ *sql.Tx, _ execution.Principal, d execution.DeploymentAuthority) error {
	if a.delay > 0 {
		time.Sleep(a.delay)
	}
	if a.deny || d.RuntimeKey != "execution-fixture" || d.Configuration.Limits.MemoryMiB != 256 || d.Configuration.Grants == nil || d.Configuration.Secrets == nil {
		return errors.New("fixture qualification denied")
	}
	return nil
}

type fixtureInputs struct{ deny bool }

func (i *fixtureInputs) VerifyInput(context.Context, *sql.Tx, execution.Principal, uuid.UUID) (execution.VerifiedInput, error) {
	if i.deny {
		return execution.VerifiedInput{}, errors.New("fixture custody unavailable")
	}
	return execution.VerifiedInput{RequestFingerprint: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", PlaintextBytes: 2}, nil
}

type fixture struct {
	db                                   *database.DB
	store                                execution.Store
	p                                    execution.Principal
	function, input, deployment, runtime uuid.UUID
	authority                            *fixtureAuthority
	inputs                               *fixtureInputs
}

func setup(t *testing.T) fixture {
	return setupWithFunctionMigrations(t, functionsmigrations.All)
}

func setupWithFunctionMigrations(t *testing.T, functions []coremigrations.Migration) fixture {
	t.Helper()
	db, _ := testutil.New(t)
	ctx := context.Background()
	for _, all := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, apikeymigrations.All, functions} {
		if e := coremigrations.NewRunner(db).Run(ctx, all); e != nil {
			t.Fatal(e)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('execution','execution@example.invalid','fixture','Fixture') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fixture','fixture') RETURNING id`, owner)
	key := id(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions) VALUES($1,'Fixture',$2,'fixture','fixture-hash','["write","functions:invoke","functions:read-execution"]') RETURNING id`, project, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('execution-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id`, project, runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','fixture-artifact',repeat('2',64),0,'verified') RETURNING id`, project)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, project, function, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',now()+interval '1 hour') RETURNING id`, project, function, source, runtime)
	version := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, project, function, build, runtime, object)
	config := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}','{"mode":"authenticated","allowed_key_ids":[],"max_per_minute":60}',repeat('3',64)) RETURNING id`, project, function)
	deployment := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',1) RETURNING id`, project, function, version, config)
	if _, e := db.Exec(`UPDATE functions_functions SET state='enabled',enabled=true,active_deployment_id=$2,generation=1 WHERE id=$1`, function, deployment); e != nil {
		t.Fatal(e)
	}
	input := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state,storage_charge_state,storage_charged_bytes) VALUES($1,'development','input','fixture-input',repeat('4',64),2,'verified','uncharged',0) RETURNING id`, project)
	if _, e := db.Exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy) VALUES($1,'development',1,2,100,1073741824,'{}')`, project); e != nil {
		t.Fatal(e)
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	ledger := accounting.Ledger{}
	scope := accounting.Scope{ProjectID: project, Environment: "development"}
	hold, e := ledger.ReserveDirect(ctx, tx, scope, 2)
	if e == nil {
		e = ledger.ChargeDirect(ctx, tx, hold, input)
	}
	if e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	// Explicit native zero-byte charge for SIMULATED artifact metadata only.
	if _, e := db.Exec(`UPDATE functions_objects SET storage_charge_state='uncharged',storage_charged_bytes=0 WHERE id=$1`, object); e != nil {
		t.Fatal(e)
	}
	artifactTx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	artifactLedger := accounting.Ledger{}
	artifactHold, e := artifactLedger.ReserveDirect(ctx, artifactTx, accounting.Scope{ProjectID: project, Environment: "development"}, 0)
	if e == nil {
		e = artifactLedger.ChargeDirect(ctx, artifactTx, artifactHold, object)
	}
	if e != nil {
		artifactTx.Rollback()
		t.Fatal(e)
	}
	if e = artifactTx.Commit(); e != nil {
		t.Fatal(e)
	}
	authority := &fixtureAuthority{}
	inputs := &fixtureInputs{}
	return fixture{db: db, p: execution.Principal{ProjectID: project, KeyID: key, Environment: "development", SubjectID: "alice"}, store: execution.Store{DB: db.DB, Authority: authority, Inputs: inputs}, function: function, input: input, deployment: deployment, runtime: runtime, authority: authority, inputs: inputs}
}
func (f fixture) request() execution.Admission {
	return execution.Admission{FunctionID: f.function, InputObjectID: f.input, IdempotencyKey: uuid.New(), Mode: "async"}
}
func TestDurableAdmissionConcurrentReplayAndActorIsolation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	req := f.request()
	var wg sync.WaitGroup
	results := make(chan execution.Accepted, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, e := f.store.Admit(ctx, f.p, req)
			if e != nil {
				t.Errorf("admit: %v", e)
				return
			}
			results <- out
		}()
	}
	wg.Wait()
	close(results)
	var executionID uuid.UUID
	for out := range results {
		if out.Kind != "accepted" || out.Execution.State != "queued" {
			t.Fatal("fabricated completed invocation")
		}
		if executionID == uuid.Nil {
			executionID = out.Execution.ID
		}
		if out.Execution.ID != executionID {
			t.Fatal("replay created duplicate")
		}
	}
	for _, table := range []string{"functions_executions", "functions_jobs", "functions_reservations", "functions_idempotency", "functions_audit"} {
		var count int
		query := `SELECT count(*) FROM ` + table
		if table == "functions_idempotency" {
			query += ` WHERE operation IN ('A01','M32')`
		}
		if e := f.db.QueryRow(query).Scan(&count); e != nil || count != 1 {
			t.Fatalf("%s count=%d err=%v", table, count, e)
		}
	}
	var queued int
	var reserved int64
	if e := f.db.QueryRow(`SELECT queued,reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&queued, &reserved); e != nil || queued != 1 || reserved != 1310720 {
		t.Fatalf("atomic reservation queued=%d storage=%d err=%v", queued, reserved, e)
	}
	altered := req
	altered.Mode = "sync"
	if _, e := f.store.Admit(ctx, f.p, altered); !errors.Is(e, execution.ErrConflict) {
		t.Fatalf("mode conflicting replay: %v", e)
	}
	other := f.p
	other.SubjectID = "bob"
	if _, e := f.store.Status(ctx, other, executionID); !errors.Is(e, execution.ErrNotFound) {
		t.Fatalf("cross subject status: %v", e)
	}
	if _, e := f.store.Cancel(ctx, other, executionID, uuid.New(), "fixture"); !errors.Is(e, execution.ErrNotFound) {
		t.Fatalf("cross subject cancel: %v", e)
	}
	got, e := f.store.Status(ctx, f.p, executionID)
	if e != nil || got.ID != executionID {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE api_keys SET permissions='["read","write"]' WHERE id=$1`, f.p.KeyID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Status(ctx, f.p, executionID); !errors.Is(e, execution.ErrDenied) {
		t.Fatalf("scope revocation status: %v", e)
	}
	if _, e = f.store.Admit(ctx, f.p, req); !errors.Is(e, execution.ErrDenied) {
		t.Fatalf("scope revocation replay: %v", e)
	}
}
func TestQueueQuotaCancellationAndReusedCapacity(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if _, e := f.db.Exec(`UPDATE functions_quotas SET max_queue=1 WHERE project_id=$1`, f.p.ProjectID); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	accepted, denied := 0, 0
	var admitted execution.Execution
	var principal execution.Principal
	for i := 0; i < 8; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := f.p
			p.SubjectID = fmt.Sprintf("subject-%d", i)
			out, e := f.store.Admit(ctx, p, f.request())
			mu.Lock()
			defer mu.Unlock()
			if e == nil {
				accepted++
				admitted = out.Execution
				principal = p
			} else if errors.Is(e, execution.ErrQuota) {
				denied++
			} else {
				t.Errorf("unexpected admission: %v", e)
			}
		}()
	}
	wg.Wait()
	if accepted != 1 || denied != 7 {
		t.Fatalf("capacity accepted=%d rejected=%d", accepted, denied)
	}
	key := uuid.New()
	out, e := f.store.Cancel(ctx, principal, admitted.ID, key, "fixture cancellation")
	if e != nil || out.State != "canceled" || !out.CancelRequested {
		t.Fatalf("queued cancellation %+v %v", out, e)
	}
	if _, e = f.store.Cancel(ctx, principal, admitted.ID, key, "fixture cancellation"); e != nil {
		t.Fatal(e)
	}
	var empty bool
	if e = f.db.QueryRow(`SELECT queued=0 AND reserved_storage_bytes=0 FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&empty); e != nil || !empty {
		t.Fatalf("unused reservation not released: %v", e)
	}
	if _, e = f.store.Admit(ctx, f.p, f.request()); e != nil {
		t.Fatalf("capacity was not reusable: %v", e)
	}
}
func TestAdmissionFailClosedAndRateBounds(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	noAuthority := f.store
	noAuthority.Authority = nil
	if _, e := noAuthority.Admit(ctx, f.p, f.request()); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatalf("missing authority: %v", e)
	}
	noInputs := f.store
	noInputs.Inputs = nil
	if _, e := noInputs.Admit(ctx, f.p, f.request()); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatalf("missing input custody: %v", e)
	}
	p := f.p
	p.SubjectID = ""
	if _, e := f.store.Admit(ctx, p, f.request()); !errors.Is(e, execution.ErrDenied) {
		t.Fatalf("key-only default policy: %v", e)
	}
	p = f.p
	p.SubjectID = "unverified"
	if _, e := f.store.Admit(ctx, p, f.request()); !errors.Is(e, execution.ErrDenied) {
		t.Fatalf("unverified subject: %v", e)
	}
	p = f.p
	p.ProjectID = uuid.New()
	if _, e := f.store.Admit(ctx, p, f.request()); !errors.Is(e, execution.ErrNotFound) {
		t.Fatalf("foreign project: %v", e)
	}
	if _, e := f.db.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.Admit(ctx, f.p, f.request()); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatalf("revoked runtime: %v", e)
	}
	if _, e := f.db.Exec(`UPDATE functions_runtimes SET status='qualified' WHERE id=$1`, f.runtime); e != nil {
		t.Fatal(e)
	}
	f.inputs.deny = true
	if _, e := f.store.Admit(ctx, f.p, f.request()); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatalf("unavailable input encryption: %v", e)
	}
	f.inputs.deny = false
	if _, e := f.db.Exec(`UPDATE functions_quotas SET max_storage_bytes=1048576 WHERE project_id=$1`, f.p.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.Admit(ctx, f.p, f.request()); !errors.Is(e, execution.ErrQuota) {
		t.Fatalf("worst-case storage: %v", e)
	}
	if _, e := f.db.Exec(`UPDATE functions_quotas SET max_storage_bytes=1073741824 WHERE project_id=$1`, f.p.ProjectID); e != nil {
		t.Fatal(e)
	}
	// Corrupt/high historical counters must fail closed without signed overflow.
	if _, e := f.db.Exec(`UPDATE functions_quotas SET storage_bytes=9223372036854775807,reserved_storage_bytes=9223372036854775807 WHERE project_id=$1`, f.p.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.Admit(ctx, f.p, f.request()); !errors.Is(e, execution.ErrQuota) {
		t.Fatalf("overflowing aggregate counters bypassed quota: %v", e)
	}
	if _, e := f.db.Exec(`UPDATE functions_quotas SET storage_bytes=2,reserved_storage_bytes=0 WHERE project_id=$1`, f.p.ProjectID); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 3; i++ {
		if _, e := f.store.Admit(ctx, f.p, f.request()); e != nil {
			t.Fatal(e)
		}
	}
	// Preserve immutable accepted execution timestamps. The rolling allowance
	// remains positive, but the fourth request exhausts the subject burst.
	if _, e := f.store.Admit(ctx, f.p, f.request()); !errors.Is(e, execution.ErrRate) {
		t.Fatalf("subject burst: %v", e)
	}
	var count int
	if e := f.db.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&count); e != nil || count != 3 {
		t.Fatalf("denials committed executions count=%d err=%v", count, e)
	}
	// Advance only the fixture's persisted refill timestamp, never a live clock.
	if _, e := f.db.Exec(`UPDATE functions_idempotency SET response_metadata=jsonb_set(response_metadata,'{updated_at}',to_jsonb(clock_timestamp()-interval '7 seconds')) WHERE operation='internal_rate_bucket'`); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.Admit(ctx, f.p, f.request()); e != nil {
		t.Fatalf("durable subject refill: %v", e)
	}
}

type fixtureRecovery struct{}

func (fixtureRecovery) AuthorizeRecovery(context.Context, *sql.Tx, uuid.UUID) error { return nil }
func TestExpiredUnstartedQueueRecoveryAndCancellationRace(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	out, e := f.store.Admit(ctx, f.p, f.request())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`WITH e AS (UPDATE functions_executions SET deadline_at=clock_timestamp()-interval '1 second' WHERE id=$1 RETURNING deadline_at), j AS (UPDATE functions_jobs SET deadline_at=e.deadline_at FROM e WHERE execution_id=$1) UPDATE functions_reservations SET expires_at=e.deadline_at FROM e WHERE execution_id=$1`, out.Execution.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.TimeoutUnstarted(ctx, nil, 10); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatalf("missing recovery qualifier: %v", e)
	}
	// Recovery and explicit cancel serialize on the same project/execution. Only
	// one terminal path can settle the reservation, regardless of the winner.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if _, err := f.store.TimeoutUnstarted(ctx, fixtureRecovery{}, 10); err != nil {
			t.Errorf("recovery: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		if _, err := f.store.Cancel(ctx, f.p, out.Execution.ID, uuid.New(), "fixture race"); err != nil {
			t.Errorf("cancel: %v", err)
		}
	}()
	wg.Wait()
	status, e := f.store.Status(ctx, f.p, out.Execution.ID)
	if e != nil || status.State != "timed_out" && status.State != "canceled" {
		t.Fatalf("terminal race state=%s err=%v", status.State, e)
	}
	var released bool
	if e = f.db.QueryRow(`SELECT queued=0 AND reserved_storage_bytes=0 FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&released); e != nil || !released {
		t.Fatalf("reservation race settlement: %v", e)
	}
	again, e := f.store.TimeoutUnstarted(ctx, fixtureRecovery{}, 10)
	if e != nil || again.TimedOut != 0 {
		t.Fatalf("replayed recovery %+v %v", again, e)
	}
}

func TestCancellationNeverSettlesPreviouslyAssignedWorkAsZeroUsage(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	out, e := f.store.Admit(ctx, f.p, f.request())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_jobs SET generation=1 WHERE execution_id=$1`, out.Execution.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Cancel(ctx, f.p, out.Execution.ID, uuid.New(), "fixture"); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatalf("nonpristine physical job zero-settled: %v", e)
	}
	if _, e = f.db.Exec(`UPDATE functions_executions SET state='retry_wait',attempt_count=1 WHERE id=$1`, out.Execution.ID); e != nil {
		t.Fatal(e)
	}
	status, e := f.store.Cancel(ctx, f.p, out.Execution.ID, uuid.New(), "fixture")
	if e != nil || status.State != "retry_wait" || !status.CancelRequested {
		t.Fatalf("retried cancellation should request only: %+v %v", status, e)
	}
	var held bool
	if e = f.db.QueryRow(`SELECT queued=1 AND reserved_storage_bytes=1310720 FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&held); e != nil || !held {
		t.Fatalf("uncertain work reservation prematurely released: %v", e)
	}
}

func TestServerInvocationRequiresCurrentTrustedKeyAndExplicitAllowlist(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	server := f.p
	server.SubjectID = ""
	policy := fmt.Sprintf(`{"mode":"server","allowed_key_ids":[%q],"max_per_minute":60}`, server.KeyID.String())
	if _, e := f.db.Exec(`UPDATE functions_configurations SET invocation_policy=$2 WHERE id=(SELECT configuration_id FROM functions_deployments WHERE id=$1)`, f.deployment, policy); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.Admit(ctx, server, f.request()); !errors.Is(e, execution.ErrDenied) {
		t.Fatalf("ordinary key-only invocation: %v", e)
	}
	if _, e := f.db.Exec(`UPDATE api_keys SET trusted_server=true WHERE id=$1`, server.KeyID); e != nil {
		t.Fatal(e)
	}
	out, e := f.store.Admit(ctx, server, f.request())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Admit(ctx, f.p, f.request()); !errors.Is(e, execution.ErrDenied) {
		t.Fatalf("server policy accepted subject impersonation: %v", e)
	}
	if _, e = f.db.Exec(`UPDATE api_keys SET trusted_server=false WHERE id=$1`, server.KeyID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Status(ctx, server, out.Execution.ID); !errors.Is(e, execution.ErrDenied) {
		t.Fatalf("untrusted key-only status: %v", e)
	}
}

func TestQualificationDelayCannotCommitExpiredOrPhantomAcceptance(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.authority.delay = 1200 * time.Millisecond
	if _, e := f.db.Exec(`UPDATE functions_configurations SET limits=jsonb_set(limits,'{deadline_seconds}','1')`); e != nil {
		t.Fatal(e)
	}
	out, e := f.store.Admit(ctx, f.p, f.request())
	if !errors.Is(e, execution.ErrUnavailable) || out.Kind != "" || out.Execution.ID != uuid.Nil {
		t.Fatalf("expired admission produced handle kind=%q id=%s err=%v", out.Kind, out.Execution.ID, e)
	}
	var count int
	if e = f.db.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&count); e != nil || count != 0 {
		t.Fatalf("expired admission committed count=%d err=%v", count, e)
	}
	var reserved int64
	if e = f.db.QueryRow(`SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&reserved); e != nil || reserved != 0 {
		t.Fatalf("expired admission reserved bytes=%d err=%v", reserved, e)
	}
}

func TestQuotaBudgetIsProjectWideAcrossHistoricalEnvironmentStamp(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	// Quota environment is a historical label; its one-project uniqueness and
	// balances survive legitimate relabel. Every invoked resource still matches
	// the project's current development environment in this fixture.
	if _, e := f.db.Exec(`UPDATE functions_quotas SET environment='production',max_queue=1 WHERE project_id=$1`, f.p.ProjectID); e != nil {
		t.Fatal(e)
	}
	out, e := f.store.Admit(ctx, f.p, f.request())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Admit(ctx, f.p, f.request()); !errors.Is(e, execution.ErrQuota) {
		t.Fatalf("historical quota stamp bypass: %v", e)
	}
	if _, e = f.store.Cancel(ctx, f.p, out.Execution.ID, uuid.New(), "fixture"); e != nil {
		t.Fatal(e)
	}
	var released bool
	if e = f.db.QueryRow(`SELECT queued=0 AND reserved_storage_bytes=0 FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&released); e != nil || !released {
		t.Fatalf("cross-label aggregate settlement: %v", e)
	}
}

func TestGenericPhysicalHistoryAlsoPreventsZeroUsageSettlement(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	out, e := f.store.Admit(ctx, f.p, f.request())
	if e != nil {
		t.Fatal(e)
	}
	var worker uuid.UUID
	if e = f.db.QueryRow(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('readiness',repeat('f',64),'{}') RETURNING id`).Scan(&worker); e != nil {
		t.Fatal(e)
	}
	// The generic schema can retain a malformed nonexecution-kind physical lease
	// on this job with no execution_id. Its existence still precludes zero usage.
	if _, e = f.db.Exec(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) SELECT project_id,environment,id,$2,1,'readiness',$3,repeat('0',64),clock_timestamp()+interval '15 seconds',clock_timestamp(),'failed' FROM functions_jobs WHERE execution_id=$1`, out.Execution.ID, worker, uuid.New()); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Cancel(ctx, f.p, out.Execution.ID, uuid.New(), "fixture"); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatalf("generic physical history incorrectly zero settled: %v", e)
	}
	if _, e = f.db.Exec(`UPDATE functions_executions SET deadline_at=clock_timestamp()-interval '1 second' WHERE id=$1`, out.Execution.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.TimeoutUnstarted(ctx, fixtureRecovery{}, 10); !errors.Is(e, execution.ErrUnavailable) {
		t.Fatalf("generic physical history incorrectly recovered as unstarted: %v", e)
	}
	var held bool
	if e = f.db.QueryRow(`SELECT queued=1 AND reserved_storage_bytes=1310720 FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&held); e != nil || !held {
		t.Fatalf("unknown physical history released quota: %v", e)
	}
}
