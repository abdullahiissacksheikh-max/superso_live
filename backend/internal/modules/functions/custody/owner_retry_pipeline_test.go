package custody

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/nativeauth"
)

// Actual encrypted input and native admission/terminal/ledger operations; the
// host, artifact/runtime qualification, metering and physical stop are SIMULATED.
type retryCipherQualification struct{}

func (retryCipherQualification) Authorize(ctx context.Context, tx *sql.Tx, p execution.Principal, op string) error {
	return (nativeauth.Authority{}).Authorize(ctx, tx, p, op)
}
func (retryCipherQualification) Qualify(context.Context, *sql.Tx, execution.Principal, execution.DeploymentAuthority) error {
	return nil
}

func TestOwnerRetryRetainsActualEncryptedInputAndCurrentCipherPolicy(t *testing.T) {
	f := setupResult(t)
	ctx := context.Background()
	db := f.s.DB
	if _, e := db.Exec(`UPDATE functions_configurations SET invocation_policy='{"mode":"authenticated","allowed_key_ids":[],"max_per_minute":60}' WHERE id=$1`, f.configuration); e != nil {
		t.Fatal(e)
	}
	// The synthetic runtime fixture has a zero-byte metadata artifact. Establish
	// its native known zero charge; this does not qualify any artifact bytes.
	var artifact uuid.UUID
	if e := db.QueryRow(`SELECT v.object_id FROM functions_versions v JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$1`, f.deployment).Scan(&artifact); e != nil {
		t.Fatal(e)
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	sc := accounting.Scope{ProjectID: f.scope.Principal.ProjectID, Environment: f.scope.Principal.Environment}
	ledger := accounting.Ledger{}
	if _, e = tx.Exec(`UPDATE functions_objects SET storage_charge_state='uncharged',storage_charged_bytes=0 WHERE id=$1`, artifact); e != nil {
		t.Fatal(e)
	}
	h, e := ledger.ReserveDirect(ctx, tx, sc, 0)
	if e == nil {
		e = ledger.ChargeDirect(ctx, tx, h, artifact)
	}
	if e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	body := json.RawMessage(`{"retained":9007199254740993}`)
	tx, e = db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	fp, e := f.s.Fingerprint(ctx, tx, f.scope, "", body)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := f.s.Plan(ctx, tx, f.scope, digest(body), int64(len(body)))
	if e != nil {
		t.Fatal(e)
	}
	a := execution.AuthorizedInput{Scope: f.scope, ObjectID: plan.ObjectID, DeploymentID: f.deployment, ConfigurationID: f.configuration, PolicyEpoch: 0, IdempotencyKey: uuid.New(), Fingerprint: fp, InputSHA256: digest(body), PlaintextBytes: len(body), NewBytes: plan.NewBytes, DeadlineAt: time.Now().Add(30 * time.Second)}
	if _, e = f.s.Publish(ctx, tx, a, body); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`UPDATE functions_executions SET input_object_id=$2 WHERE id=$1`, f.execution.ID, a.ObjectID); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	f.claim(t)
	finish := f.finish(`null`)
	finish.Outcome = "failed"
	finish.Output = nil
	finish.ErrorCode = "USER_ERROR"
	if ack, e := f.engine.Complete(ctx, f.peer, f.lease.JobID, finish); e != nil || !ack.Accepted {
		t.Fatal("physical source completion", e)
	}
	s := &execution.Store{DB: db, Authority: retryCipherQualification{}, InputPublisher: f.s}
	req := execution.OwnerRetry{FunctionID: f.scope.FunctionID, ExecutionID: f.execution.ID, IdempotencyKey: uuid.New(), AcknowledgeDuplicateRisk: true}
	first, e := s.RetryOwner(ctx, f.scope.Principal, req)
	if e != nil {
		t.Fatal("actual encrypted retry", e)
	}
	again, e := s.RetryOwner(ctx, f.scope.Principal, req)
	if e != nil || again.Execution.ID != first.Execution.ID {
		t.Fatal("retry resubmitted or failed", e)
	}
	var exact bool
	e = db.QueryRow(`SELECT (SELECT count(*) FROM functions_objects WHERE kind='input')=1 AND storage_bytes=$2 AND reserved_storage_bytes=1310720 AND (SELECT input_object_id=$3 AND retry_of=$4 FROM functions_executions WHERE id=$5) FROM functions_quotas WHERE project_id=$1`, sc.ProjectID, len(body), a.ObjectID, f.execution.ID, first.Execution.ID).Scan(&exact)
	if e != nil || !exact {
		t.Fatal("retained input was republished or charged", e)
	}
	f.keys.revoked.Store(true)
	req.IdempotencyKey = uuid.New()
	if _, e = s.RetryOwner(ctx, f.scope.Principal, req); e == nil {
		t.Fatal("current cipher revocation admitted retry")
	}
	var n int
	if e = db.QueryRow(`SELECT count(*) FROM functions_executions WHERE project_id=$1`, sc.ProjectID).Scan(&n); e != nil || n != 2 {
		t.Fatal("failed cipher created another execution", e)
	}
}
