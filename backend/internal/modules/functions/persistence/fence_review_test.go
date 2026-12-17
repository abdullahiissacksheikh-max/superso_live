package persistence

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"github.com/google/uuid"
	"strings"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	"testing"
	"time"
)

func TestReviewFenceCommittedDuringProjectLockWaitPreventsCallbackAndMutation(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fn.All...)
	if e := core.NewRunner(db).Run(ctx, all); e != nil {
		t.Fatal(e)
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	owner := id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('fence-review@example.invalid','fixture','Fence','fence-review') RETURNING id`)
	pid := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fence review','fence-review') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('fence-review','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	fid := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fence-review',$2,'draft') RETURNING id`, pid, runtime)
	sourceObject := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','synthetic-fence-source',repeat('2',64),1,'verified') RETURNING id`, pid)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, pid, fid, sourceObject)
	built := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '5 minutes') RETURNING id`, pid, fid, source, runtime)
	artifact := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','synthetic-fence-artifact',repeat('3',64),1,'verified') RETURNING id`, pid)
	version := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, pid, fid, built, runtime, artifact)
	config := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('4',64)) RETURNING id`, pid, fid)
	deployment := func(expected int64) uuid.UUID {
		return id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,expected_generation) VALUES($1,'development',$2,$3,$4,'ready',$5) RETURNING id`, pid, fid, version, config, expected)
	}
	scope := Scope{ProjectID: pid, OwnerID: owner, Environment: "development"}
	// Fixture hook authorizes this fixed metadata graph only, not a real artifact,
	// worker readiness or runtime. It makes the normal activation seam reachable.
	store := NewWithActivationValidator(db.DB, func(context.Context, *sql.Tx, Scope, uuid.UUID, uuid.UUID) (bool, error) { return false, nil })
	if e := store.projectTransaction(ctx, Scope{}, nil); !errors.Is(e, ErrProjectUnavailable) {
		t.Fatal("nil callback did not fail before identity/DB lookup", e)
	}
	if e := store.WithLease(ctx, LeaseIdentity{}, nil, nil); !errors.Is(e, ErrProjectUnavailable) {
		t.Fatal("nil lease callback did not fail before token/DB lookup", e)
	}
	audit := func() Audit {
		return Audit{ActorID: owner.String(), ActorType: "owner", Action: "review", RequestID: uuid.New(), IdempotencyKey: uuid.New()}
	}
	active := deployment(0)
	if _, e := store.Activate(ctx, scope, fid, active, 0, audit()); e != nil {
		t.Fatal("unfenced baseline activation", e)
	}
	candidate := deployment(1)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'leased',clock_timestamp()+interval '5 minutes') RETURNING id`, pid, fid, source, runtime)
	fingerprint := strings.Repeat("c", 64)
	worker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',$1,'[]') RETURNING id`, fingerprint)
	job := id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,worker_id,state,generation,available_at,deadline_at,lease_expires_at) VALUES($1,'development','build',$2,$3,$4,'leased',1,clock_timestamp(),clock_timestamp()+interval '5 minutes',clock_timestamp()+interval '30 seconds') RETURNING id`, pid, fid, build, worker)
	token := bytes.Repeat([]byte{23}, 32)
	sum := sha256.Sum256(token)
	lease := id(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'build',$4,$5,clock_timestamp()+interval '30 seconds',clock_timestamp(),'leased') RETURNING id`, pid, job, worker, uuid.New(), hex.EncodeToString(sum[:]))
	if _, e := db.Exec(`UPDATE functions_jobs SET lease_id=$2 WHERE id=$1`, job, lease); e != nil {
		t.Fatal(e)
	}
	var epoch int64
	if e := db.QueryRow(`SELECT policy_epoch FROM functions_functions WHERE id=$1`, fid).Scan(&epoch); e != nil {
		t.Fatal(e)
	}
	identity := LeaseIdentity{ProjectID: pid, FunctionID: fid, JobID: job, LeaseID: lease, WorkerID: worker, Environment: "development", Kind: "build", CertificateFingerprint: fingerprint, Generation: 1, PolicyEpoch: epoch}
	if e := store.WithLease(ctx, identity, token, func(*sql.Tx) error { return nil }); e != nil {
		t.Fatal("unfenced baseline lease", e)
	}
	blocker, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer blocker.Rollback()
	if _, e = blocker.Exec(`SELECT id FROM projects WHERE id=$1 FOR UPDATE`, pid); e != nil {
		t.Fatal(e)
	}
	// A retained marker denies independently of its environment/state and native
	// metadata restoration. The writer owns the canonical project lock.
	if _, e = blocker.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'production','internal_project_delete',$1,'succeeded')`, pid); e != nil {
		t.Fatal(e)
	}
	if _, e = blocker.Exec(`UPDATE projects SET status='active',is_archived=false WHERE id=$1`, pid); e != nil {
		t.Fatal(e)
	}
	short, stop := context.WithTimeout(ctx, 40*time.Millisecond)
	start := time.Now()
	mutationCalled := false
	waitErr := store.projectTransaction(short, scope, func(*sql.Tx) error { mutationCalled = true; return nil })
	stop()
	if waitErr == nil || mutationCalled || time.Since(start) > time.Second {
		t.Fatal("owner context deadline not preserved while waiting for project lock", waitErr, mutationCalled)
	}
	called := false
	done := make(chan error, 1)
	bounded, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	go func() {
		done <- store.WithLease(bounded, identity, token, func(*sql.Tx) error { called = true; return nil })
	}()
	deadline := time.Now().Add(time.Second)
	waiting := false
	for time.Now().Before(deadline) {
		if e = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE 'SELECT status=''active''%')`).Scan(&waiting); e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !waiting {
		t.Fatal("project share lock wait not observed")
	}
	if e = blocker.Commit(); e != nil {
		t.Fatal(e)
	}
	if e = <-done; !errors.Is(e, ErrLeaseLost) || called {
		t.Fatal("new marker missed after lock wait", called, e)
	}
	if _, e = store.Disable(ctx, scope, fid, 1, audit()); !errors.Is(e, ErrProjectUnavailable) {
		t.Fatal("disable bypassed retained marker", e)
	}
	if _, e = store.Activate(ctx, scope, fid, candidate, 1, audit()); !errors.Is(e, ErrProjectUnavailable) {
		t.Fatal("otherwise valid activation bypassed marker", e)
	}
	var pointer uuid.UUID
	var generation int64
	if e = db.QueryRow(`SELECT active_deployment_id,generation FROM functions_functions WHERE id=$1`, fid).Scan(&pointer, &generation); e != nil || pointer != active || generation != 1 {
		t.Fatal("fenced calls changed active generation", pointer, generation, e)
	}
}
func TestReviewPersistenceNilCallbacksDenyBeforeDatabaseAccess(t *testing.T) {
	for _, store := range []*Store{nil, New(nil)} {
		if e := store.projectTransaction(context.Background(), Scope{}, nil); !errors.Is(e, ErrProjectUnavailable) {
			t.Fatal(e)
		}
		if e := store.WithLease(context.Background(), LeaseIdentity{}, nil, nil); !errors.Is(e, ErrProjectUnavailable) {
			t.Fatal(e)
		}
	}
}
