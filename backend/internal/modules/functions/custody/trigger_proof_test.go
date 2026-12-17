package custody

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"os"
	"reflect"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/triggerauthority"
	"superso.io/core/internal/modules/functions/triggers"
	"testing"
)

// Explicit unregistered011 fixture extension. This is not product registration.
func applyTriggerProofFixture(t *testing.T, db *sql.DB) {
	t.Helper()
	b, e := os.ReadFile("../migrations/011_trigger_admission_proof.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(string(b)); e != nil {
		t.Fatal(e)
	}
}

type proofProducerFixture struct {
	mutate string
	deny   bool
}

func (p *proofProducerFixture) CheckTriggerExecution(ctx context.Context, tx *sql.Tx, v triggerauthority.Proof) error {
	if p == nil || p.deny {
		return triggerauthority.ErrUnavailable
	}
	if p.mutate != "" {
		_, e := tx.ExecContext(ctx, p.mutate, v.ProjectID, v.ConfigurationID)
		return e
	}
	return nil
}

type triggerProofCapturedInput struct {
	execution.TriggerInputs
	original execution.TriggerIdentity
}

func (c *triggerProofCapturedInput) PlanTrigger(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity) (execution.TriggerInputPlan, error) {
	c.original = i
	return c.TriggerInputs.PlanTrigger(ctx, tx, i)
}
func admittedTriggerProof(t *testing.T) (*triggerFixture, triggerauthority.Scope, triggerauthority.Proof) {
	t.Helper()
	f := setupTrigger(t, `{"private":"actual-cipher-proof","integer":9007199254740993}`)
	f.engine.Inputs = &triggerProofCapturedInput{TriggerInputs: f.inputs}
	ok, e := f.tick()
	if e != nil || !ok {
		t.Fatal("native admission", ok, e)
	}
	var raw []byte
	var execution uuid.UUID
	if e = f.base.s.DB.QueryRow(`SELECT execution_id,admission_proof FROM functions_deliveries WHERE trigger_id=$1`, f.tid).Scan(&execution, &raw); e != nil {
		t.Fatal(e)
	}
	p, e := triggerauthority.Decode(raw)
	if e != nil {
		t.Fatal("proof decode", e)
	}
	s := triggerauthority.Scope{ProjectID: p.ProjectID, Environment: p.Environment, FunctionID: p.FunctionID, ExecutionID: execution, AnchorSHA256: p.AnchorSHA256}
	return f, s, p
}
func TestTriggerProofNativeActualCipherAndOriginalMAC(t *testing.T) {
	f, s, p := admittedTriggerProof(t)
	if p.InputMAC == "" || p.InputMACKeyID != "trigger-test-v1" || p.InputSHA256 != digest([]byte(`{"integer":9007199254740993,"private":"actual-cipher-proof"}`)) {
		t.Fatal("missing original canonical input identity")
	}
	tx, e := f.base.s.DB.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = triggerauthority.Read(context.Background(), tx, s); e != nil {
		t.Fatal("read boundary", e)
	}
	if _, e = triggerauthority.NativeSnapshot(context.Background(), tx, p); e != nil {
		t.Fatal("snapshot boundary", e)
	}
	source, ee := triggerauthority.ReadSource(context.Background(), tx, p)
	if ee != nil {
		t.Fatal(ee)
	}
	rawSnap, _ := json.Marshal(source.Trigger)
	rawEvent, _ := json.Marshal(triggerauthority.Event{EventID: p.EventID, Type: "schedule.tick", SchemaVersion: 1, OccurredAt: source.ScheduledAt})
	reconstructed := execution.TriggerIdentity{Request: execution.TriggerRequest{ProjectID: p.ProjectID, FunctionID: p.FunctionID, TriggerID: p.TriggerID, DeliveryID: p.DeliveryID, EventID: p.EventID, Environment: p.Environment, Snapshot: string(rawSnap), Event: string(rawEvent), Revision: p.TriggerRevision, ScheduledAt: source.ScheduledAt}, DeploymentID: p.DeploymentID, ConfigurationID: p.ConfigurationID, PolicyEpoch: p.PolicyEpoch, SnapshotSHA256: p.TriggerSnapshotSHA256, PayloadSHA256: p.PayloadSHA256, DeadlineAt: p.DeadlineAt}
	original := f.engine.Inputs.(*triggerProofCapturedInput).original
	left, _ := json.Marshal(original)
	right, _ := json.Marshal(reconstructed)
	if !reflect.DeepEqual(left, right) {
		var l, r map[string]json.RawMessage
		json.Unmarshal(left, &l)
		json.Unmarshal(right, &r)
		for k, v := range l {
			if !reflect.DeepEqual(v, r[k]) {
				t.Errorf("original identity component differs %s", k)
			}
		}
		t.Fatal("identity reconstruction")
	}
	if e = f.inputs.VerifyTriggerExecutionInput(context.Background(), tx, p); e != nil {
		t.Fatal("cipher/MAC boundary", e)
	}
	c := triggerauthority.Checker{Producer: &proofProducerFixture{}, Inputs: f.inputs}
	v, e := c.Authorize(context.Background(), tx, s)
	if e != nil || v != p {
		t.Fatal("actual SQL/AES/MAC checker", e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	// Literal null is a real finite input and receives its own known proof.
	n := setupTrigger(t, `null`)
	if ok, e := n.tick(); e != nil || !ok {
		t.Fatal("literal null", e)
	}
}
func TestTriggerProofNativeMissingRevokedAndMutableProvidersDeny(t *testing.T) {
	for _, branch := range []string{"missing", "typed-nil", "producer", "mac-key", "mac-policy", "quota-callback", "config-callback", "anchor"} {
		t.Run(branch, func(t *testing.T) {
			f, s, _ := admittedTriggerProof(t)
			tx, e := f.base.s.DB.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			q := &proofProducerFixture{}
			c := triggerauthority.Checker{Producer: q, Inputs: f.inputs}
			switch branch {
			case "missing":
				c.Producer = nil
			case "typed-nil":
				c.Producer = (*proofProducerFixture)(nil)
			case "producer":
				q.deny = true
			case "mac-key":
				f.inputs.MAC.keys["trigger-test-v1"][0] ^= 1
			case "mac-policy":
				f.mac.deny = true
			case "quota-callback":
				q.mutate = `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1 AND $2::uuid IS NOT NULL`
			case "config-callback":
				q.mutate = `UPDATE functions_configurations SET environment_variables='{"CORRUPT":"yes"}' WHERE project_id=$1 AND id=$2`
			case "anchor":
				s.AnchorSHA256 = digest([]byte("wrong"))
			}
			if v, e := c.Authorize(context.Background(), tx, s); e == nil || v.ExecutionID != uuid.Nil {
				t.Fatal("unqualified/mutated source released", branch, e)
			}
		})
	}
}
func TestTriggerProofKnownIdentitySQLGuardsAndCleanup(t *testing.T) {
	f, _, p := admittedTriggerProof(t)
	for _, stmt := range []string{
		`UPDATE functions_deliveries SET admission_proof=NULL WHERE execution_id=$1`,
		`UPDATE functions_deliveries SET trigger_snapshot='{}' WHERE execution_id=$1`,
		`UPDATE functions_deliveries SET payload_hash=repeat('a',64) WHERE execution_id=$1`,
		`UPDATE functions_deliveries SET state='pending',execution_id=NULL WHERE execution_id=$1`,
		`DELETE FROM functions_deliveries WHERE execution_id=$1`,
		`UPDATE functions_executions SET actor_type='owner' WHERE id=$1`,
		`UPDATE functions_executions SET input_object_id=NULL WHERE id=$1`,
		`UPDATE functions_executions SET deadline_at=deadline_at+interval '1 second' WHERE id=$1`,
	} {
		if _, e := f.base.s.DB.Exec(stmt, p.ExecutionID); e == nil {
			t.Fatal("known identity mutation accepted", stmt)
		}
	}
	tx, e := f.base.s.DB.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = tx.Exec(`UPDATE functions_executions SET state='canceled',terminal_at=clock_timestamp() WHERE id=$1`, p.ExecutionID); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`UPDATE functions_jobs SET state='terminal' WHERE execution_id=$1`, p.ExecutionID); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`UPDATE functions_reservations SET settled_at=clock_timestamp() WHERE execution_id=$1`, p.ExecutionID); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if _, e = f.base.s.DB.Exec(`UPDATE functions_executions SET state='queued' WHERE id=$1`, p.ExecutionID); e == nil {
		t.Fatal("terminal known admission reopened")
	}
	// Mirrors the existing authorized eraser ordering. Absence is not drain proof.
	if _, e = f.base.s.DB.Exec(`DELETE FROM functions_reservations WHERE execution_id=$1`, p.ExecutionID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.base.s.DB.Exec(`DELETE FROM functions_deliveries WHERE execution_id=$1`, p.ExecutionID); e != nil {
		t.Fatal("terminal metadata erasure blocked", e)
	}
	for _, stmt := range []string{`UPDATE functions_executions SET state='queued' WHERE id=$1`, `UPDATE functions_executions SET actor_type='owner' WHERE id=$1`} {
		if _, e = f.base.s.DB.Exec(stmt, p.ExecutionID); e == nil {
			t.Fatal("terminal source reopened after proof erasure", stmt)
		}
	}
}
func TestTriggerProofCurrentSourceRevocationAndEpochDeny(t *testing.T) {
	for _, stmt := range []string{`UPDATE functions_triggers SET enabled=false WHERE id=$1`, `UPDATE functions_triggers SET revision=revision+1 WHERE id=$1`, `UPDATE functions_triggers SET input_template='{"changed":true}' WHERE id=$1`, `UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=(SELECT function_id FROM functions_triggers WHERE id=$1)`} {
		t.Run(stmt, func(t *testing.T) {
			f, s, _ := admittedTriggerProof(t)
			if _, e := f.base.s.DB.Exec(stmt, f.tid); e != nil {
				t.Fatal(e)
			}
			tx, e := f.base.s.DB.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			if _, e = triggerauthority.Read(context.Background(), tx, s); e == nil {
				t.Fatal("revoked source authorized")
			}
		})
	}
}
func TestTriggerProofNativeKeepsLegacyQueuedGraphUnadopted(t *testing.T) {
	f := setupTrigger(t, `null`)
	var old uuid.UUID
	if e := f.base.s.DB.QueryRow(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'trigger','queued',clock_timestamp()+interval '30 seconds') RETURNING id`, f.base.scope.Principal.ProjectID, f.base.scope.FunctionID, f.base.deployment).Scan(&old); e != nil {
		t.Fatal(e)
	}
	if ok, e := f.tick(); e != nil || !ok {
		t.Fatal("new native admission", e)
	}
	var actual uuid.UUID
	var raw []byte
	if e := f.base.s.DB.QueryRow(`SELECT execution_id,admission_proof FROM functions_deliveries WHERE trigger_id=$1`, f.tid).Scan(&actual, &raw); e != nil || actual == old {
		t.Fatal("old pristine graph adopted", e)
	}
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil || body["execution_id"] != actual.String() {
		t.Fatal("wrong graph proof")
	}
}

func TestTriggerProofGraphAndInputRollbackOnFinalNativeDrift(t *testing.T) {
	f := setupTrigger(t, `{"rollback":"native-graph"}`)
	_, e := f.base.s.DB.Exec(`CREATE FUNCTION proof_fixture_drift() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.actor_type='trigger' THEN UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=NEW.function_id; END IF;RETURN NEW;END $$; CREATE TRIGGER proof_fixture_drift BEFORE INSERT ON functions_executions FOR EACH ROW EXECUTE FUNCTION proof_fixture_drift()`)
	if e != nil {
		t.Fatal(e)
	}
	if ok, e := f.tick(); e == nil || ok {
		t.Fatal("final native drift admitted")
	}
	f.clean(t)
}
func TestTriggerProofPostCipherQuotaAndOriginalContentCannotDrift(t *testing.T) {
	for _, mutation := range []string{`UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, `UPDATE functions_objects SET sha256=repeat('a',64) WHERE project_id=$1 AND kind='input'`} {
		t.Run(mutation, func(t *testing.T) {
			f, s, _ := admittedTriggerProof(t)
			g := &triggerGatewayHook{Gateway: f.inputs.Objects.Gateway, op: "open"}
			g.hook = func(ctx context.Context, spec buildplane.ObjectSpec) error {
				a, ok := CurrentAccess(ctx)
				if !ok {
					return ErrUnavailable
				}
				_, e := a.Transaction.ExecContext(ctx, mutation, spec.ProjectID)
				return e
			}
			f.inputs.Objects.Gateway = g
			tx, e := f.base.s.DB.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			c := triggerauthority.Checker{Producer: &proofProducerFixture{}, Inputs: f.inputs}
			if _, e = c.Authorize(context.Background(), tx, s); e == nil {
				t.Fatal("real cipher callback drift released authority")
			}
		})
	}
}
func TestTriggerProofActualScheduleConcurrentAdmissionAndRevision(t *testing.T) {
	f := setupTrigger(t, `null`)
	start := make(chan struct{})
	results := make(chan error, 2)
	go func() { <-start; _, e := f.tick(); results <- e }()
	go func() {
		<-start
		disabled := false
		_, e := f.store.UpdateTrigger(context.Background(), triggers.Principal{ProjectID: f.base.scope.Principal.ProjectID, DeveloperID: f.base.scope.Principal.OwnerID}, f.base.scope.FunctionID, f.tid, uuid.New(), triggers.Update{ExpectedRevision: 1, Enabled: &disabled})
		results <- e
	}()
	close(start)
	for n := 0; n < 2; n++ {
		<-results
	}
	var count, known int
	if e := f.base.s.DB.QueryRow(`SELECT count(*),count(admission_proof) FROM functions_deliveries WHERE trigger_id=$1 AND execution_id IS NOT NULL`, f.tid).Scan(&count, &known); e != nil || count > 1 || count != known {
		t.Fatal("concurrent source/link inconsistency", count, known, e)
	}
}
func TestTriggerProofStrictShapeCannotHideUnknownOrMalformedIdentity(t *testing.T) {
	f, _, p := admittedTriggerProof(t)
	original, _ := json.Marshal(p)
	for _, field := range []string{"input_sha256", "input_mac", "input_mac_key_id", "input_bytes", "trigger_revision", "policy_epoch", "admitted_at", "unknown"} {
		t.Run(field, func(t *testing.T) {
			var value map[string]any
			json.Unmarshal(original, &value)
			switch field {
			case "input_sha256", "input_mac":
				value[field] = "invalid"
			case "input_mac_key_id":
				value[field] = ""
			case "input_bytes":
				value[field] = "4"
			case "trigger_revision":
				value[field] = 0
			case "policy_epoch":
				value[field] = -1
			case "admitted_at":
				value[field] = "infinity"
			default:
				value[field] = true
			}
			raw, _ := json.Marshal(value)
			var valid bool
			if e := f.base.s.DB.QueryRow(`SELECT functions_impl011_shape($1::jsonb||jsonb_build_object('anchor_sha256',functions_impl011_anchor($1::jsonb)))`, string(raw)).Scan(&valid); e != nil || valid {
				t.Fatal("invalid proof shape accepted", field, e)
			}
		})
	}
}

