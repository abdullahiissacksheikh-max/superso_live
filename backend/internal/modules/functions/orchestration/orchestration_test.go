package orchestration_test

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
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/persistence"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

type fixture struct {
	db                                            *database.DB
	project, function, build, runtime, job, lease uuid.UUID
	identity                                      persistence.LeaseIdentity
	token                                         []byte
}

func setup(t *testing.T) fixture {
	t.Helper()
	db, _ := testutil.New(t)
	ctx := context.Background()
	for _, ms := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, functionsmigrations.All} {
		if err := coremigrations.NewRunner(db).Run(ctx, ms); err != nil {
			t.Fatal(err)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var out uuid.UUID
		if err := db.QueryRow(q, args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('orchestration','orchestration@example.invalid','fixture','Fixture') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fixture','fixture') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('js-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state,enabled) VALUES($1,'development','fixture',$2,'enabled',true) RETURNING id`, project, runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','fixture-source',repeat('2',64),1,'verified') RETURNING id`, project)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, project, function, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'leased',now()+interval '1 hour') RETURNING id`, project, function, source, runtime)
	worker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('f',64),'{}') RETURNING id`)
	job := id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,worker_id,state,generation,lease_expires_at,available_at,deadline_at) VALUES($1,'development','build',$2,$3,$4,'leased',1,now()+interval '3 seconds',now(),now()+interval '1 hour') RETURNING id`, project, function, build, worker)
	token := []byte("private-orchestration-fixture-token-32-minimum")
	sum := sha256.Sum256(token)
	lease := id(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'build',$4,$5,now()+interval '3 seconds',now(),'leased') RETURNING id`, project, job, worker, uuid.New(), hex.EncodeToString(sum[:]))
	if _, err := db.Exec(`UPDATE functions_jobs SET lease_id=$2 WHERE id=$1`, job, lease); err != nil {
		t.Fatal(err)
	}
	return fixture{db: db, project: project, function: function, build: build, runtime: runtime, job: job, lease: lease, token: token, identity: persistence.LeaseIdentity{ProjectID: project, Environment: "development", FunctionID: function, JobID: job, LeaseID: lease, WorkerID: worker, Kind: "build", CertificateFingerprint: "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", Generation: 1}}
}
func TestHeartbeatBoundedAndFenced(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	scheduler := orchestration.Scheduler{DB: f.db.DB}
	out, err := scheduler.Heartbeat(ctx, f.identity, f.token, "running")
	if err != nil {
		t.Fatal(err)
	}
	if out.CancelRequested || out.PolicyEpoch != 0 {
		t.Fatalf("wrong status %+v", out)
	}
	var same bool
	if err = f.db.QueryRow(`SELECT j.lease_expires_at=l.lease_expires_at AND j.state='running' AND l.state='running' AND l.lease_expires_at<=clock_timestamp()+interval '15 seconds' FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id WHERE j.id=$1`, f.job).Scan(&same); err != nil || !same {
		t.Fatalf("lease mirrors/bounds=%t err=%v", same, err)
	}
	if _, err = scheduler.Heartbeat(ctx, f.identity, f.token, "leased"); err != nil {
		t.Fatal(err)
	}
	if err = f.db.QueryRow(`SELECT state='running' FROM functions_builds WHERE id=$1`, f.build).Scan(&same); err != nil || !same {
		t.Fatalf("phase regressed: %v", err)
	}

	// Same physical lease can receive concurrent retries after transport uncertainty.
	// Owning-resource exclusive locks prevent SHARE-to-UPDATE upgrade deadlocks.
	bounded, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := scheduler.Heartbeat(bounded, f.identity, f.token, "running"); e != nil {
				t.Errorf("concurrent heartbeat: %v", e)
			}
		}()
	}
	wg.Wait()
	// Heartbeat cannot extend beyond a near absolute job deadline.
	if _, err = f.db.Exec(`UPDATE functions_jobs SET deadline_at=clock_timestamp()+interval '1 second' WHERE id=$1`, f.job); err != nil {
		t.Fatal(err)
	}
	if _, err = scheduler.Heartbeat(ctx, f.identity, f.token, "running"); err != nil {
		t.Fatal(err)
	}
	if err = f.db.QueryRow(`SELECT j.lease_expires_at<=j.deadline_at FROM functions_jobs j WHERE j.id=$1`, f.job).Scan(&same); err != nil || !same {
		t.Fatalf("absolute deadline exceeded: %v", err)
	}
	if _, err = f.db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, f.lease); err != nil {
		t.Fatal(err)
	}
	if _, err = scheduler.Heartbeat(ctx, f.identity, f.token, "running"); !errors.Is(err, persistence.ErrLeaseLost) {
		t.Fatalf("expired heartbeat: %v", err)
	}
}

