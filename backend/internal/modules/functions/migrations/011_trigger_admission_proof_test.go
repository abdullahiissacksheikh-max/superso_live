package migrations

import (
	_ "embed"
	"github.com/google/uuid"
	"testing"
)

//go:embed 011_trigger_admission_proof.sql
var triggerAdmissionProofTestSQL string

func TestTriggerProof011PreservesLegacyUnknownAndRejectsNewProoflessLinks(t *testing.T) {
	f := usageSetup(t)
	var execution, trigger, delivery uuid.UUID
	if e := f.db.QueryRow(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'trigger','queued',clock_timestamp()+interval '1 hour') RETURNING id`, f.project, f.function, f.deployment).Scan(&execution); e != nil {
		t.Fatal(e)
	}
	if e := f.db.QueryRow(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision) VALUES($1,'development',$2,'legacy-proof','schedule',true,1) RETURNING id`, f.project, f.function).Scan(&trigger); e != nil {
		t.Fatal(e)
	}
	if e := f.db.QueryRow(`INSERT INTO functions_deliveries(project_id,environment,trigger_id,event_id,payload_hash,execution_id,state,trigger_revision,trigger_snapshot) VALUES($1,'development',$2,uuid_generate_v4(),repeat('a',64),$3,'admitted',1,'{}') RETURNING id`, f.project, trigger, execution).Scan(&delivery); e != nil {
		t.Fatal(e)
	}
	// Duplicate historical links remain UNKNOWN, without destructive backfill.
	if _, e := f.db.Exec(`INSERT INTO functions_deliveries(project_id,environment,trigger_id,event_id,payload_hash,execution_id,state,trigger_revision,trigger_snapshot) SELECT project_id,environment,trigger_id,uuid_generate_v4(),payload_hash,execution_id,state,trigger_revision,trigger_snapshot FROM functions_deliveries WHERE id=$1`, delivery); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(triggerAdmissionProofTestSQL); e != nil {
		t.Fatal(e)
	}
	var unknown int
	if e := f.db.QueryRow(`SELECT count(*) FROM functions_deliveries WHERE admission_proof IS NULL AND execution_id=$1`, execution).Scan(&unknown); e != nil || unknown != 2 {
		t.Fatal("legacy identities changed", unknown, e)
	}
	if _, e := f.db.Exec(`INSERT INTO functions_deliveries(project_id,environment,trigger_id,event_id,payload_hash,execution_id,state,trigger_revision,trigger_snapshot) VALUES($1,'development',$2,uuid_generate_v4(),repeat('b',64),$3,'admitted',1,'{}')`, f.project, trigger, execution); e == nil {
		t.Fatal("new proofless current link accepted")
	}
	if _, e := f.db.Exec(`DELETE FROM functions_deliveries WHERE execution_id=$1`, execution); e != nil {
		t.Fatal("legacy cleanup broadened", e)
	}
}
func TestTriggerProof011StrictFiniteShapeAndByteaAnchor(t *testing.T) {
	f := usageSetup(t)
	if _, e := f.db.Exec(triggerAdmissionProofTestSQL); e != nil {
		t.Fatal(e)
	}
	for _, raw := range []string{`{}`, `null`, `[]`, `{"schema":"superso.functions.trigger-admission/1"}`, `{"input_bytes":"262144"}`, `{"admitted_at":"infinity"}`} {
		var valid bool
		if e := f.db.QueryRow(`SELECT functions_impl011_shape($1::jsonb)`, raw).Scan(&valid); e != nil || valid {
			t.Fatal("invalid bounded finite proof accepted", raw, valid, e)
		}
	}
	var actual, want string
	if e := f.db.QueryRow(`SELECT functions_impl011_anchor('{"a":1,"anchor_sha256":"ignored"}'),encode(sha256(convert_to('superso.functions.trigger-admission/1','UTF8')||decode('00','hex')||convert_to('{"a": 1}','UTF8')),'hex')`).Scan(&actual, &want); e != nil || actual != want {
		t.Fatal("bytea domain binding", e)
	}
}

