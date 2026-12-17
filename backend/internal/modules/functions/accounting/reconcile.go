package accounting

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

type Snapshot struct {
	Scope                             Scope
	Used, Reserved, Maximum, Revision int64
	Objects                           []Charge
}
type Assignment struct {
	ObjectID uuid.UUID `json:"object_id"`
	Charged  bool      `json:"charged"`
}
type Reconciliation struct {
	TicketID       uuid.UUID    `json:"ticket_id"`
	Scope          Scope        `json:"scope"`
	SnapshotSHA256 string       `json:"snapshot_sha256"`
	Assignments    []Assignment `json:"assignments"`
	EvidenceSHA256 string       `json:"evidence_sha256"`
	IssuedAt       time.Time    `json:"issued_at"`
	ExpiresAt      time.Time    `json:"expires_at"`
}
type SignedReconciliation struct {
	KeyID              string
	Payload, Signature []byte
}

func sum(b []byte) string              { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func SnapshotDigest(s Snapshot) string { b, _ := json.Marshal(s); return sum(b) }

// Capture is private-operations evidence, never a dashboard/SDK projection. Its
// descriptor/charge snapshot includes exact object IDs and private storage keys.
func (l Ledger) Capture(ctx context.Context, tx *sql.Tx, s Scope) (Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out := Snapshot{Scope: s, Objects: []Charge{}}
	q, e := lockQuota(ctx, tx, s, false)
	if e != nil {
		return out, e
	}
	out.Used = q.Used
	out.Reserved = q.Reserved
	out.Maximum = q.Max
	out.Revision = q.Revision
	rows, e := tx.QueryContext(ctx, `SELECT id,kind,sha256,storage_key,state,size_bytes,manifest_sha256,signing_key_id,storage_charge_state,storage_charged_bytes,storage_charge_origin,storage_charge_ref,storage_charged_at,storage_released_at,storage_release_evidence_sha256,coalesce(storage_charged_at<=clock_timestamp(),true) AND coalesce(storage_released_at<=clock_timestamp(),true) FROM functions_objects WHERE project_id=$1 AND environment=$2 ORDER BY id LIMIT 10001 FOR UPDATE`, s.ProjectID, s.Environment)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var c Charge
		var current bool
		if e = rows.Scan(&c.Object.ID, &c.Object.Kind, &c.Object.SHA256, &c.Object.StorageKey, &c.Object.State, &c.Object.SizeBytes, &c.Object.ManifestSHA256, &c.Object.SigningKeyID, &c.State, &c.Bytes, &c.Origin, &c.Reference, &c.ChargedAt, &c.ReleasedAt, &c.ReleaseEvidence, &current); e != nil {
			return out, e
		}
		if !current || !validObject(c.Object) {
			return out, ErrUnknown
		}
		out.Objects = append(out.Objects, c)
		if len(out.Objects) > 10000 {
			return out, ErrUnavailable
		}
	}
	return out, rows.Err()
}

// Reconcile never assigns unknown legacy objects by kind/state/size heuristics.
// An independently signed operator ticket must bind the exact current snapshot,
// every unknown object's explicit assignment, and real historical evidence.
// Totals must equal existing quota, but equal totals alone do not prove history.
func (l Ledger) Reconcile(ctx context.Context, tx *sql.Tx, proof SignedReconciliation) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	key := l.ReconciliationKeys[proof.KeyID]
	if len(key) != ed25519.PublicKeySize || len(proof.Payload) == 0 || len(proof.Payload) > 1<<20 || !ed25519.Verify(key, append([]byte("superso.functions.storage-reconciliation/1\x00"), proof.Payload...), proof.Signature) {
		return ErrUnavailable
	}
	var ticket Reconciliation
	if json.Unmarshal(proof.Payload, &ticket) != nil {
		return ErrInvalid
	}
	canonical, _ := json.Marshal(ticket)
	if !bytes.Equal(canonical, proof.Payload) || ticket.TicketID == uuid.Nil || !validScope(ticket.Scope) || !validDigest(ticket.EvidenceSHA256) || !validDigest(ticket.SnapshotSHA256) {
		return ErrInvalid
	}
	snapshot, e := l.Capture(ctx, tx, ticket.Scope)
	if e != nil {
		return e
	}
	if SnapshotDigest(snapshot) != ticket.SnapshotSHA256 {
		return ErrConflict
	}
	var now time.Time
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return e
	}
	if ticket.IssuedAt.IsZero() || ticket.IssuedAt.After(now) || !ticket.ExpiresAt.After(now) || ticket.ExpiresAt.Sub(ticket.IssuedAt) > time.Hour {
		return ErrUnavailable
	}
	var known int64
	unknown := []Charge{}
	for _, c := range snapshot.Objects {
		if c.State == "unknown" {
			unknown = append(unknown, c)
		} else if c.State == "charged" {
			if !c.Bytes.Valid || c.Bytes.Int64 < 0 || c.Bytes.Int64 > snapshot.Used-known {
				return ErrUnknown
			}
			known += c.Bytes.Int64
		}
	}
	if len(unknown) == 0 || len(unknown) != len(ticket.Assignments) {
		return ErrInvalid
	}
	for i, c := range unknown {
		assignment := ticket.Assignments[i]
		if assignment.ObjectID != c.Object.ID {
			return ErrInvalid
		}
		if assignment.Charged {
			if c.Object.SizeBytes > snapshot.Used-known {
				return ErrUnknown
			}
			known += c.Object.SizeBytes
		}
	}
	if known != snapshot.Used {
		return ErrUnknown
	}
	for i, c := range unknown {
		if ticket.Assignments[i].Charged {
			_, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_state='charged',storage_charged_bytes=size_bytes,storage_charge_origin='reconciled',storage_charge_ref=$2,storage_charged_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, c.Object.ID, ticket.TicketID)
		} else {
			_, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_state='uncharged',storage_charged_bytes=0,storage_charge_origin='reconciled',storage_charge_ref=$2,updated_at=clock_timestamp() WHERE id=$1`, c.Object.ID, ticket.TicketID)
		}
		if e != nil {
			return e
		}
	}
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return e
	}
	if !ticket.ExpiresAt.After(now) {
		return ErrUnavailable
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at,updated_at) VALUES($1,$2,$3,'operator','storage.reconcile',$1,$4,'succeeded',jsonb_build_object('evidence_sha256',$5::text,'snapshot_sha256',$6::text,'assignment_sha256',$7::text),clock_timestamp(),clock_timestamp())`, ticket.Scope.ProjectID, ticket.Scope.Environment, proof.KeyID, ticket.TicketID, ticket.EvidenceSHA256, ticket.SnapshotSHA256, sum(proof.Payload))
	return e
}