func TestOutboxProducerAtomicityAndConcurrentDeliveryDedup(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	scheduler := orchestration.Scheduler{DB: f.db.DB}
	event := orchestration.Event{EventID: uuid.New(), ProjectID: f.project, Environment: "development", Type: "database.document.created", SchemaVersion: 1}
	tx, err := f.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(`UPDATE projects SET description='uncommitted-producer' WHERE id=$1`, f.project); err != nil {
		t.Fatal(err)
	}
	if err = orchestration.AppendOutbox(ctx, tx, event); err != nil {
		t.Fatal(err)
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = f.db.QueryRow(`SELECT count(*) FROM functions_outbox`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("producer rollback rows=%d err=%v", count, err)
	}
	appendEvent := func(event orchestration.Event) error {
		tx, e := f.db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		if e = orchestration.AppendOutbox(ctx, tx, event); e != nil {
			return e
		}
		return tx.Commit()
	}
	if err = appendEvent(event); err != nil {
		t.Fatal(err)
	}
	if err = appendEvent(event); err != nil {
		t.Fatal(err)
	}
	conflicting := event
	conflicting.Type = "database.document.updated"
	if err = appendEvent(conflicting); !errors.Is(err, orchestration.ErrEventConflict) {
		t.Fatalf("event conflicting replay: %v", err)
	}
	for _, name := range []string{"alpha", "beta"} {
		if _, err = f.db.Exec(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision,event_type,input_template) VALUES($1,'development',$2,$3,'event',true,1,$4,'{"preserve":null}')`, f.project, f.function, name, event.Type); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := scheduler.DispatchOutbox(ctx, 10); e != nil {
				t.Errorf("dispatch: %v", e)
			}
		}()
	}
	wg.Wait()
	if err = f.db.QueryRow(`SELECT count(*) FROM functions_deliveries WHERE event_id=$1`, event.EventID).Scan(&count); err != nil || count != 2 {
		t.Fatalf("exactly two trigger deliveries rows=%d err=%v", count, err)
	}
	var preserved bool
	if err = f.db.QueryRow(`SELECT bool_and(trigger_snapshot->'input_template' ? 'preserve') FROM functions_deliveries`).Scan(&preserved); err != nil || !preserved {
		t.Fatalf("immutable template snapshot lost null: %v", err)
	}
	batch, err := scheduler.DispatchOutbox(ctx, 10)
	if err != nil || batch.Events != 0 || batch.Deliveries != 0 {
		t.Fatalf("published replay %+v %v", batch, err)
	}
	// Snapshot remains pinned after mutable latest trigger changes.
	if _, err = f.db.Exec(`UPDATE functions_triggers SET revision=2,input_template='{"changed":true}' WHERE project_id=$1`, f.project); err != nil {
		t.Fatal(err)
	}
	if err = f.db.QueryRow(`SELECT bool_and(trigger_revision=1 AND trigger_snapshot->'input_template' ? 'preserve') FROM functions_deliveries`).Scan(&preserved); err != nil || !preserved {
		t.Fatalf("delivery snapshot mutated: %v", err)
	}
	// Unsupported filters leave event unpublished, enabling safe qualification retry.
	event.EventID = uuid.New()
	if err = appendEvent(event); err != nil {
		t.Fatal(err)
	}
	if _, err = f.db.Exec(`UPDATE functions_triggers SET resource_filter='unqualified-filter' WHERE project_id=$1`, f.project); err != nil {
		t.Fatal(err)
	}
	if _, err = scheduler.DispatchOutbox(ctx, 10); !errors.Is(err, orchestration.ErrUnqualified) {
		t.Fatalf("unknown filter should fail closed: %v", err)
	}
	if err = f.db.QueryRow(`SELECT count(*) FROM functions_outbox WHERE event_id=$1 AND published_at IS NULL`, event.EventID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("unqualified event lost rows=%d err=%v", count, err)
	}
}

// Compile-time confirmation: a producer passes the same native SQL transaction,
// not an HTTP handler or an independent second transaction.
var _ func(context.Context, *sql.Tx, orchestration.Event) error = orchestration.AppendOutbox
