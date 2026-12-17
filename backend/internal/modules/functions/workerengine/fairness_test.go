package workerengine_test

import (
	"bytes"
	"context"
	"database/sql"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
	"time"
)

type timeoutQualifications struct {
	project uuid.UUID
	sql     bool
}

func (timeoutQualifications) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (q timeoutQualifications) Job(ctx context.Context, tx *sql.Tx, _ workerengine.Peer, j workerengine.Job) error {
	if j.ProjectID != q.project {
		return nil
	}
	if q.sql {
		_, err := tx.ExecContext(ctx, `SELECT pg_sleep(1)`)
		return err
	}
	<-ctx.Done()
	return ctx.Err()
}
func secondFairProject(t *testing.T, f fixture) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := f.db.QueryRow(`WITH p AS (INSERT INTO projects(developer_id,name,slug) SELECT developer_id,'Second fair fixture','second-fair-fixture' FROM projects WHERE id=$1 RETURNING id),
 f AS (INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) SELECT id,'development','second',$2,'draft' FROM p RETURNING id,project_id),
 o AS (INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) SELECT id,'development','source','second-fair-source',repeat('a',64),2,'verified' FROM p RETURNING id),
 s AS (INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) SELECT f.project_id,'development',f.id,o.id,'{}','validated' FROM f,o RETURNING id,project_id,function_id),
 b AS (INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT project_id,'development',function_id,id,$2,'queued',clock_timestamp()+interval '5 minutes' FROM s RETURNING id,project_id,function_id,deadline_at),
 j AS (INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT project_id,'development','build',function_id,id,'queued',clock_timestamp(),deadline_at FROM b),
 q AS (INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,reserved_storage_bytes,policy) SELECT id,'development',1,2,100,1073741824,104857600,'{}' FROM p)
 INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) SELECT project_id,'development',id,'build','{"schema":"superso.functions.build-reservation/1","artifact_storage_bytes":104857600,"build_slots":1,"charged_artifact_bytes":0}',deadline_at FROM b RETURNING project_id`, f.project, f.runtime).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	var build uuid.UUID
	if e := f.db.QueryRow(`SELECT id FROM functions_builds WHERE project_id=$1`, id).Scan(&build); e != nil {
		t.Fatal(e)
	}
	pinBuildReservationFixture(t, f.db, build, "superso.functions.build-reservation/3")
	return id
}
func TestPerJobTimeoutCannotStarveNextTenantOrReleaseHeldBudget(t *testing.T) {
	for _, sqlTimeout := range []bool{false, true} {
		name := "qualified RPC timeout"
		if sqlTimeout {
			name = "SQL timeout abort"
		}
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			if _, err := f.db.Exec(`UPDATE functions_jobs SET created_at=clock_timestamp()-interval '1 minute' WHERE project_id=$1`, f.project); err != nil {
				t.Fatal(err)
			}
			good := secondFairProject(t, f)
			f.store.Qualifications = timeoutQualifications{project: f.project, sql: sqlTimeout}
			start := time.Now()
			l, err := f.store.Claim(context.Background(), f.peer, request())
			if err != nil || l == nil || l.ProjectID != good {
				t.Fatalf("timed out candidate starved eligible project: %v", err)
			}
			if time.Since(start) > 3*time.Second {
				t.Fatal("per-job qualification consumed outer request budget")
			}
			var held bool
			if err = f.db.QueryRow(`SELECT q.reserved_storage_bytes=105906176 AND r.settled_at IS NULL AND j.attempt_count=0 AND j.state='queued' AND j.available_at>clock_timestamp() AND NOT EXISTS(SELECT 1 FROM functions_job_leases WHERE project_id=q.project_id) FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id JOIN functions_jobs j ON j.build_id=r.build_id WHERE q.project_id=$1`, f.project).Scan(&held); err != nil || !held {
				t.Fatalf("invalid candidate executed/released/not durably deferred: %v", err)
			}
		})
	}
}

func TestLogicalAndPhysicalFairTurnsHaveDedicatedIndexPlans(t *testing.T) {
	f := setup(t)
	tx, err := f.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`SET LOCAL enable_seqscan=off`); err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct{ sql, index string }{
		{`EXPLAIN (FORMAT JSON) SELECT created_at FROM functions_audit WHERE project_id=$1 AND action='job.claim_deferred' AND actor_type='system' AND metadata->>'pool'=$2 ORDER BY created_at DESC LIMIT 1`, "functions_impl003_claim_deferral_turn"},
		{`EXPLAIN (FORMAT JSON) SELECT leased_at FROM functions_job_leases WHERE project_id=$1 AND kind=$2 ORDER BY leased_at DESC LIMIT 1`, "functions_impl003_claim_physical_turn"},
	} {
		var plan []byte
		if err = tx.QueryRow(q.sql, f.project, "build").Scan(&plan); err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(plan, []byte(q.index)) {
			t.Fatalf("dedicated bounded turn index unavailable: %s", plan)
		}
	}
}
