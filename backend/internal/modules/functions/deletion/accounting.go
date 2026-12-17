package deletion

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
	"time"
)

// ObjectDeleter is implemented by the real private gateway.Store.Delete. Success
// must include durable old-ID revocation/key/backup policy, not queued removal.
type ObjectDeleter interface {
	Delete(context.Context, buildplane.ObjectSpec) error
}
type ErasureSigner interface {
	Sign(context.Context, string, []byte) (buildplane.Signed, error)
}

// GatewayErasureProvider adapts qualified immutable gateway deletion to exact
// function snapshot receipts. No default gateway/signer or permissive receipt
// issuer is installed. Store authenticates drain before invoking this provider.
type GatewayErasureProvider struct {
	Gateway ObjectDeleter
	Signer  ErasureSigner
}

func (p GatewayErasureProvider) Prove(ctx context.Context, s Snapshot) (SignedProof, error) {
	if p.Gateway == nil || p.Signer == nil {
		return SignedProof{}, ErrPending
	}
	for _, o := range s.Objects {
		if o.Retain {
			continue
		}
		if e := p.Gateway.Delete(ctx, buildplane.ObjectSpec{ID: o.ID, ProjectID: s.ProjectID, Environment: s.Environment, Kind: o.Kind, SHA256: o.SHA256, SizeBytes: o.SizeBytes, StorageKey: o.StorageKey}); e != nil {
			return SignedProof{}, ErrPending
		}
	}
	raw, _ := json.Marshal(s)
	now := time.Now().UTC()
	body, _ := json.Marshal(Proof{SnapshotSHA256: digest(raw), IssuedAt: now.Add(-time.Second), ExpiresAt: now.Add(time.Minute)})
	signed, e := p.Signer.Sign(ctx, "superso.functions.function-erased/1", body)
	if e != nil || !bytes.Equal(signed.Payload, body) {
		return SignedProof{}, ErrPending
	}
	return SignedProof{KeyID: signed.KeyID, Payload: signed.Payload, Signature: signed.Signature}, nil
}

type ledgerErasure struct {
	snapshot Snapshot
	proof    SignedProof
	keys     map[string]ed25519.PublicKey
	targets  map[uuid.UUID]bool
}

func (v ledgerErasure) Verify(ctx context.Context, tx *sql.Tx, scope accounting.Scope, objects []accounting.Object, raw []byte) (string, error) {
	canonical, _ := json.Marshal(v.proof)
	if !bytes.Equal(raw, canonical) || scope.ProjectID != v.snapshot.ProjectID || scope.Environment != v.snapshot.Environment || len(objects) != len(v.targets) {
		return "", ErrPending
	}
	expected := map[uuid.UUID]Object{}
	for _, o := range v.snapshot.Objects {
		if !o.Retain && v.targets[o.ID] {
			expected[o.ID] = o
		}
	}
	for _, o := range objects {
		want, ok := expected[o.ID]
		if !ok || o.Kind != want.Kind || o.SHA256 != want.SHA256 || o.SizeBytes != want.SizeBytes || o.StorageKey != want.StorageKey || o.State != want.State {
			return "", ErrPending
		}
		delete(expected, o.ID)
	}
	if len(expected) != 0 {
		return "", ErrPending
	}
	var now time.Time
	if e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return "", e
	}
	if verifyProof(v.proof, v.keys, "superso.functions.function-erased/1", v.snapshot, now) != nil {
		return "", ErrPending
	}
	return digest(canonical), nil
}
func (s *Store) releaseLedger(ctx context.Context, tx *sql.Tx, snapshot Snapshot, proof SignedProof) (func() error, error) {
	scope := accounting.Scope{ProjectID: snapshot.ProjectID, Environment: snapshot.Environment}
	ledger := accounting.Ledger{}
	fresh := []uuid.UUID{}
	targets := map[uuid.UUID]bool{}
	groups := map[string][]uuid.UUID{}
	for _, o := range snapshot.Objects {
		if o.Retain {
			continue
		}
		charge, e := ledger.Inspect(ctx, tx, scope, o.ID)
		if e != nil {
			return nil, e
		}
		if charge.State == "released" {
			if !charge.ReleaseEvidence.Valid {
				return nil, ErrPending
			}
			groups[charge.ReleaseEvidence.String] = append(groups[charge.ReleaseEvidence.String], o.ID)
		} else {
			fresh = append(fresh, o.ID)
			targets[o.ID] = true
		}
	}
	if len(fresh) > 0 {
		ledger.Erasures = ledgerErasure{snapshot: cloneSnapshot(snapshot), proof: proof, keys: s.ErasureKeys, targets: targets}
		raw, _ := json.Marshal(proof)
		if _, e := ledger.ReleaseErased(ctx, tx, scope, fresh, raw); e != nil {
			return nil, e
		}
		evidence := digest(raw)
		groups[evidence] = append(groups[evidence], fresh...)
	}
	return func() error {
		for evidence, ids := range groups {
			if e := ledger.FinalizeUnreferenced(ctx, tx, scope, ids, evidence); e != nil {
				return e
			}
		}
		return nil
	}, nil
}
