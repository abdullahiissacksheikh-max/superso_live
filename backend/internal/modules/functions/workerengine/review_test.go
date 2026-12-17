package workerengine_test

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
	"time"
)

// Reviewer fixtures verify SQL/authority/accounting only; no real runtime,
// signed qualification receipt, encrypted gateway, teardown or VMM is supplied.
type reviewMeter struct{ memory, cpu, duration int64 }

func (m reviewMeter) Verify(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (workerengine.Allocation, error) {
	return workerengine.Allocation{MemoryMiB: m.memory, CPUMillis: m.cpu, MaxDurationMS: m.duration}, nil
}
func TestReviewBuildRejectsMeteringOutsideFixedProfile(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	l, e := f.store.Claim(ctx, f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	f.store.Teardown = fixtureTeardown{}
	f.store.Metering = reviewMeter{memory: 1, cpu: 1000, duration: 300000}
	if _, e = f.store.Complete(ctx, f.peer, l.JobID, failed(l)); !errors.Is(e, workerengine.ErrUnavailable) {
		t.Fatal("unbound build allocation settled", e)
	}
	var held bool
	if e = f.db.QueryRow(`SELECT reserved_storage_bytes=105906176 AND NOT EXISTS(SELECT 1 FROM functions_usage_records) FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&held); e != nil || !held {
		t.Fatal("wrong allocation released budget", held, e)
	}
}
func reviewNonBuild(t *testing.T, pool string) (fixture, uuid.UUID) {
	t.Helper()
	f := setup(t)
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := f.db.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := f.db.Exec(q, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec(`UPDATE functions_jobs SET state='terminal' WHERE build_id=$1`, f.build)
	exec(`UPDATE functions_builds SET state='succeeded' WHERE id=$1`, f.build)
	exec(`UPDATE functions_reservations SET settled_at=clock_timestamp() WHERE build_id=$1`, f.build)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','review-artifact',repeat('a',64),2,'verified') RETURNING id`, f.project)
	var version uuid.UUID
	if pool == "readiness" {
		version = testutil.SignedVersion(t, f.db.DB, f.project, f.function, f.build, f.runtime, object, 1)
	} else {
		version = id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, f.project, f.function, f.build, f.runtime, object)
	}
	config := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}','{"mode":"authenticated","allowed_key_ids":[],"max_per_minute":60}',repeat('3',64)) RETURNING id`, f.project, f.function)
	var deployment uuid.UUID
	if pool == "readiness" {
		// Actual Prepare/signature verification is exercised with owned synthetic
		// signing keys and metadata; this is not host/artifact qualification.
		f.store.ReadinessKeys = map[string]ed25519.PublicKey{}
		f.store.ReadinessPolicyHash, _ = deployments.AdmissionPolicySHA256(2, 4)
		deployment = prepareSignedReadinessFixture(t, f, version, config)
	} else {
		deployment = id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',1) RETURNING id`, f.project, f.function, version, config)
	}
	if pool == "execution" {
		exec(`UPDATE functions_functions SET state='enabled',enabled=true,active_deployment_id=$2 WHERE id=$1`, f.function, deployment)
	}
	resource := deployment
	if pool == "execution" {
		resource = id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '30 seconds') RETURNING id`, f.project, f.function, deployment)
		id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at) SELECT $1,'development','execution',$2,id,'queued',clock_timestamp(),deadline_at FROM functions_executions WHERE id=$3 RETURNING id`, f.project, f.function, resource)
		exec(`INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at) SELECT $1,'development',id,'execution','{"schema":"superso.functions.execution-reservation/1","storage_bytes":1310720,"cpu_ms":15000,"memory_mib_ms":7680000,"max_attempts":1}',deadline_at FROM functions_executions WHERE id=$2`, f.project, resource)
		exec(`UPDATE functions_quotas SET queued=1,running=0,reserved_storage_bytes=1310720 WHERE project_id=$1`, f.project)
	} else {
		exec(`UPDATE functions_quotas SET queued=0,running=0,reserved_storage_bytes=0 WHERE project_id=$1`, f.project)
	}
	exec(`UPDATE functions_workers SET pool=$2 WHERE id=$1`, f.peer.ID, pool)
	f.peer.Pool = pool
	f.store.PoolSlots = map[string]int{pool: 2}
	f.store.Metering = reviewMeter{256, 500, 30000}
	f.store.Teardown = fixtureTeardown{}
	return f, resource
}
func TestReviewExecutionAndReadinessFailureSettlement(t *testing.T) {
	for _, pool := range []string{"execution", "readiness"} {
		t.Run(pool, func(t *testing.T) {
			f, resource := reviewNonBuild(t, pool)
			ctx := context.Background()
			req := request()
			req.Pool = pool
			l, e := f.store.Claim(ctx, f.peer, req)
			if e != nil || l == nil {
				t.Fatal("claim", e)
			}
			finish := failed(l)
			finish.Kind = pool
			for i := 0; i < 2; i++ {
				ack, e := f.store.Complete(ctx, f.peer, l.JobID, finish)
				if e != nil || !ack.Accepted {
					t.Fatal("finish/replay", e)
				}
			}
			var meters int
			var memory int64
			if e = f.db.QueryRow(`SELECT count(*),max(quantity) FILTER(WHERE meter='memory_mib_ms') FROM functions_usage_records WHERE lease_id=$1`, l.LeaseID).Scan(&meters, &memory); e != nil || meters != 4 || memory != 25600 {
				t.Fatal("physical meter accounting", meters, memory, e)
			}
			var valid bool
			if pool == "execution" {
				e = f.db.QueryRow(`SELECT e.state='failed' AND q.running=0 AND q.queued=0 AND q.reserved_storage_bytes=0 AND r.settled_at IS NOT NULL AND a.state='failed' FROM functions_executions e JOIN functions_quotas q ON q.project_id=e.project_id JOIN functions_reservations r ON r.execution_id=e.id JOIN functions_attempts a ON a.execution_id=e.id WHERE e.id=$1`, resource).Scan(&valid)
			} else {
				e = f.db.QueryRow(`SELECT state='failed' AND NOT EXISTS(SELECT 1 FROM functions_reservations WHERE project_id=$2 AND settled_at IS NULL) FROM functions_deployments WHERE id=$1`, resource, f.project).Scan(&valid)
			}
			if e != nil || !valid {
				t.Fatal("terminal/quota state", valid, e)
			}
		})
	}
}

