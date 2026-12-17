package migrations

import (
	_ "embed"
	"testing"

	"github.com/google/uuid"
)

//go:embed 009_broker_response_holds.sql
var brokerResponseHoldsTestSQL string

func TestBrokerResponseHoldMigrationPreservesLegacyUnknownAndRejectsPartialProfiles(t *testing.T) {
	// Historical native schema before the usage extension is an upgrade fixture;
	// normal latest-schema/cipher integration is separately covered by custody.
	f := usageSetup(t, true)
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := f.db.QueryRow(q, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	e := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '30 seconds') RETURNING id`, f.project, f.function, f.deployment)
	a := id(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,lease_generation,state) VALUES($1,'development',$2,1,1,'leased') RETURNING id`, f.project, e)
	old := id(`INSERT INTO functions_service_operations(project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state) VALUES($1,'development',$2,$3,$4,'database','database.document.get','database/collections/items/documents/id',repeat('a',64),'pending') RETURNING id`, f.project, e, a, uuid.New())
	if _, err := f.db.Exec(brokerResponseHoldsTestSQL); err != nil {
		t.Fatal(err)
	}
	var unknown bool
	if err := f.db.QueryRow(`SELECT response_reserved_bytes IS NULL AND response_consumed_bytes IS NULL AND response_settled_at IS NULL AND fingerprint_key_id IS NULL FROM functions_service_operations WHERE id=$1`, old).Scan(&unknown); err != nil || !unknown {
		t.Fatal("migration guessed a legacy hold", err)
	}
	current := id(`INSERT INTO functions_service_operations(project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state,response_reserved_bytes,response_consumed_bytes,fingerprint_key_id) VALUES($1,'development',$2,$3,$4,'database','database.document.get','database/collections/items/documents/current',repeat('b',64),'pending',262144,0,'operation-v1') RETURNING id`, f.project, e, a, uuid.New())
	if _, err := f.db.Exec(`DELETE FROM functions_service_operations WHERE id=$1`, current); err == nil {
		t.Fatal("purge discarded unsettled response hold")
	}
	for name, q := range map[string]string{"zero": `response_reserved_bytes=0`, "too-large": `response_reserved_bytes=262145`, "partial": `fingerprint_key_id=NULL`, "invalid-key": `fingerprint_key_id='bad key'`, "consumed-before-settlement": `response_consumed_bytes=1`, "fake-settled": `response_settled_at=clock_timestamp()`, "fake-success": `state='succeeded'`} {
		t.Run(name, func(t *testing.T) {
			if _, err := f.db.Exec(`UPDATE functions_service_operations SET `+q+` WHERE id=$1`, current); err == nil {
				t.Fatal("invalid direct hold profile accepted", name)
			}
		})
	}
}
