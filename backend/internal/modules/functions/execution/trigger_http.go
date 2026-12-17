package execution

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	h "superso.io/core/internal/modules/functions/httpingress"
	"time"
)

// HTTPProof is independent of schedule v1. The input MAC authenticates all
// identities, including the original raw digest and the canonical input digest.
type HTTPProof struct {
	Schema                                                                                          string
	Scope                                                                                           h.SecretScope
	DeliveryID, EventID, DeploymentID, ConfigurationID, ExecutionID, JobID, ReservationID, ObjectID uuid.UUID
	Deadline                                                                                        time.Time
	InputBytes                                                                                      int
	RawSHA, InputSHA, Binding, KeyID, MAC                                                           string
}

func (p HTTPProof) request() TriggerRequest {
	s := p.Scope
	return TriggerRequest{ProjectID: s.ProjectID, Environment: s.Environment, FunctionID: s.FunctionID, TriggerID: s.TriggerID, DeliveryID: p.DeliveryID, EventID: p.EventID, Revision: s.TriggerRevision}
}

// HTTPSnapshot shares bounded native data capture only. It does not invoke
// schedule authority or grant execution authority.
func (p HTTPProof) Snapshot(ctx context.Context, tx *sql.Tx) (string, error) {
	return producerSnapshot(ctx, tx, TriggerIdentity{Request: p.request(), DeploymentID: p.DeploymentID, ConfigurationID: p.ConfigurationID}, p.ObjectID, false)
}

func (p HTTPProof) Current(ctx context.Context, tx *sql.Tx) (DeploymentAuthority, error) {
	s := p.Scope
	a, e := triggerDeployment(ctx, tx, s.ProjectID, s.Environment, s.FunctionID)
	if e != nil || a.PolicyEpoch != s.FunctionPolicyEpoch || a.DeploymentID != p.DeploymentID || a.ConfigurationID != p.ConfigurationID {
		return DeploymentAuthority{}, ErrUnavailable
	}
	a.DeadlineAt = p.Deadline
	return a, nil
}

// PrepareHTTP debits normal trigger rates only inside a new delivery transaction.
func PrepareHTTP(ctx context.Context, tx *sql.Tx, p HTTPProof, extra int64) (HTTPProof, error) {
	a, e := prepareProducer(ctx, tx, p.request(), p.Scope.FunctionPolicyEpoch, p.InputBytes, extra)
	if e != nil {
		return HTTPProof{}, e
	}
	p.Deadline = a.DeadlineAt
	p.DeploymentID, p.ConfigurationID = a.DeploymentID, a.ConfigurationID
	p.ExecutionID, p.JobID, p.ReservationID = uuid.New(), uuid.New(), uuid.New()
	return p, nil
}

// CommitGraph creates a fresh execution, job, reservation and proof only from
// this pending delivery. The caller owns commit and the final auth recheck.
func (p HTTPProof) CommitGraph(ctx context.Context, tx *sql.Tx) error {
	a, err := p.Current(ctx, tx)
	if err != nil {
		return err
	}
	seed, err := json.Marshal(p)
	if err != nil {
		return ErrUnavailable
	}
	return commitProducerGraph(ctx, tx, p.request(), a, p.ExecutionID, p.ObjectID, p.JobID, p.ReservationID, seed, false)
}

