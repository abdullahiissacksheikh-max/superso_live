package accounting

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Ledger-only fixtures simulate physical lease metadata and cipher receipts;
// actual native Claim/AEAD/receipt integration is separately exercised in custody.
func brokerSeed(t *testing.T) (*fixture, BrokerInitiation) {
	t.Helper()
	f := setup(t)
	var exists bool
	if f.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_name='functions_service_operations' AND column_name='response_reserved_bytes')`).Scan(&exists) != nil {
		t.Fatal("schema check")
	}
	if !exists {
		raw, err := os.ReadFile("../migrations/009_broker_response_holds.sql")
		if err != nil {
			t.Fatal(err)
		}
		f.exec(string(raw))
	}
	object := f.id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','broker-fixture-artifact',repeat('a',64),0,'verified') RETURNING id`, f.s.ProjectID)
	source := f.id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, f.s.ProjectID, f.fid, object)
	build := f.id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '1 hour') RETURNING id`, f.s.ProjectID, f.fid, source, f.runtime)
	version := f.id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, f.s.ProjectID, f.fid, build, f.runtime, object)
	config := f.id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('b',64)) RETURNING id`, f.s.ProjectID, f.fid)
	dep := f.id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',1) RETURNING id`, f.s.ProjectID, f.fid, version, config)
	e := f.id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,attempt_count,deadline_at) VALUES($1,'development',$2,$3,'owner','leased',1,clock_timestamp()+interval '30 seconds') RETURNING id`, f.s.ProjectID, f.fid, dep)
	worker := f.id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('c',64),'{}') RETURNING id`)
	a := f.id(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state) VALUES($1,'development',$2,1,$3,1,'leased') RETURNING id`, f.s.ProjectID, e, worker)
	j := f.id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,attempt_id,worker_id,state,generation,attempt_count,available_at,deadline_at,lease_expires_at) SELECT project_id,environment,'execution',function_id,id,$2,$3,'leased',1,1,clock_timestamp(),deadline_at,least(deadline_at,clock_timestamp()+interval '15 seconds') FROM functions_executions WHERE id=$1 RETURNING id`, e, a, worker)
	l := f.id(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,execution_id,execution_attempt_id,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) SELECT project_id,environment,id,worker_id,1,'execution',execution_id,attempt_id,$2,repeat('d',64),lease_expires_at,clock_timestamp(),'leased' FROM functions_jobs WHERE id=$1 RETURNING id`, j, uuid.New())
	f.exec(`UPDATE functions_jobs SET lease_id=$2 WHERE id=$1`, j, l)
	return f, BrokerInitiation{Scope: f.s, ID: uuid.New(), ExecutionID: e, AttemptID: a, OperationID: uuid.New(), ConfigurationID: config, LeaseID: l, Generation: 1, Service: "database", Action: "database.document.get", Resource: "database/collections/items/documents/id", RequestHash: strings.Repeat("e", 64), FingerprintKeyID: "dedicated-operation-fixture", MaxResponseBytes: 4096}
}

type brokerReceiptFixture struct{ denied, mutate bool }

func (v brokerReceiptFixture) VerifyBrokerResponse(ctx context.Context, tx *sql.Tx, o BrokerOperation, obj Object) error {
	if v.denied {
		return ErrUnavailable
	}
	if v.mutate {
		_, err := tx.ExecContext(ctx, `UPDATE functions_objects SET storage_key=storage_key||'-changed' WHERE id=$1`, obj.ID)
		return err
	}
	return nil
}
func TestBrokerDurableDirectHoldChargesOnceWithoutTerminalBudget(t *testing.T) {
	f, b := brokerSeed(t)
	if err := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.ReserveBrokerResponse(ctx, tx, b) }); err != nil {
		t.Fatal(err)
	}
	used, reserved := f.counters()
	if used != 0 || reserved != 4096 {
		t.Fatal("durable hold", used, reserved)
	}
	obj := object(7)
	obj.Kind = "result"
	obj.State = "verified"
	if err := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		if err := f.l.InsertUncharged(ctx, tx, f.s, obj); err != nil {
			return err
		}
		delta, err := f.l.SettleBrokerResponse(ctx, tx, f.s, b.ID, obj.ID, brokerReceiptFixture{})
		if err == nil && delta != 7 {
			t.Error("wrong actual charge")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		delta, err := f.l.SettleBrokerResponse(ctx, tx, f.s, b.ID, obj.ID, brokerReceiptFixture{})
		if delta != 0 {
			t.Error("replay charge")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	used, reserved = f.counters()
	if used != 7 || reserved != 0 {
		t.Fatal("actual settlement", used, reserved)
	}
	var known bool
	if err := f.db.QueryRow(`SELECT o.response_consumed_bytes=7 AND o.response_settled_at IS NOT NULL AND o.state='succeeded' AND r.storage_charge_origin='direct' AND r.storage_charge_ref=o.id FROM functions_service_operations o JOIN functions_objects r ON r.id=o.result_object_id WHERE o.id=$1`, b.ID).Scan(&known); err != nil || !known {
		t.Fatal("direct origin/hold mismatch", err)
	}
}
func TestBrokerUnknownLegacyAndMissingReceiptNeverGuessCharges(t *testing.T) {
	f, b := brokerSeed(t)
	legacy := uuid.New()
	f.exec(`INSERT INTO functions_service_operations(id,project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state) VALUES($1,$2,$3,$4,$5,$6,'database','database.document.get','database/collections/items/documents/id',repeat('a',64),'pending')`, legacy, f.s.ProjectID, f.s.Environment, b.ExecutionID, b.AttemptID, uuid.New())
	if err := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		_, err := f.l.InspectBrokerOperation(ctx, tx, f.s, legacy)
		return err
	}); !errors.Is(err, ErrUnknown) {
		t.Fatal("legacy adopted", err)
	}
	if err := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.ReserveBrokerResponse(ctx, tx, b) }); err != nil {
		t.Fatal(err)
	}
	obj := object(7)
	obj.Kind = "result"
	obj.State = "verified"
	if err := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.InsertUncharged(ctx, tx, f.s, obj) }); err != nil {
		t.Fatal(err)
	}
	for _, v := range []BrokerResponseVerifier{nil, brokerReceiptFixture{denied: true}, brokerReceiptFixture{mutate: true}} {
		if err := f.tx(func(ctx context.Context, tx *sql.Tx) error {
			_, err := f.l.SettleBrokerResponse(ctx, tx, f.s, b.ID, obj.ID, v)
			return err
		}); err == nil {
			t.Fatal("missing/mutated cipher proof accepted")
		}
	}
	used, reserved := f.counters()
	if used != 0 || reserved != 4096 {
		t.Fatal("denied receipt released hold", used, reserved)
	}
}
