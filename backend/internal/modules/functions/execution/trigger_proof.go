package execution

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/triggerauthority"
	"time"
)

// insertTriggerProofGraph creates the graph and links its proof in ONE statement.
// No execution ID is accepted from a caller or adopted from a pristine old graph.
// INSERT RETURNING is the native application's creation guarantee; timestamp
// equality is not database proof of transaction provenance.
func insertTriggerProofGraph(ctx context.Context, tx *sql.Tx, i TriggerIdentity, plan TriggerInputPlan, a DeploymentAuthority, budget reservation) (Execution, error) {
	var out Execution
	r := i.Request
	c, err := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: r.ProjectID, Environment: r.Environment}, plan.ObjectID)
	if err != nil || c.State != "charged" || c.Object.SHA256 != plan.SHA256 || c.Object.SizeBytes != int64(plan.PlaintextBytes) {
		return out, ErrUnavailable
	}
	spec := buildplane.ObjectSpec{ID: c.Object.ID, ProjectID: r.ProjectID, Environment: r.Environment, Kind: c.Object.Kind, SHA256: c.Object.SHA256, SizeBytes: c.Object.SizeBytes, StorageKey: c.Object.StorageKey}
	scheduleHash, err := triggerauthority.ScheduleHash(ctx, tx, r.TriggerID)
	if err != nil {
		return out, ErrUnavailable
	}
	p := triggerauthority.Proof{ScheduleSHA256: scheduleHash, Schema: triggerauthority.Schema, ProjectID: r.ProjectID, Environment: r.Environment, FunctionID: r.FunctionID, DeliveryID: r.DeliveryID, TriggerID: r.TriggerID, EventID: r.EventID, TriggerRevision: r.Revision, TriggerSnapshotSHA256: i.SnapshotSHA256, PayloadSHA256: i.PayloadSHA256, ExecutionID: uuid.New(), DeploymentID: i.DeploymentID, ConfigurationID: i.ConfigurationID, InputObjectID: plan.ObjectID, PolicyEpoch: i.PolicyEpoch, DeadlineAt: i.DeadlineAt.UTC().Truncate(time.Microsecond), InputSHA256: plan.SHA256, InputBytes: plan.PlaintextBytes, InputMAC: plan.Fingerprint, InputMACKeyID: plan.KeyID, InputBindingSHA256: triggerauthority.BindingHash(spec)}
	seed, err := json.Marshal(p)
	if err != nil {
		return out, ErrUnavailable
	}
	b, err := json.Marshal(budget)
	if err != nil {
		return out, ErrUnavailable
	}
	out, err = scan(tx.QueryRowContext(ctx, `WITH e AS (
 INSERT INTO functions_executions(id,project_id,environment,function_id,deployment_id,actor_type,state,input_object_id,deadline_at,created_at,updated_at)
 VALUES($1,$2,$3,$4,$5,'trigger','queued',$6,$7,clock_timestamp(),clock_timestamp()) RETURNING *),
 j AS(INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at,created_at,updated_at) SELECT project_id,environment,'execution',function_id,id,'queued',clock_timestamp(),deadline_at,clock_timestamp(),clock_timestamp() FROM e RETURNING id),
 r AS(INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at,created_at,updated_at) SELECT project_id,environment,id,'execution',$8::jsonb,deadline_at,clock_timestamp(),clock_timestamp() FROM e RETURNING id),
 q AS(UPDATE functions_quotas SET queued=queued+1,reserved_storage_bytes=reserved_storage_bytes+$9,updated_at=clock_timestamp() WHERE project_id=$2 AND (SELECT count(*) FROM e)=1 RETURNING id),
 p AS(SELECT $10::jsonb||jsonb_build_object('admitted_at',to_char(e.created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),'deadline_at',to_char(e.deadline_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"')) AS body FROM e),
 d AS(UPDATE functions_deliveries SET execution_id=(SELECT id FROM e),state='admitted',attempts=attempts+1,next_attempt_at=NULL,updated_at=clock_timestamp(),admission_proof=(SELECT body||jsonb_build_object('anchor_sha256',functions_impl011_anchor(body)) FROM p)
 WHERE id=$11 AND project_id=$2 AND environment=$3 AND state='pending' AND execution_id IS NULL AND admission_proof IS NULL RETURNING id)
 SELECT `+columns+` FROM e WHERE (SELECT count(*) FROM j)=1 AND (SELECT count(*) FROM r)=1 AND (SELECT count(*) FROM q)=1 AND (SELECT count(*) FROM d)=1`, p.ExecutionID, r.ProjectID, r.Environment, r.FunctionID, i.DeploymentID, plan.ObjectID, p.DeadlineAt, string(b), budget.StorageBytes, string(seed), r.DeliveryID))
	if err != nil {
		return Execution{}, ErrUnavailable
	}
	if _, err = triggerauthority.Read(ctx, tx, triggerauthority.Scope{ProjectID: r.ProjectID, Environment: r.Environment, FunctionID: r.FunctionID, ExecutionID: out.ID}); err != nil {
		return Execution{}, ErrUnavailable
	}
	return out, nil
}
