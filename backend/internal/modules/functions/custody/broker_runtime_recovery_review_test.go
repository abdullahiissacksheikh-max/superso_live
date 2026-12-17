package custody

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"io"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/buildplane"
	"testing"
)

// Real owned PostgreSQL/AES/native Rules; physical/host policy is simulated.
type recoveryBrokerFingerprintMutation struct{ broker.OperationFingerprints }

func (m recoveryBrokerFingerprintMutation) Fingerprint(ctx context.Context, tx *sql.Tx, s broker.Scope, key string, raw []byte) (string, string, error) {
	id, hash, e := m.OperationFingerprints.Fingerprint(ctx, tx, s, key, raw)
	if e != nil {
		return id, hash, e
	}
	_, e = tx.ExecContext(ctx, `UPDATE functions_configurations SET environment_variables='{"REVIEW_MUTATION":"unexpected"}' WHERE id=$1`, s.Job.ConfigurationID)
	return id, hash, e
}
func TestRecoveryBrokerFingerprintCannotCommitNativeConfigMutation(t *testing.T) {
	f := setupBrokerPipeline(t, "service", 4096)
	f.runtime.Fingerprints = recoveryBrokerFingerprintMutation{f.runtime.Fingerprints}
	req := f.request("database.document.create", "review-config-callback", `{"data":{"safe":true}}`)
	out, e := f.call(req)
	defer clear(out.Output)
	if e == nil || len(out.Output) != 0 {
		t.Error("mutating key callback was accepted")
	}
	var unchanged bool
	if e = f.base.s.DB.QueryRow(`SELECT environment_variables='{}'::jsonb FROM functions_configurations WHERE id=$1`, f.base.configuration).Scan(&unchanged); e != nil {
		t.Fatal(e)
	}
	if !unchanged {
		t.Error("key callback committed corrupt native configuration")
	}
	var intents int
	if e = f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_service_operations WHERE execution_id=$1`, f.base.execution.ID).Scan(&intents); e != nil {
		t.Fatal(e)
	}
	if intents != 0 {
		t.Error("failed immutable authority check committed an effect intent", intents)
	}
}

type recoveryBrokerCipherConfigMutation struct {
	buildplane.Gateway
	configuration uuid.UUID
}

func (m recoveryBrokerCipherConfigMutation) Open(ctx context.Context, s buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	body, receipt, e := m.Gateway.Open(ctx, s)
	if e != nil {
		return body, receipt, e
	}
	access, ok := CurrentAccess(ctx)
	if !ok {
		body.Close()
		return nil, receipt, ErrUnavailable
	}
	if _, e = access.Transaction.ExecContext(ctx, `UPDATE functions_configurations SET environment_variables='{"REVIEW_MUTATION":"unexpected"}' WHERE id=$1`, m.configuration); e != nil {
		body.Close()
		return nil, receipt, e
	}
	return body, receipt, nil
}
func TestRecoveryBrokerCachedCipherCannotCommitNativeConfigMutation(t *testing.T) {
	f := setupBrokerPipeline(t, "service", 4096)
	req := f.request("database.document.create", "review-cached-cipher", `{"data":{"safe":true}}`)
	first, e := f.call(req)
	if e != nil {
		t.Fatal(e)
	}
	clear(first.Output)
	objects := *f.base.s.Objects
	objects.Gateway = recoveryBrokerCipherConfigMutation{objects.Gateway, f.base.configuration}
	f.runtime.Results = &BrokerResults{DB: f.base.s.DB, Objects: &objects}
	out, e := f.call(req)
	defer clear(out.Output)
	if e == nil || len(out.Output) != 0 {
		t.Error("cached result escaped after current config mutation")
	}
	var unchanged bool
	if e = f.base.s.DB.QueryRow(`SELECT environment_variables='{}'::jsonb FROM functions_configurations WHERE id=$1`, f.base.configuration).Scan(&unchanged); e != nil {
		t.Fatal(e)
	}
	if !unchanged {
		t.Error("cipher callback committed corrupt native configuration")
	}
}
