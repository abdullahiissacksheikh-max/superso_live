package custody

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Actual native physical Claim, direct SQL response holds and management gateway
// AES-GCM bytes run. Host/runtime/physical quota/key policy are SIMULATED only.
type brokerCipherFixture struct {
	base  resultFixture
	scope broker.Scope
	store *BrokerResults
}

func setupBrokerCipher(t *testing.T) brokerCipherFixture {
	t.Helper()
	f := setupResult(t)
	f.claim(t)
	db := f.s.DB
	var exists bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_name='functions_service_operations' AND column_name='response_reserved_bytes')`).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if !exists {
		raw, err := os.ReadFile("../migrations/009_broker_response_holds.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(string(raw)); err != nil {
			t.Fatal(err)
		}
	}
	out := brokerCipherFixture{base: f, store: &BrokerResults{DB: db, Objects: f.s.Objects}}
	proof := workerengine.Proof{LeaseID: f.lease.LeaseID, Generation: f.lease.Generation, LeaseToken: f.lease.LeaseToken}
	err := f.engine.WithObjectAuthority(context.Background(), f.peer, f.lease.JobID, proof, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		var revision int64
		var hash string
		if err := tx.QueryRowContext(ctx, `SELECT revision,content_hash FROM functions_configurations WHERE id=$1`, j.ConfigurationID).Scan(&revision, &hash); err != nil {
			return err
		}
		now, err := clock(ctx, tx)
		if err != nil {
			return err
		}
		c := brokercap.Claims{Version: brokercap.Version, KeyID: "fixture", Issuer: "fixture", Audience: brokercap.Audience, TokenID: uuid.New(), IssuedAt: now.UTC(), ExpiresAt: l.ExpiresAt.UTC(), WorkerID: f.peer.ID, Pool: "execution", CertificateFingerprint: f.peer.CertificateFingerprint, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, DeploymentID: *j.DeploymentID, ConfigurationID: *j.ConfigurationID, ConfigurationRevision: revision, ExecutionID: *j.ExecutionID, AttemptID: *l.ExecutionAttemptID, JobID: j.ID, LeaseID: l.LeaseID, Generation: l.Generation, PolicyEpoch: j.PolicyEpoch, RuntimeID: j.RuntimeID, VersionID: *j.VersionID, ArtifactID: *j.ArtifactID, ActorType: j.ActorType, ConfigurationSHA256: hash, GrantsSHA256: strings.Repeat("a", 64), PolicySHA256: strings.Repeat("b", 64), MaxCalls: 100, MaxOutstanding: 8, MaxRequestBytes: 64 << 10, MaxResponseBytes: 256 << 10}
		// Match the approved native capability callback: no raw token in scope.
		l.LeaseToken = ""
		out.scope = broker.Scope{Peer: f.peer, Job: j, Lease: l, Claims: c, MaxResponseBytes: 4096}
		init := accounting.BrokerInitiation{Scope: accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}, ID: uuid.New(), ExecutionID: *j.ExecutionID, AttemptID: *l.ExecutionAttemptID, OperationID: uuid.New(), ConfigurationID: *j.ConfigurationID, LeaseID: l.LeaseID, Generation: l.Generation, Service: "database", Action: "database.document.get", Resource: "database/collections/items/documents/id", RequestHash: strings.Repeat("c", 64), FingerprintKeyID: "operation-fixture", MaxResponseBytes: 4096}
		ledger := accounting.Ledger{}
		if err := ledger.ReserveBrokerResponse(ctx, tx, init); err != nil {
			return err
		}
		out.scope.Operation, err = ledger.InspectBrokerOperation(ctx, tx, init.Scope, init.ID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func (f brokerCipherFixture) withCurrent(t *testing.T, fn func(context.Context, *sql.Tx, broker.Scope) error) error {
	t.Helper()
	p := workerengine.Proof{LeaseID: f.base.lease.LeaseID, Generation: f.base.lease.Generation, LeaseToken: f.base.lease.LeaseToken}
	return f.base.engine.WithObjectAuthority(context.Background(), f.base.peer, f.base.lease.JobID, p, func(ctx context.Context, tx *sql.Tx, _ workerengine.Job, _ workerengine.Lease) error {
		scope := f.scope
		var err error
		scope.Operation, err = (accounting.Ledger{}).InspectBrokerOperation(ctx, tx, scope.Operation.Scope, scope.Operation.ID)
		if err != nil {
			return err
		}
		return fn(ctx, tx, scope)
	})
}
func TestBrokerResponseActualCipherAndDurableDirectSettlement(t *testing.T) {
	f := setupBrokerCipher(t)
	raw := json.RawMessage(`{"safe":"broker-cipher-fixture","integer":9007199254740993}`)
	var id uuid.UUID
	if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		var err error
		id, err = f.store.PublishBrokerResult(ctx, tx, s, raw)
		return err
	}); err != nil {
		t.Fatal("actual cipher publish", err)
	}
	if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		b, err := f.store.ReadBrokerResult(ctx, tx, s)
		defer clear(b)
		want, _ := canonical(raw)
		defer clear(want)
		if err == nil && string(b) != string(want) {
			t.Error("known projection changed")
		}
		return err
	}); err != nil {
		t.Fatal("known cipher replay", err)
	}
	var used, reserved, consumed int64
	var valid bool
	if err := f.base.s.DB.QueryRow(`SELECT q.storage_bytes,q.reserved_storage_bytes,o.response_consumed_bytes,o.result_object_id=$2 AND o.response_settled_at IS NOT NULL AND o.state='succeeded' AND obj.storage_charge_origin='direct' AND obj.storage_charge_ref=o.id FROM functions_service_operations o JOIN functions_quotas q ON q.project_id=o.project_id JOIN functions_objects obj ON obj.id=o.result_object_id WHERE o.id=$1`, f.scope.Operation.ID, id).Scan(&used, &reserved, &consumed, &valid); err != nil || !valid || used != int64(len(raw)) || consumed != used || reserved != 1310720 {
		t.Fatal("separate native direct/terminal accounting", used, reserved, consumed, valid, err)
	}
	// Real cipher corruption cannot turn a known receipt into a replay response.
	if err := filepath.Walk(f.base.root, func(p string, i os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if strings.HasSuffix(p, ".object") {
			if e = os.Chmod(p, 0600); e != nil {
				return e
			}
			return os.WriteFile(p, []byte("owned deliberately corrupt broker cipher"), 0600)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		b, err := f.store.ReadBrokerResult(ctx, tx, s)
		if len(b) > 0 {
			clear(b)
			t.Error("corrupt cipher returned bytes")
		}
		return err
	}); err == nil {
		t.Fatal("corrupt known result accepted")
	}
}
func TestBrokerResponsePostCipherMetadataDriftKeepsCommittedIntentHold(t *testing.T) {
	f := setupBrokerCipher(t)
	clean := f.store.Objects
	o := *f.store.Objects
	o.Gateway = resultMutatingGateway{o.Gateway}
	f.store.Objects = &o
	// A NEW broker result is not opened in its creating transaction any more
	// (committed-only observer rule), so the mutating Open is unreachable on
	// publication: settlement succeeds and the object metadata is unchanged.
	if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		_, err := f.store.PublishBrokerResult(ctx, tx, s, json.RawMessage(`null`))
		return err
	}); err != nil {
		t.Fatal("new broker result publication", err)
	}
	var unchanged bool
	if err := f.base.s.DB.QueryRow(`SELECT count(*)=1 AND bool_and(storage_key NOT LIKE '%-changed') FROM functions_objects WHERE kind='result'`).Scan(&unchanged); err != nil || !unchanged {
		t.Fatal("publication opened its new result", unchanged, err)
	}
	// The committed read still opens: post-cipher drift is refused and rolled
	// back, and the committed settlement stays readable.
	if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		b, err := f.store.ReadBrokerResult(ctx, tx, s)
		if len(b) > 0 {
			clear(b)
			t.Error("drifted read returned bytes")
		}
		return err
	}); err == nil {
		t.Fatal("postIO metadata drift accepted on committed read")
	}
	f.store.Objects = clean
	var settled bool
	if err := f.base.s.DB.QueryRow(`SELECT o.state='succeeded' AND o.response_settled_at IS NOT NULL AND o.result_object_id IS NOT NULL FROM functions_service_operations o WHERE o.id=$1`, f.scope.Operation.ID).Scan(&settled); err != nil || !settled {
		t.Fatal("failed read changed committed settlement", err)
	}
	if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		b, err := f.store.ReadBrokerResult(ctx, tx, s)
		clear(b)
		return err
	}); err != nil {
		t.Fatal("committed result unreadable after refused drift", err)
	}
}
func TestBrokerResponseCurrentExpiryPolicyAndSizeDenyBeforePublication(t *testing.T) {
	for _, mode := range []string{"expired", "epoch", "limit", "keys"} {
		t.Run(mode, func(t *testing.T) {
			f := setupBrokerCipher(t)
			switch mode {
			case "expired":
				f.scope.Claims.ExpiresAt = time.Now().Add(-time.Second).UTC()
			case "epoch":
				f.scope.Claims.PolicyEpoch++
			case "limit":
				f.scope.MaxResponseBytes = 2
			case "keys":
				f.base.keys.revoked.Store(true)
			}
			if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
				_, err := f.store.PublishBrokerResult(ctx, tx, s, json.RawMessage(`null`))
				return err
			}); err == nil {
				t.Fatal("unauthorized result publication", mode)
			}
		})
	}
}
