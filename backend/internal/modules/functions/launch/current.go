package launch

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// Challenge is a single-use request from the local launcher. No lease token
// leaves the authenticated worker/control channel.
type Challenge struct {
	w.Proof
	Random []byte `json:"random"`
	Seal   []byte `json:"seal"`
	Final  bool   `json:"final"`
}
type Confirmation struct {
	KeyID     string
	Signature []byte
}

func confirmation(job, lease uuid.UUID, generation, epoch int64, certificate string, random []byte) []byte {
	b, _ := json.Marshal([]any{job, lease, generation, epoch, certificate, random})
	return append([]byte("superso.functions.current-launch/1\x00"), b...)
}
func (i *Issuer) Confirm(ctx context.Context, p w.Peer, id uuid.UUID, r Challenge) (Confirmation, error) {
	var out Confirmation
	if i == nil || i.Engine == nil || len(i.Key) != ed25519.PrivateKeySize || i.KeyID == "" || len(r.Random) != 32 || len(r.Seal) != 64 {
		return out, w.ErrInvalid
	}
	e := i.Engine.WithObjectAuthority(ctx, p, id, r.Proof, func(ctx context.Context, tx *sql.Tx, j w.Job, l w.Lease) error {
		if j.ID != id || j.Kind != p.Pool || l.LeaseID != r.LeaseID || l.Generation != r.Generation {
			return w.ErrStale
		}
		if r.Final {
			// The lease UUID is unique per generation. Losing the reply never
			// releases this fence. The expired lease must be reconciled normally.
			identity, _ := json.Marshal([]any{p.ID, p.CertificateFingerprint, id, l.LeaseID, l.Generation, r.Seal})
			res, e := tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,expires_at)
 VALUES($1,$2,$3,'launch.consume.v1',$4,$5,$6,clock_timestamp()+interval '24 hours') ON CONFLICT DO NOTHING`,
				j.ProjectID, j.Environment, artifact.Digest([]byte("superso.functions.launcher/1")), j.FunctionID, l.LeaseID, artifact.Digest(identity))
			if e != nil {
				return w.ErrUnavailable
			}
			if n, e := res.RowsAffected(); e != nil || n != 1 {
				return w.ErrStale
			}
		}
		out = Confirmation{i.KeyID, ed25519.Sign(i.Key, confirmation(id, l.LeaseID, l.Generation, j.PolicyEpoch, p.CertificateFingerprint, r.Digest()))}
		return nil
	})
	if e != nil {
		return Confirmation{}, e
	}
	return out, nil
}
func (c Confirmation) Valid(keys map[string]ed25519.PublicKey, job, lease uuid.UUID, generation, epoch int64, certificate string, random []byte) bool {
	key := keys[c.KeyID]
	return len(key) == 32 && len(random) == 32 && ed25519.Verify(key, confirmation(job, lease, generation, epoch, certificate, random), c.Signature)
}

func (r Challenge) Digest() []byte {
	raw, _ := json.Marshal([]any{r.Random, r.Seal, r.Final})
	sum := sha256.Sum256(raw)
	return sum[:]
}
