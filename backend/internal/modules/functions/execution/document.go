package execution

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

// DocumentProof binds the minimal producer projection and its independently
// charged encrypted input to the original logical execution.
type DocumentProof struct {
	Schema                                                                                                                                        string
	ProjectID, FunctionID, TriggerID, DeliveryID, EventID, ResourceID, DeploymentID, ConfigurationID, ExecutionID, JobID, ReservationID, ObjectID uuid.UUID
	Environment, PayloadSHA, SnapshotSHA, InputSHA, Binding, KeyID, MAC                                                                           string
	TriggerRevision, PolicyEpoch                                                                                                                  int64
	InputBytes                                                                                                                                    int
	Deadline, OccurredAt                                                                                                                          time.Time
}

func (p DocumentProof) request() TriggerRequest {
	return TriggerRequest{ProjectID: p.ProjectID, FunctionID: p.FunctionID, Environment: p.Environment, TriggerID: p.TriggerID, DeliveryID: p.DeliveryID, EventID: p.EventID, Revision: p.TriggerRevision}
}

func (p DocumentProof) Snapshot(ctx context.Context, tx *sql.Tx) (string, error) {
	return producerSnapshot(ctx, tx, TriggerIdentity{Request: p.request(), DeploymentID: p.DeploymentID, ConfigurationID: p.ConfigurationID}, p.ObjectID, false)
}

func (p DocumentProof) Current(ctx context.Context, tx *sql.Tx) (DeploymentAuthority, error) {
	a, e := triggerDeployment(ctx, tx, p.ProjectID, p.Environment, p.FunctionID)
	if e != nil || a.PolicyEpoch != p.PolicyEpoch || a.DeploymentID != p.DeploymentID || a.ConfigurationID != p.ConfigurationID {
		return DeploymentAuthority{}, ErrUnavailable
	}
	a.DeadlineAt = p.Deadline
	return a, nil
}

func PrepareDocument(ctx context.Context, tx *sql.Tx, p DocumentProof, extra int64) (DocumentProof, error) {
	a, e := prepareProducer(ctx, tx, p.request(), p.PolicyEpoch, p.InputBytes, extra)
	if e != nil {
		return DocumentProof{}, e
	}
	p.Deadline, p.DeploymentID, p.ConfigurationID = a.DeadlineAt, a.DeploymentID, a.ConfigurationID
	p.ExecutionID, p.JobID, p.ReservationID = uuid.New(), uuid.New(), uuid.New()
	return p, nil
}
func (p DocumentProof) CommitGraph(ctx context.Context, tx *sql.Tx) (Execution, error) {
	a, e := p.Current(ctx, tx)
	if e != nil {
		return Execution{}, e
	}
	seed, e := json.Marshal(p)
	if e != nil {
		return Execution{}, ErrUnavailable
	}
	if err := commitProducerGraph(ctx, tx, p.request(), a, p.ExecutionID, p.ObjectID, p.JobID, p.ReservationID, seed, true); err != nil {
		return Execution{}, err
	}
	return scan(tx.QueryRowContext(ctx, `SELECT `+columns+` FROM functions_executions WHERE id=$1`, p.ExecutionID))
}