func commitProducerGraph(ctx context.Context, tx *sql.Tx, s TriggerRequest, a DeploymentAuthority, exec, object, job, reservationID uuid.UUID, seed []byte, document bool) error {
	budget, err := expectedReservation(a.Configuration.Limits, a.Configuration.RetryPolicy)
	if err != nil {
		return err
	}
	if err = admissionCapacity(ctx, tx, s.ProjectID, budget, 0); err != nil {
		return err
	}
	b, err := json.Marshal(budget)
	if err != nil {
		return ErrUnavailable
	}
	link := `d AS(UPDATE functions_deliveries SET http_execution_id=(SELECT id FROM e),state='admitted',attempts=1,updated_at=clock_timestamp(),http_admission_proof=$10::jsonb
 WHERE id=$11 AND project_id=$2 AND environment=$3 AND state='pending' AND execution_id IS NULL AND http_execution_id IS NULL RETURNING id)
`
	action := "trigger.http.admit"
	if document {
		link = `d AS(UPDATE functions_deliveries SET document_execution_id=(SELECT id FROM e),state='admitted',attempts=attempts+1,next_attempt_at=NULL,updated_at=clock_timestamp(),document_admission_proof=$10::jsonb
 WHERE id=$11 AND project_id=$2 AND environment=$3 AND state='pending' AND execution_id IS NULL AND http_execution_id IS NULL AND document_execution_id IS NULL RETURNING id)`
		action = "trigger.document.admit"
	}
	var ok bool
	err = tx.QueryRowContext(ctx, `WITH e AS (
 INSERT INTO functions_executions(id,project_id,environment,function_id,deployment_id,actor_type,state,input_object_id,deadline_at,created_at,updated_at)
 VALUES($1,$2,$3,$4,$5,'trigger','queued',$6,$7,clock_timestamp(),clock_timestamp()) RETURNING *),
 j AS(INSERT INTO functions_jobs(id,project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at,created_at,updated_at) SELECT $12,project_id,environment,'execution',function_id,id,'queued',clock_timestamp(),deadline_at,clock_timestamp(),clock_timestamp() FROM e RETURNING id),
 r AS(INSERT INTO functions_reservations(id,project_id,environment,execution_id,kind,budget,expires_at,created_at,updated_at) SELECT $13,project_id,environment,id,'execution',$8::jsonb,deadline_at,clock_timestamp(),clock_timestamp() FROM e RETURNING id),
 q AS(UPDATE functions_quotas SET queued=queued+1,reserved_storage_bytes=reserved_storage_bytes+$9,updated_at=clock_timestamp() WHERE project_id=$2 RETURNING id),
 `+link+`
 SELECT (SELECT count(*) FROM j)=1 AND (SELECT count(*) FROM r)=1 AND (SELECT count(*) FROM q)=1 AND (SELECT count(*) FROM d)=1`, exec, s.ProjectID, s.Environment, s.FunctionID, a.DeploymentID, object, a.DeadlineAt, string(b), budget.StorageBytes, string(seed), s.DeliveryID, job, reservationID).Scan(&ok)
	if err != nil || !ok {
		return ErrUnavailable
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata) VALUES($1,$2,$3,'trigger',$7,$4,$5,'succeeded',jsonb_build_object('delivery_id',$6::text))`, s.ProjectID, s.Environment, s.TriggerID.String(), exec, uuid.New(), s.DeliveryID, action)
	if err != nil {
		return ErrUnavailable
	}
	return nil
}

func prepareProducer(ctx context.Context, tx *sql.Tx, s TriggerRequest, epoch int64, n int, extra int64) (DeploymentAuthority, error) {
	a, e := triggerDeployment(ctx, tx, s.ProjectID, s.Environment, s.FunctionID)
	if e != nil || a.PolicyEpoch != epoch || extra != 0 && extra != int64(n) {
		return DeploymentAuthority{}, ErrUnavailable
	}
	budget, e := expectedReservation(a.Configuration.Limits, a.Configuration.RetryPolicy)
	if e != nil {
		return DeploymentAuthority{}, e
	}
	if e = admissionCapacity(ctx, tx, s.ProjectID, budget, extra); e != nil {
		return DeploymentAuthority{}, e
	}
	if e = triggerRates(ctx, tx, s, a.Configuration.InvocationPolicy.MaxPerMinute); e != nil {
		return DeploymentAuthority{}, e
	}
	var now time.Time
	if tx.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&now) != nil {
		return DeploymentAuthority{}, ErrUnavailable
	}
	a.DeadlineAt = now.UTC().Add(time.Duration(a.Configuration.Limits.DeadlineSeconds) * time.Second)
	return a, nil
}