type reviewSuccess struct{ invalid bool }

func (v reviewSuccess) Commit(ctx context.Context, tx *sql.Tx, _ workerengine.Peer, j workerengine.Job, _ workerengine.Lease, _ workerengine.Finish) (workerengine.SuccessAccounting, error) {
	if j.Kind == "readiness" {
		if v.invalid {
			id := uuid.New()
			return workerengine.SuccessAccounting{ResultObjectID: &id}, nil
		}
		return workerengine.SuccessAccounting{}, nil
	}
	id := uuid.New()
	if _, e := tx.ExecContext(ctx, `INSERT INTO functions_objects(id,project_id,environment,kind,storage_key,sha256,size_bytes,state,storage_charge_state,storage_charged_bytes) VALUES($1,$2,$3,'result','review-result',repeat('5',64),4,'verified','uncharged',0)`, id, j.ProjectID, j.Environment); e != nil {
		return workerengine.SuccessAccounting{}, e
	}
	if v.invalid {
		id = uuid.New()
	}
	return workerengine.SuccessAccounting{ResultObjectID: &id, StorageObjectIDs: []uuid.UUID{id}}, nil
}
func TestReviewNonBuildSuccessRequiresPersistedProofAndDoesNotActivate(t *testing.T) {
	for _, pool := range []string{"execution", "readiness"} {
		t.Run(pool, func(t *testing.T) {
			f, resource := reviewNonBuild(t, pool)
			ctx := context.Background()
			req := request()
			req.Pool = pool
			l, e := f.store.Claim(ctx, f.peer, req)
			if e != nil || l == nil {
				t.Fatal(e)
			}
			finish := failed(l)
			finish.Kind = pool
			finish.Outcome = "succeeded"
			finish.ErrorCode = ""
			if pool == "execution" {
				finish.Output = []byte("null")
			} else {
				yes := true
				finish.ProtocolValid = &yes
			}
			if _, e = f.store.Complete(ctx, f.peer, l.JobID, finish); !errors.Is(e, workerengine.ErrUnavailable) {
				t.Fatal("missing success proof accepted", e)
			}
			f.store.Successes = reviewSuccess{invalid: true}
			if _, e = f.store.Complete(ctx, f.peer, l.JobID, finish); !errors.Is(e, workerengine.ErrUnavailable) {
				t.Fatal("wrong persisted proof accepted", e)
			}
			var n int
			if e = f.db.QueryRow(`SELECT count(*) FROM functions_objects WHERE kind='result'`).Scan(&n); e != nil || n != 0 {
				t.Fatal("failed proof committed private result", n, e)
			}
			f.store.Successes = reviewSuccess{}
			ack, e := f.store.Complete(ctx, f.peer, l.JobID, finish)
			if e != nil || !ack.Accepted {
				t.Fatal("synthetic proof transaction", e)
			}
			var valid bool
			if pool == "execution" {
				e = f.db.QueryRow(`SELECT e.state='succeeded' AND e.result_object_id IS NOT NULL AND q.storage_bytes=4 AND q.reserved_storage_bytes=0 AND q.running=0 FROM functions_executions e JOIN functions_quotas q ON q.project_id=e.project_id WHERE e.id=$1`, resource).Scan(&valid)
			} else {
				e = f.db.QueryRow(`SELECT d.state='ready' AND f.active_deployment_id IS NULL FROM functions_deployments d JOIN functions_functions f ON f.id=d.function_id WHERE d.id=$1`, resource).Scan(&valid)
			}
			if e != nil || !valid {
				t.Fatal("success/readiness pointer accounting", valid, e)
			}
		})
	}
}
func TestReviewMissingHistoricalKeyRetainsExpiredPhysicalReservation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	l, e := f.store.Claim(ctx, f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	if _, e = f.db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '6 seconds' WHERE id=$1`, l.LeaseID); e != nil {
		t.Fatal(e)
	}
	f.store.Cipher, e = workerengine.NewAESReplayCipher("rotated-fixture-key", map[string][]byte{"rotated-fixture-key": make([]byte, 32)})
	if e != nil {
		t.Fatal(e)
	}
	out, e := f.store.RecoverExpired(ctx, fixtureRecovery{}, 10)
	if e != nil || out.Blocked != 1 || out.Settled != 0 {
		t.Fatal("missing historical custody did not block", out, e)
	}
	var held bool
	if e = f.db.QueryRow(`SELECT reserved_storage_bytes=105906176 AND NOT EXISTS(SELECT 1 FROM functions_usage_records) FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&held); e != nil || !held {
		t.Fatal("lost key released held resources", held, e)
	}
}