// SQL-only synthetic metadata: no custody imports, ciphertext, ReadSource,
// producer qualification, guest, runtime or live authority is exercised.
func TestTriggerProof011KnownNoopAfterLifecycleDoesNotRevalidateCreation(t *testing.T) {
	f := usageSetup(t)
	if _, e := f.db.Exec(triggerAdmissionProofTestSQL); e != nil {
		t.Fatal(e)
	}
	tx, e := f.db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	var trigger, object, execution, delivery uuid.UUID
	if e = tx.QueryRow(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision) VALUES($1,'development',$2,'sql-only-noop','schedule',true,1) RETURNING id`, f.project, f.function).Scan(&trigger); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`INSERT INTO functions_schedules(project_id,environment,trigger_id,cron,timezone,overlap,misfire,revision,next_due_at) VALUES($1,'development',$2,'* * * * *','UTC','queue','coalesce_latest',1,clock_timestamp())`, f.project, trigger); e != nil {
		t.Fatal(e)
	}
	if e = tx.QueryRow(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state,storage_charge_state,storage_charged_bytes,storage_charge_origin,storage_charge_ref,storage_charged_at) VALUES($1,'development','input','SYNTHETIC_SQL_METADATA_NO_CIPHER',repeat('a',64),4,'verified','charged',4,'direct',uuid_generate_v4(),clock_timestamp()) RETURNING id`, f.project).Scan(&object); e != nil {
		t.Fatal(e)
	}
	if e = tx.QueryRow(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,input_object_id,deadline_at,created_at) VALUES($1,'development',$2,$3,'trigger','queued',$4,clock_timestamp()+interval '30 seconds',clock_timestamp()) RETURNING id`, f.project, f.function, f.deployment, object).Scan(&execution); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at) SELECT project_id,environment,'execution',function_id,id,'queued',created_at,deadline_at FROM functions_executions WHERE id=$1`, execution); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at) SELECT project_id,environment,id,'execution','{"schema":"superso.functions.execution-reservation/1","storage_bytes":1310720,"cpu_ms":15000,"memory_mib_ms":7680000,"max_attempts":1}',deadline_at FROM functions_executions WHERE id=$1`, execution); e != nil {
		t.Fatal(e)
	}
	if e = tx.QueryRow(`INSERT INTO functions_deliveries(project_id,environment,trigger_id,event_id,payload_hash,scheduled_at,state,trigger_revision,trigger_snapshot) VALUES($1,'development',$2,uuid_generate_v4(),repeat('a',64),date_trunc('minute',clock_timestamp()),'pending',1,'{}') RETURNING id`, f.project, trigger).Scan(&delivery); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`WITH p AS(SELECT jsonb_build_object('schema','superso.functions.trigger-admission/1','project_id',d.project_id,'environment',d.environment,'function_id',e.function_id,'delivery_id',d.id,'trigger_id',d.trigger_id,'event_id',d.event_id,'trigger_revision',d.trigger_revision,'trigger_snapshot_sha256',repeat('a',64),'payload_sha256',d.payload_hash,'schedule_sha256',functions_impl011_schedule_hash(d.trigger_id),'execution_id',e.id,'deployment_id',e.deployment_id,'configuration_id',dep.configuration_id,'input_object_id',e.input_object_id,'policy_epoch',f.policy_epoch,'admitted_at',to_char(e.created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),'deadline_at',to_char(e.deadline_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),'input_sha256',repeat('a',64),'input_bytes',4,'input_mac',repeat('b',64),'input_mac_key_id','SYNTHETIC_METADATA_ONLY','input_binding_sha256',repeat('c',64)) AS b FROM functions_deliveries d JOIN functions_executions e ON e.id=$2 JOIN functions_deployments dep ON dep.id=e.deployment_id JOIN functions_functions f ON f.id=e.function_id WHERE d.id=$1)
 UPDATE functions_deliveries SET execution_id=$2,state='admitted',admission_proof=(SELECT b||jsonb_build_object('anchor_sha256',functions_impl011_anchor(b)) FROM p) WHERE id=$1`, delivery, execution); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal("synthetic creation-state validation", e)
	}
	for _, state := range []string{"queued", "running", "canceled"} {
		t.Run(state, func(t *testing.T) {
			if state != "queued" {
				stmt := `UPDATE functions_executions SET state=$2 WHERE id=$1`
				if state == "canceled" {
					stmt = `UPDATE functions_executions SET state=$2,terminal_at=clock_timestamp() WHERE id=$1`
				}
				if _, e := f.db.Exec(stmt, execution, state); e != nil {
					t.Fatal(e)
				}
			}
			if _, e := f.db.Exec(`UPDATE functions_deliveries SET admission_proof=admission_proof WHERE id=$1`, delivery); e != nil {
				t.Fatal("exact known-row no-op revalidated creation", state, e)
			}
			// No-op tolerance must not relax the BEFORE immutable identity guard.
			if _, e := f.db.Exec(`UPDATE functions_deliveries SET reason='changed' WHERE id=$1`, delivery); e == nil {
				t.Fatal("known-row mutation accepted", state)
			}
		})
	}
}
