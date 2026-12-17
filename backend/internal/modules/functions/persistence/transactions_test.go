package persistence_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/persistence"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

// This validator authorizes only this fixed transactional test fixture. It is
// never evidence of signed artifact, policy or sandbox qualification.
func fixtureValidator(context.Context, *sql.Tx, persistence.Scope, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

func TestActivationDisableAndConcurrentCAS(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	for _, ms := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, functionsmigrations.All} {
		if e := coremigrations.NewRunner(db).Run(ctx, ms); e != nil {
			t.Fatal(e)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := db.QueryRowContext(ctx, q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('functions-tx','functions-tx@example.invalid','fixture','Fixture') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fixture','fixture') RETURNING id`, owner)
	scope := persistence.Scope{ProjectID: project, OwnerID: owner, Environment: "development"}
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('js-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id`, project, runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','fixture-source',repeat('2',64),1,'verified') RETURNING id`, project)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, project, function, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',now()+interval '1 hour') RETURNING id`, project, function, source, runtime)
	artifact := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','fixture-artifact',repeat('3',64),1,'verified') RETURNING id`, project)
	version := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, project, function, build, runtime, artifact)
	config := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('4',64)) RETURNING id`, project, function)
	deploy := func(expected int) uuid.UUID {
		return id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,expected_generation) VALUES($1,'development',$2,$3,$4,'ready',$5) RETURNING id`, project, function, version, config, expected)
	}
	audit := func(action string) persistence.Audit {
		return persistence.Audit{ActorID: owner.String(), ActorType: "owner", Action: action, RequestID: uuid.New(), IdempotencyKey: uuid.New()}
	}
	a, b := deploy(0), deploy(0)
	store := persistence.NewWithActivationValidator(db.DB, fixtureValidator)
	if _, err := persistence.New(db.DB).Activate(ctx, scope, function, a, 0, audit("activate")); !errors.Is(err, persistence.ErrNotReady) {
		t.Fatalf("missing trusted validator should deny: %v", err)
	}
	wrong := scope
	wrong.OwnerID = uuid.New()
	if _, err := store.Activate(ctx, wrong, function, a, 0, audit("activate")); !errors.Is(err, persistence.ErrNotFound) {
		t.Fatalf("foreign owner: %v", err)
	}
	// Both callers use the same generation. Exactly one can change the pointer.
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	conflicts := 0
	var winner uuid.UUID
	var winnerAudit persistence.Audit
	for _, candidate := range []uuid.UUID{a, b} {
		candidate := candidate
		invocationAudit := audit("activate")
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.Activate(ctx, scope, function, candidate, 0, invocationAudit)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				success++
				winner = candidate
				winnerAudit = invocationAudit
			} else if errors.Is(err, persistence.ErrGenerationConflict) {
				conflicts++
			} else {
				t.Errorf("activation: %v", err)
			}
		}()
	}
	wg.Wait()
	if success != 1 || conflicts != 1 {
		t.Fatalf("CAS successes=%d conflicts=%d", success, conflicts)
	}
	// A lost-response replay returns the exact prior successful projection.
	got, err := store.Activate(ctx, scope, function, winner, 0, winnerAudit)
	if err != nil || got.ID != winner || got.State != "active" {
		t.Fatalf("replay: %+v %v", got, err)
	}
	if _, err = store.Activate(ctx, scope, function, uuid.New(), 0, winnerAudit); !errors.Is(err, persistence.ErrIdempotencyConflict) {
		t.Fatalf("key/path conflict: %v", err)
	}
	var generation, epoch int
	var active uuid.UUID
	check := func(wantGen, wantEpoch int) {
		t.Helper()
		if e := db.QueryRow(`SELECT generation,policy_epoch,active_deployment_id FROM functions_functions WHERE id=$1`, function).Scan(&generation, &epoch, &active); e != nil {
			t.Fatal(e)
		}
		if generation != wantGen || epoch != wantEpoch || active != winner {
			t.Fatalf("function generation=%d epoch=%d pointer=%s", generation, epoch, active)
		}
	}
	check(1, 0)
	// A failed replacement cannot overwrite the active pointer.
	bad := deploy(1)
	if _, e := db.Exec(`UPDATE functions_deployments SET state='failed' WHERE id=$1`, bad); e != nil {
		t.Fatal(e)
	}
	if _, err = store.Activate(ctx, scope, function, bad, 1, audit("activate")); !errors.Is(err, persistence.ErrNotReady) {
		t.Fatalf("failed readiness: %v", err)
	}
	check(1, 0)
	disableAudit := audit("disable")
	out, err := store.Disable(ctx, scope, function, 1, disableAudit)
	if err != nil || out.Enabled || out.State != "disabled" || out.Generation != 2 {
		t.Fatalf("disable: %+v %v", out, err)
	}
	if _, err = store.Disable(ctx, scope, function, 1, disableAudit); err != nil {
		t.Fatal(err)
	}
	check(2, 1)
	if _, err = store.Disable(ctx, scope, function, 1, audit("disable")); !errors.Is(err, persistence.ErrGenerationConflict) {
		t.Fatalf("stale disable: %v", err)
	}
	var count int
	if err = db.QueryRow(`SELECT count(*) FROM functions_audit WHERE project_id=$1`, project).Scan(&count); err != nil || count != 2 {
		t.Fatalf("audit exactly once rows=%d err=%v", count, err)
	}
	// Generic physical build lease checks use a real persisted lease and job; this
	// verifies fencing only, without running code or qualifying worker isolation.
	token := []byte("fixture-lease-token-unique-32-bytes-minimum")
	hash := sha256.Sum256(token)
	fingerprint := hex.EncodeToString(hash[:])
	worker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',$1,'{}') RETURNING id`, fingerprint)
	if _, err = db.Exec(`UPDATE functions_builds SET state='running' WHERE id=$1`, build); err != nil {
		t.Fatal(err)
	}
	job := id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,worker_id,state,generation,lease_expires_at,available_at,deadline_at) VALUES($1,'development','build',$2,$3,$4,'leased',1,now()+interval '30 seconds',now(),now()+interval '1 hour') RETURNING id`, project, function, build, worker)
	lease := id(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'build',$4,$5,now()+interval '30 seconds',now(),'leased') RETURNING id`, project, job, worker, uuid.New(), fingerprint)
	if _, err = db.Exec(`UPDATE functions_jobs SET lease_id=$2 WHERE id=$1`, job, lease); err != nil {
		t.Fatal(err)
	}
	identity := persistence.LeaseIdentity{ProjectID: project, Environment: "development", FunctionID: function, JobID: job, LeaseID: lease, WorkerID: worker, Kind: "build", CertificateFingerprint: fingerprint, Generation: 1, PolicyEpoch: 1}
	checkLease := func(identity persistence.LeaseIdentity, proof []byte, want error) {
		t.Helper()
		called := false
		err := store.WithLease(ctx, identity, proof, func(*sql.Tx) error { called = true; return nil })
		if !errors.Is(err, want) || (want != nil && called) {
			t.Fatalf("lease err=%v called=%t want=%v", err, called, want)
		}
	}
	checkLease(identity, token, nil)
	forged := identity
	forged.Generation++
	checkLease(forged, token, persistence.ErrLeaseLost)
	forged = identity
	forged.PolicyEpoch++
	checkLease(forged, token, persistence.ErrLeaseLost)
	forged = identity
	forged.CertificateFingerprint = string(make([]byte, 64))
	checkLease(forged, token, persistence.ErrLeaseLost)
	forged = identity
	forged.ProjectID = uuid.New()
	checkLease(forged, token, persistence.ErrLeaseLost)
	checkLease(identity, []byte("incorrect-proof-32-bytes-fixture-token"), persistence.ErrLeaseLost)
	for _, tc := range []struct {
		name, update, restore string
		target                uuid.UUID
	}{
		{"worker revoked", `UPDATE functions_workers SET state='revoked' WHERE id=$1`, `UPDATE functions_workers SET state='active' WHERE id=$1`, worker},
		{"lease expired", `UPDATE functions_job_leases SET lease_expires_at=now()-interval '1 second' WHERE id=$1`, `UPDATE functions_job_leases SET lease_expires_at=now()+interval '30 seconds' WHERE id=$1`, lease},
		{"missing job worker", `UPDATE functions_jobs SET worker_id=NULL WHERE id=$1`, `UPDATE functions_jobs SET worker_id=(SELECT worker_id FROM functions_job_leases WHERE id=functions_jobs.lease_id) WHERE id=$1`, job},
		{"missing job expiry", `UPDATE functions_jobs SET lease_expires_at=NULL WHERE id=$1`, `UPDATE functions_jobs SET lease_expires_at=clock_timestamp()+interval '30 seconds' WHERE id=$1`, job},
		{"job terminal", `UPDATE functions_jobs SET state='terminal' WHERE id=$1`, `UPDATE functions_jobs SET state='leased' WHERE id=$1`, job},
		{"runtime revoked", `UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, `UPDATE functions_runtimes SET status='qualified' WHERE id=$1`, runtime},
		{"build cancellation", `UPDATE functions_builds SET cancel_requested_at=now() WHERE id=$1`, `UPDATE functions_builds SET cancel_requested_at=NULL WHERE id=$1`, build},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, e := db.Exec(tc.update, tc.target); e != nil {
				t.Fatal(e)
			}
			checkLease(identity, token, persistence.ErrLeaseLost)
			if _, e := db.Exec(tc.restore, tc.target); e != nil {
				t.Fatal(e)
			}
		})
	}

	t.Run("deadline during callback rolls back writes", func(t *testing.T) {
		if _, e := db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()+interval '200 milliseconds' WHERE id=$1`, lease); e != nil {
			t.Fatal(e)
		}
		err := store.WithLease(ctx, identity, token, func(tx *sql.Tx) error {
			if _, e := tx.Exec(`INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata) VALUES($1,'development','fixture','worker','must-rollback',$2,$3,'succeeded','{}')`, project, function, uuid.New()); e != nil {
				return e
			}
			_, e := tx.Exec(`SELECT pg_sleep(0.3)`)
			return e
		})
		if !errors.Is(err, persistence.ErrLeaseLost) {
			t.Fatalf("expected expiry, got %v", err)
		}
		var rows int
		if e := db.QueryRow(`SELECT count(*) FROM functions_audit WHERE action='must-rollback' AND project_id=$1`, project).Scan(&rows); e != nil || rows != 0 {
			t.Fatalf("expired callback committed audit rows=%d err=%v", rows, e)
		}
	})

	t.Run("execution attempt metadata is fenced", func(t *testing.T) {
		if _, e := db.Exec(`UPDATE functions_functions SET enabled=true,state='enabled' WHERE id=$1`, function); e != nil {
			t.Fatal(e)
		}
		executionWorker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('f',64),'{}') RETURNING id`)
		execution := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','leased',now()+interval '1 hour') RETURNING id`, project, function, winner)
		attempt := id(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state) VALUES($1,'development',$2,1,$3,1,'leased') RETURNING id`, project, execution, executionWorker)
		executionJob := id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,attempt_id,worker_id,state,generation,lease_expires_at,available_at,deadline_at) VALUES($1,'development','execution',$2,$3,$4,$5,'leased',1,now()+interval '30 seconds',now(),now()+interval '1 hour') RETURNING id`, project, function, execution, attempt, executionWorker)
		executionLease := id(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,execution_id,execution_attempt_id,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'execution',$4,$5,$6,$7,now()+interval '30 seconds',now(),'leased') RETURNING id`, project, executionJob, executionWorker, execution, attempt, uuid.New(), fingerprint)
		if _, e := db.Exec(`UPDATE functions_jobs SET lease_id=$2 WHERE id=$1`, executionJob, executionLease); e != nil {
			t.Fatal(e)
		}
		executionIdentity := persistence.LeaseIdentity{ProjectID: project, Environment: "development", FunctionID: function, JobID: executionJob, LeaseID: executionLease, WorkerID: executionWorker, Kind: "execution", CertificateFingerprint: "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", Generation: 1, PolicyEpoch: 1}
		checkLease(executionIdentity, token, nil)
		for _, tc := range []struct{ name, update, restore string }{
			{"wrong attempt generation", `UPDATE functions_attempts SET lease_generation=2 WHERE id=$1`, `UPDATE functions_attempts SET lease_generation=1 WHERE id=$1`},
			{"wrong attempt worker", `UPDATE functions_attempts SET worker_id=NULL WHERE id=$1`, `UPDATE functions_attempts SET worker_id='` + executionWorker.String() + `' WHERE id=$1`},
			{"terminal attempt", `UPDATE functions_attempts SET state='succeeded',completed_at=now() WHERE id=$1`, `UPDATE functions_attempts SET state='leased',completed_at=NULL WHERE id=$1`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if _, e := db.Exec(tc.update, attempt); e != nil {
					t.Fatal(e)
				}
				checkLease(executionIdentity, token, persistence.ErrLeaseLost)
				if _, e := db.Exec(tc.restore, attempt); e != nil {
					t.Fatal(e)
				}
			})
		}
	})

	waitLock := func(pattern string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			var waiting bool
			if e := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE $1)`, pattern).Scan(&waiting); e != nil {
				t.Fatal(e)
			}
			if waiting {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("expected private lease lock wait")
	}
	t.Run("project lock precedes owning resource lock", func(t *testing.T) {
		if _, e := db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()+interval '30 seconds' WHERE id=$1`, lease); e != nil {
			t.Fatal(e)
		}
		blocker, e := db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer blocker.Rollback()
		if _, e = blocker.Exec(`SELECT id FROM projects WHERE id=$1 FOR UPDATE`, project); e != nil {
			t.Fatal(e)
		}
		result := make(chan error, 1)
		bounded, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		go func() { result <- store.WithLease(bounded, identity, token, func(*sql.Tx) error { return nil }) }()
		waitLock("SELECT status='active'%")
		if _, e = blocker.Exec(`SET LOCAL lock_timeout='100ms'`); e != nil {
			t.Fatal(e)
		}
		if _, e = blocker.Exec(`SELECT id FROM functions_builds WHERE id=$1 FOR UPDATE`, build); e != nil {
			t.Fatalf("lease took resource before project lock: %v", e)
		}
		if e = blocker.Rollback(); e != nil {
			t.Fatal(e)
		}
		if e = <-result; e != nil {
			t.Fatal(e)
		}
	})
	t.Run("expiry while waiting for runtime lock denies callback", func(t *testing.T) {
		if _, e := db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()+interval '200 milliseconds' WHERE id=$1`, lease); e != nil {
			t.Fatal(e)
		}
		blocker, e := db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer blocker.Rollback()
		if _, e = blocker.Exec(`SELECT id FROM functions_runtimes WHERE id=$1 FOR UPDATE`, runtime); e != nil {
			t.Fatal(e)
		}
		result := make(chan error, 1)
		called := make(chan struct{}, 1)
		bounded, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		go func() {
			result <- store.WithLease(bounded, identity, token, func(*sql.Tx) error { called <- struct{}{}; return nil })
		}()
		waitLock("SELECT status='qualified'%")
		time.Sleep(250 * time.Millisecond)
		if e = blocker.Rollback(); e != nil {
			t.Fatal(e)
		}
		if e = <-result; !errors.Is(e, persistence.ErrLeaseLost) {
			t.Fatalf("expected lock-wait expiry, got %v", e)
		}
		select {
		case <-called:
			t.Fatal("callback ran after lease expired during lock wait")
		default:
		}
	})
	t.Run("retained project deletion fence denies all new authority", func(t *testing.T) {
		if _, e := db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()+interval '30 seconds' WHERE id=$1`, lease); e != nil {
			t.Fatal(e)
		}
		checkLease(identity, token, nil)
		if _, e := db.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, project); e != nil {
			t.Fatal(e)
		}
		checkLease(identity, token, persistence.ErrLeaseLost)
		key := uuid.New()
		a := persistence.Audit{ActorID: owner.String(), ActorType: "owner", Action: "function.disable", RequestID: key, IdempotencyKey: key}
		if _, e := store.Disable(ctx, scope, function, 0, a); !errors.Is(e, persistence.ErrProjectUnavailable) {
			t.Fatal("mutation bypassed retained fence", e)
		}
		if _, e := store.Activate(ctx, scope, function, uuid.New(), 0, a); !errors.Is(e, persistence.ErrProjectUnavailable) {
			t.Fatal("activation bypassed retained fence", e)
		}
	})

}

func TestUnavailablePersistenceDoesNotPanic(t *testing.T) {
	key := uuid.New()
	a := persistence.Audit{RequestID: key, IdempotencyKey: key}
	for _, s := range []*persistence.Store{nil, persistence.New(nil)} {
		if _, e := s.Disable(context.Background(), persistence.Scope{}, uuid.New(), 0, a); !errors.Is(e, persistence.ErrProjectUnavailable) {
			t.Fatal(e)
		}
		if e := s.WithLease(context.Background(), persistence.LeaseIdentity{}, nil, func(*sql.Tx) error { return nil }); !errors.Is(e, persistence.ErrProjectUnavailable) {
			t.Fatal(e)
		}
	}
}