type reviewDelayedTeardown struct{}

func (reviewDelayedTeardown) Stop(ctx context.Context, _ workerengine.Peer, _ workerengine.Job, l workerengine.Lease) error {
	wait := time.Until(l.DeadlineAt) + 30*time.Millisecond
	if wait < 0 {
		wait = 0
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type reviewCountSuccess struct{ calls *int }

func (v reviewCountSuccess) Commit(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) (workerengine.SuccessAccounting, error) {
	*v.calls++
	return (fixtureSuccess{}).Commit(ctx, tx, p, j, l, f)
}
func TestReviewSuccessHookPastDeadlineRollsBackAllWrites(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if _, e := f.db.Exec(`WITH b AS(UPDATE functions_builds SET deadline_at=clock_timestamp()+interval '1 second' WHERE id=$1 RETURNING deadline_at),j AS(UPDATE functions_jobs SET deadline_at=b.deadline_at FROM b WHERE build_id=$1) UPDATE functions_reservations SET expires_at=b.deadline_at FROM b WHERE build_id=$1`, f.build); e != nil {
		t.Fatal(e)
	}
	l, e := f.store.Claim(ctx, f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	calls := 0
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = reviewDelayedTeardown{}
	f.store.Successes = reviewCountSuccess{&calls}
	finish := failed(l)
	finish.Outcome = "succeeded"
	finish.ErrorCode = ""
	artifact := uuid.New()
	finish.ArtifactID = &artifact
	ack, e := f.store.Complete(ctx, f.peer, l.JobID, finish)
	if !errors.Is(e, workerengine.ErrStale) || ack.Accepted || calls != 1 {
		t.Fatal("postdeadline hook accepted or did not exercise callback", ack, calls, e)
	}
	var held bool
	if e = f.db.QueryRow(`SELECT reserved_storage_bytes=105906176 AND storage_bytes=0 AND NOT EXISTS(SELECT 1 FROM functions_usage_records) AND NOT EXISTS(SELECT 1 FROM functions_versions) FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&held); e != nil || !held {
		t.Fatal("late proof committed result or billing", held, e)
	}
}

type reviewDenyProject struct{ project uuid.UUID }

func (reviewDenyProject) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (v reviewDenyProject) Job(_ context.Context, _ *sql.Tx, _ workerengine.Peer, j workerengine.Job) error {
	if j.ProjectID == v.project {
		return errors.New("synthetic revoked per-job authority")
	}
	return nil
}
func TestReviewIneligibleTenantCannotStarveQualifiedTenant(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := f.db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('workerengine-second','workerengine-second@example.invalid','fixture','Second') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Second','second') RETURNING id`, owner)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','second',$2,'draft') RETURNING id`, project, f.runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','second-source',repeat('3',64),2,'verified') RETURNING id`, project)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{"protocol":"superso.functions/1","runtime_id":"worker-fixture","entry_point":"handler.mjs","dependency_manifest":"package.json","lockfile":"package-lock.json"}','validated') RETURNING id`, project, function, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '5 minutes') RETURNING id`, project, function, source, f.runtime)
	id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT $1,'development','build',$2,id,'queued',clock_timestamp(),deadline_at FROM functions_builds WHERE id=$3 RETURNING id`, project, function, build)
	if _, e := f.db.Exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,reserved_storage_bytes,policy) VALUES($1,'development',1,2,100,1073741824,104857600,'{}')`, project); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(`INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) SELECT $1,'development',id,'build','{"schema":"superso.functions.build-reservation/1","artifact_storage_bytes":104857600,"build_slots":1,"charged_artifact_bytes":0}',deadline_at FROM functions_builds WHERE id=$2`, project, build); e != nil {
		t.Fatal(e)
	}
	pinBuildReservationFixture(t, f.db, build, "superso.functions.build-reservation/3")
	if _, e := f.db.Exec(`UPDATE functions_jobs SET created_at=clock_timestamp()-interval '1 minute' WHERE project_id=$1`, f.project); e != nil {
		t.Fatal(e)
	}
	f.store.Qualifications = reviewDenyProject{f.project}
	lease, e := f.store.Claim(ctx, f.peer, request())
	if e != nil || lease == nil || lease.ProjectID != project {
		t.Fatal("revoked earliest tenant starved qualified work", e)
	}
	var held bool
	if e = f.db.QueryRow(`SELECT reserved_storage_bytes=105906176 AND NOT EXISTS(SELECT 1 FROM functions_job_leases WHERE project_id=$1) FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&held); e != nil || !held {
		t.Fatal("skipping invalid work released or ran tenant resources", held, e)
	}
}