func TestTriggerProofSchedulePolicyChangesFenceButCursorAdvanceDoesNot(t *testing.T) {
	f, s, p := admittedTriggerProof(t)
	var afterTick string
	if e := f.base.s.DB.QueryRow(`SELECT functions_impl011_schedule_hash($1)`, f.tid).Scan(&afterTick); e != nil || afterTick != p.ScheduleSHA256 {
		t.Fatal("normal tick cursor changed source identity", e)
	}
	if _, e := f.base.s.DB.Exec(`UPDATE functions_schedules SET next_due_at=next_due_at+interval '1 minute',last_due_at=clock_timestamp(),updated_at=clock_timestamp() WHERE trigger_id=$1`, f.tid); e != nil {
		t.Fatal(e)
	}
	tx, e := f.base.s.DB.Begin()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = triggerauthority.Read(context.Background(), tx, s); e != nil {
		tx.Rollback()
		t.Fatal("cursor-only advance revoked admission", e)
	}
	tx.Rollback()
	_, e = f.store.PutSchedule(context.Background(), triggers.Principal{ProjectID: p.ProjectID, DeveloperID: f.base.scope.Principal.OwnerID}, p.FunctionID, p.TriggerID, uuid.New(), triggers.SchedulePut{Cron: "* * * * *", Timezone: "UTC", Overlap: "queue", Misfire: "coalesce_latest", ExpectedRevision: 1})
	if e != nil {
		t.Fatal("actual schedule edit", e)
	}
	tx, e = f.base.s.DB.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = triggerauthority.Read(context.Background(), tx, s); e == nil {
		t.Fatal("schedule revision adopted new source policy")
	}
}
func TestTriggerProofCleanupRejectsMissingJobsAndUnknownReservations(t *testing.T) {
	for _, branch := range []string{"missing-jobs", "unsettled", "unknown-budget", "future-settlement"} {
		t.Run(branch, func(t *testing.T) {
			f, _, p := admittedTriggerProof(t)
			tx, e := f.base.s.DB.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			if _, e = tx.Exec(`UPDATE functions_executions SET state='canceled',terminal_at=clock_timestamp() WHERE id=$1`, p.ExecutionID); e != nil {
				t.Fatal(e)
			}
			if _, e = tx.Exec(`UPDATE functions_jobs SET state='terminal' WHERE execution_id=$1`, p.ExecutionID); e != nil {
				t.Fatal(e)
			}
			if branch != "unsettled" {
				if _, e = tx.Exec(`UPDATE functions_reservations SET settled_at=clock_timestamp() WHERE execution_id=$1`, p.ExecutionID); e != nil {
					t.Fatal(e)
				}
			}
			switch branch {
			case "missing-jobs":
				_, e = tx.Exec(`DELETE FROM functions_jobs WHERE execution_id=$1`, p.ExecutionID)
			case "unknown-budget":
				_, e = tx.Exec(`UPDATE functions_reservations SET budget='{}' WHERE execution_id=$1`, p.ExecutionID)
			case "future-settlement":
				_, e = tx.Exec(`UPDATE functions_reservations SET settled_at=clock_timestamp()+interval '1 day' WHERE execution_id=$1`, p.ExecutionID)
			}
			if e != nil {
				t.Fatal(e)
			}
			if _, e = tx.Exec(`DELETE FROM functions_deliveries WHERE execution_id=$1`, p.ExecutionID); e == nil {
				t.Fatal("unknown/live cleanup profile accepted", branch)
			}
		})
	}
}
func TestTriggerProofDeferredGraphGuardCannotCommitDisconnectedProof(t *testing.T) {
	f, _, p := admittedTriggerProof(t)
	tx, e := f.base.s.DB.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	// Intentionally malformed native SQL negative fixture, never qualified work.
	var other uuid.UUID
	if e = tx.QueryRow(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,input_object_id,deadline_at) VALUES($1,$2,$3,$4,'owner','queued',$5,$6) RETURNING id`, p.ProjectID, p.Environment, p.FunctionID, p.DeploymentID, p.InputObjectID, p.DeadlineAt).Scan(&other); e != nil {
		t.Fatal(e)
	}
	var delivery uuid.UUID
	if e = tx.QueryRow(`INSERT INTO functions_deliveries(project_id,environment,trigger_id,event_id,payload_hash,scheduled_at,state,trigger_revision,trigger_snapshot) SELECT project_id,environment,trigger_id,uuid_generate_v4(),payload_hash,scheduled_at+interval '1 minute','pending',trigger_revision,trigger_snapshot FROM functions_deliveries WHERE id=$1 RETURNING id`, p.DeliveryID).Scan(&delivery); e != nil {
		t.Fatal(e)
	}
	p.ExecutionID = other
	p.DeliveryID = delivery
	raw, _ := json.Marshal(p)
	if _, e = tx.Exec(`UPDATE functions_deliveries SET state='admitted',execution_id=$2,admission_proof=$3::jsonb||jsonb_build_object('anchor_sha256',functions_impl011_anchor($3::jsonb)) WHERE id=$1`, delivery, other, string(raw)); e != nil {
		t.Fatal("expected deferred final-state validation", e)
	}
	if e = tx.Commit(); e == nil {
		t.Fatal("disconnected owner/no-job/no-reservation graph committed")
	}
	var absent bool
	if e = f.base.s.DB.QueryRow(`SELECT NOT EXISTS(SELECT 1 FROM functions_executions WHERE id=$1)`, other).Scan(&absent); e != nil || !absent {
		t.Fatal("failed deferred guard leaked graph", e)
	}
}

func TestTriggerProofOversizedCurrentSourceMetadataFailsBeforeCallbacks(t *testing.T) {
	for _, branch := range []string{"template", "filter"} {
		t.Run(branch, func(t *testing.T) {
			f, s, _ := admittedTriggerProof(t)
			stmt := `UPDATE functions_triggers SET input_template=to_jsonb(repeat('x',2097153)) WHERE id=$1`
			if branch == "filter" {
				stmt = `UPDATE functions_triggers SET resource_filter=repeat('x',2097153) WHERE id=$1`
			}
			if _, e := f.base.s.DB.Exec(stmt, f.tid); e != nil {
				t.Fatal(e)
			}
			tx, e := f.base.s.DB.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			q := &proofCountProducerFixture{}
			c := triggerauthority.Checker{Producer: q, Inputs: f.inputs}
			beforeMAC := f.mac.calls
			if _, e = c.Authorize(context.Background(), tx, s); e == nil || q.calls != 0 || f.mac.calls != beforeMAC {
				t.Fatal("oversized metadata reached release callbacks", e)
			}
		})
	}
}

type proofCountProducerFixture struct{ calls int }

func (p *proofCountProducerFixture) CheckTriggerExecution(context.Context, *sql.Tx, triggerauthority.Proof) error {
	p.calls++
	return nil
}
