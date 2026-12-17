package custody

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/logs"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// Native physical metadata is constructed by trusted SQL only; no claim,
// worker program, redaction policy or microVM is qualified by this fixture.
func logFixture(t *testing.T) (fixture, *Logs, workerlogs.Scope, logs.Scope) {
	t.Helper()
	f := setup(t)
	db := f.s.DB
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	var source, runtime uuid.UUID
	if e := db.QueryRow(`SELECT source_id,runtime_id FROM functions_builds WHERE function_id=$1`, f.scope.FunctionID).Scan(&source, &runtime); e != nil {
		t.Fatal(e)
	}
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'running',clock_timestamp()+interval '5 minutes') RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, source, runtime)
	worker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('f',64),'{}') RETURNING id`)
	job := id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,generation,worker_id,lease_expires_at,available_at,deadline_at) VALUES($1,'development','build',$2,$3,'running',1,$4,clock_timestamp()+interval '1 minute',clock_timestamp(),clock_timestamp()+interval '5 minutes') RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, build, worker)
	h := sha256.Sum256([]byte("synthetic-unusable-test-proof"))
	lease := id(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'build',$4,$5,clock_timestamp()+interval '1 minute',clock_timestamp(),'running') RETURNING id`, f.scope.Principal.ProjectID, job, worker, uuid.New(), hex.EncodeToString(h[:]))
	if _, e := db.Exec(`UPDATE functions_jobs SET lease_id=$2 WHERE id=$1`, job, lease); e != nil {
		t.Fatal(e)
	}
	j := workerengine.Job{ID: job, ProjectID: f.scope.Principal.ProjectID, Environment: "development", FunctionID: f.scope.FunctionID, ResourceID: build, Kind: "build", BuildID: &build, RuntimeID: runtime, PolicyEpoch: 0, DeadlineAt: time.Now().Add(5 * time.Minute)}
	l := workerengine.Lease{JobID: job, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, ResourceID: build, Kind: "build", LeaseID: lease, Generation: 1}
	return f, &Logs{DB: db, Objects: f.s.Objects}, workerlogs.Scope{Job: j, Lease: l}, logs.Scope{Principal: logs.Principal{ProjectID: j.ProjectID, DeveloperID: f.scope.Principal.OwnerID}, Environment: j.Environment, Kind: "build", FunctionID: j.FunctionID, ResourceID: build, JobID: job, LeaseID: lease, WorkerID: worker, Generation: 1}
}
func publishChargedLog(t *testing.T, f fixture, s *Logs, scope workerlogs.Scope, raw []byte) accounting.Object {
	t.Helper()
	ctx := context.Background()
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	sc := accounting.Scope{ProjectID: scope.Job.ProjectID, Environment: scope.Job.Environment}
	hold, e := (accounting.Ledger{}).ReserveDirect(ctx, tx, sc, int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	o, e := s.PublishLog(ctx, tx, scope, raw)
	if e != nil {
		t.Fatal(e)
	}
	if e = (accounting.Ledger{}).ChargeDirect(ctx, tx, hold, o.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`INSERT INTO functions_log_chunks(project_id,environment,build_id,object_id,sequence,sha256,lease_id) VALUES($1,$2,$3,$4,0,$5,$6)`, sc.ProjectID, sc.Environment, scope.Job.BuildID, o.ID, o.SHA256, scope.Lease.LeaseID); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	return o
}
func TestEncryptedLogWriterAndNativeReader(t *testing.T) {
	f, s, scope, read := logFixture(t)
	ctx := context.Background()
	raw := []byte("trusted log fixture — UTF8")
	o := publishChargedLog(t, f, s, scope, raw)
	tx, _ := s.DB.BeginTx(ctx, nil)
	defer tx.Rollback()
	same, e := s.PublishLog(ctx, tx, scope, raw)
	if e != nil || same.ID != o.ID {
		t.Fatal("dedup", e)
	}
	b, e := s.Read(ctx, tx, read, o)
	defer clear(b)
	if e != nil || string(b) != string(raw) {
		t.Fatal("read", e)
	}
	tx.Rollback()
	if _, e = s.DB.Exec(`UPDATE functions_job_leases SET logs_closed_at=clock_timestamp(),logs_incomplete=true,state='succeeded',finished_at=clock_timestamp() WHERE id=$1`, scope.Lease.LeaseID); e != nil {
		t.Fatal(e)
	}
	tx, _ = s.DB.BeginTx(ctx, nil)
	defer tx.Rollback()
	if _, e = s.PublishLog(ctx, tx, scope, raw); e == nil {
		t.Fatal("closed append accepted")
	}
	b, e = s.Read(ctx, tx, read, o)
	defer clear(b)
	if e != nil || string(b) != string(raw) {
		t.Fatal("closed history lost", e)
	}
}
func TestEncryptedLogCustodyAndAncestry(t *testing.T) {
	for _, mode := range []string{"epoch", "worker-revoked", "lease-expired", "wrong-owner", "wrong-parent", "wrong-generation", "wrong-object", "cipher-key-revoked"} {
		t.Run(mode, func(t *testing.T) {
			f, s, scope, read := logFixture(t)
			raw := []byte("bounded log fixture")
			o := publishChargedLog(t, f, s, scope, raw)
			switch mode {
			case "epoch":
				s.DB.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, scope.Job.FunctionID)
			case "worker-revoked":
				s.DB.Exec(`UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, read.WorkerID)
			case "lease-expired":
				s.DB.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, read.LeaseID)
			case "wrong-owner":
				read.Principal.DeveloperID = uuid.New()
			case "wrong-parent":
				read.ResourceID = uuid.New()
			case "wrong-generation":
				read.Generation++
			case "wrong-object":
				o.SHA256 = strings.Repeat("0", 64)
			case "cipher-key-revoked":
				f.keys.revoked.Store(true)
			}
			tx, _ := s.DB.BeginTx(context.Background(), nil)
			defer tx.Rollback()
			if mode == "epoch" || mode == "worker-revoked" || mode == "lease-expired" {
				if e := s.VerifyLog(context.Background(), tx, scope, o); e == nil {
					t.Fatal("stale writer accepted")
				}
			} else {
				if b, e := s.Read(context.Background(), tx, read, o); e == nil {
					clear(b)
					t.Fatal("invalid reader accepted")
				}
			}
		})
	}
}

var _ *sql.Tx