func reviewQueuedProject(t *testing.T, f fixture, suffix string) uuid.UUID {
	t.Helper()
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := f.db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES($1,$2,'fixture','Review') RETURNING id`, "review-"+suffix, "review-"+suffix+"@example.invalid")
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Review',$2) RETURNING id`, owner, "review-"+suffix)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','review',$2,'draft') RETURNING id`, project, f.runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source',$2,repeat('3',64),2,'verified') RETURNING id`, project, "review-source-"+suffix)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{"protocol":"superso.functions/1","runtime_id":"worker-fixture","entry_point":"handler.mjs","dependency_manifest":"package.json","lockfile":"package-lock.json"}','validated') RETURNING id`, project, function, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '5 minutes') RETURNING id`, project, function, source, f.runtime)
	id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT $1,'development','build',$2,id,'queued',clock_timestamp(),deadline_at FROM functions_builds WHERE id=$3 RETURNING id`, project, function, build)
	if _, e := f.db.Exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,reserved_storage_bytes,policy) VALUES($1,'development',1,2,100,1073741824,104857600,'{}')`, project); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(`INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) SELECT $1,'development',id,'build','{"schema":"superso.functions.build-reservation/1","artifact_storage_bytes":104857600,"build_slots":1,"charged_artifact_bytes":0}',deadline_at FROM functions_builds WHERE id=$2`, project, build); e != nil {
		t.Fatal(e)
	}
	pinBuildReservationFixture(t, f.db, build, "superso.functions.build-reservation/3")
	return project
}

type reviewOnlyProject struct{ project uuid.UUID }

func (reviewOnlyProject) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (v reviewOnlyProject) Job(_ context.Context, _ *sql.Tx, _ workerengine.Peer, j workerengine.Job) error {
	if j.ProjectID != v.project {
		return errors.New("synthetic ineligible tenant")
	}
	return nil
}
func TestReviewExpiredDeferralsCannotRecycleAheadOfUnexaminedTenant(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	for i := 1; i < 17; i++ {
		reviewQueuedProject(t, f, fmt.Sprintf("bad-%02d", i))
	}
	good := reviewQueuedProject(t, f, "good-last")
	f.store.Qualifications = reviewOnlyProject{good}
	for poll := 0; poll < 3; poll++ {
		lease, e := f.store.Claim(ctx, f.peer, request())
		if e != nil {
			t.Fatal("tenant denial escaped as pool failure", e)
		}
		if lease != nil {
			if lease.ProjectID != good {
				t.Fatal("invalid tenant claimed")
			}
			return
		}
		// Simulate a slow poll/restart after durable retry eligibility elapsed. Only
		// private fixture timestamps change; no live clock or shared data is altered.
		if _, e = f.db.Exec(`UPDATE functions_jobs SET available_at=available_at-interval '31 seconds',created_at=created_at-interval '31 seconds' WHERE state='queued'`); e != nil {
			t.Fatal(e)
		}
	}
	t.Fatal("expired earlier deferrals repeatedly recycled ahead of unexamined qualified tenant")
}
