package custody

import (
	"context"
	"database/sql"
	"io"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/buildplane"
)

type recoveryRealtimePolicyMAC struct{ broker.OperationFingerprints }

func (m recoveryRealtimePolicyMAC) Fingerprint(ctx context.Context, tx *sql.Tx, scope broker.Scope, key string, raw []byte) (string, string, error) {
	id, hash, err := m.OperationFingerprints.Fingerprint(ctx, tx, scope, key, raw)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE rt_settings SET rate_limit_per_sec=rate_limit_per_sec+1 WHERE project_id=$1`, scope.Job.ProjectID)
	}
	return id, hash, err
}

func TestRecoveryRealtimeMACCannotCommitStillValidNativePolicy(t *testing.T) {
	f, publisher, request := realtimePipelineFixture(t)
	f.runtime.Fingerprints = recoveryRealtimePolicyMAC{f.runtime.Fingerprints}
	out, err := f.call(request)
	defer clear(out.Output)
	if err == nil || len(out.Output) != 0 || publisher.publications != 0 {
		t.Fatal("changed native policy crossed MAC admission fence", err)
	}
	var original bool
	if err := f.base.s.DB.QueryRow(`SELECT rate_limit_per_sec=10 AND NOT EXISTS(SELECT 1 FROM functions_service_operations WHERE execution_id=$2) AND NOT EXISTS(SELECT 1 FROM functions_idempotency WHERE project_id=$1 AND operation='internal_realtime_publish_rate') FROM rt_settings WHERE project_id=$1`, f.base.scope.Principal.ProjectID, f.base.execution.ID).Scan(&original); err != nil || !original {
		t.Fatal("MAC callback committed native policy or initiation/rate", original, err)
	}
}

type recoveryRealtimePutPolicy struct {
	buildplane.Gateway
	project uuid.UUID
}

func (g recoveryRealtimePutPolicy) Put(ctx context.Context, spec buildplane.ObjectSpec, input io.Reader) (buildplane.Signed, error) {
	receipt, err := g.Gateway.Put(ctx, spec, input)
	if err != nil {
		return receipt, err
	}
	access, ok := CurrentAccess(ctx)
	if !ok {
		return receipt, ErrUnavailable
	}
	_, err = access.Transaction.ExecContext(ctx, `UPDATE rt_settings SET max_message_size_kb=32 WHERE project_id=$1`, g.project)
	return receipt, err
}

func TestRecoveryRealtimeResponsePutCannotCommitStillValidNativePolicy(t *testing.T) {
	f, publisher, request := realtimePipelineFixture(t)
	objects := *f.base.s.Objects
	objects.Gateway = recoveryRealtimePutPolicy{objects.Gateway, f.base.scope.Principal.ProjectID}
	f.runtime.Results = &BrokerResults{DB: f.base.s.DB, Objects: &objects}
	for attempt := 0; attempt < 2; attempt++ {
		out, err := f.call(request)
		defer clear(out.Output)
		if err == nil || len(out.Output) != 0 || publisher.publications != 1 {
			t.Fatal("native policy drift escaped publication fence or retried enqueue", err)
		}
	}
	var preserved bool
	if err := f.base.s.DB.QueryRow(`SELECT max_message_size_kb=64 AND (SELECT count(*)=1 AND bool_and(state='uncertain' AND response_settled_at IS NULL AND result_object_id IS NULL AND response_reserved_bytes>0) FROM functions_service_operations WHERE execution_id=$2) AND (SELECT sum(total_broadcasts)=1 FROM rt_usage_daily WHERE project_id=$1) AND (SELECT jsonb_array_length(response_metadata->'admissions')=1 FROM functions_idempotency WHERE project_id=$1 AND operation='internal_realtime_publish_rate') FROM rt_settings WHERE project_id=$1`, f.base.scope.Principal.ProjectID, f.base.execution.ID).Scan(&preserved); err != nil || !preserved {
		t.Fatal("native policy/rate/usage/uncertainty was not preserved", preserved, err)
	}
}
