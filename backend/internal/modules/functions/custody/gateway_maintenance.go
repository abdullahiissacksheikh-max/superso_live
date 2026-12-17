package custody

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/gateway"
)

// MaintenancePermit is issued by the independent physical inventory authority
// after fencing new physical work for this exact ciphertext until Expires.
// Missing lease or admission observations cannot be encoded as implicit zero.
type MaintenancePermit struct {
	Observation        gateway.ObjectObservation
	Issued, Expires    time.Time
	Admissions, Leases *int64
}

func (p MaintenancePermit) Statement() ([]byte, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	return append([]byte("superso.functions.gateway.maintenance/1\x00"), raw...), nil
}

type maintenance struct {
	db        *sql.DB
	policy    GatewayReferencePolicy
	key       ed25519.PublicKey
	permit    MaintenancePermit
	signature []byte
}

func (m *maintenance) authorized(ctx context.Context, tx *sql.Tx, obs gateway.ObjectObservation) (time.Time, error) {
	p := m.permit
	if !validReferenceObservation(obs) || obs != p.Observation || p.Admissions == nil || p.Leases == nil || *p.Admissions != 0 || *p.Leases != 0 || p.Issued.IsZero() || !p.Expires.After(p.Issued) || p.Expires.Sub(p.Issued) > time.Minute || len(m.key) != ed25519.PublicKeySize {
		return time.Time{}, ErrUnavailable
	}
	raw, err := p.Statement()
	if err != nil || !ed25519.Verify(m.key, raw, m.signature) || m.policy.Database() != m.db || m.policy.AuthorizeGatewayReference(ctx, tx, obs) != nil {
		return time.Time{}, ErrUnavailable
	}
	var now time.Time
	if tx.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&now) != nil || now.Before(p.Issued) || !now.Before(p.Expires) || now.Sub(obs.CreatedAt) < 10*time.Minute {
		return time.Time{}, ErrUnavailable
	}
	return now, nil
}

// ReconcileApproved constructs a separate, short-lived maintenance instance.
// Neither the data RPC server nor a worker receives this capability. Inventory
// signing keys must be provisioned independently from all gateway keys.
func ReconcileApproved(ctx context.Context, db *sql.DB, policy GatewayReferencePolicy, key ed25519.PublicKey, permit MaintenancePermit, signature []byte, options gateway.Options, scan gateway.ReconcileOptions) (gateway.ReconcileResult, error) {
	var result gateway.ReconcileResult
	if ctx == nil || db == nil || absent(policy) || policy.Database() != db || len(key) != ed25519.PublicKeySize {
		return result, ErrUnavailable
	}
	for _, ring := range []map[string]ed25519.PublicKey{options.SignerKeys, options.PolicyKeys, options.JournalKeys} {
		for _, k := range ring {
			if key.Equal(k) {
				return result, ErrUnavailable
			}
		}
	}
	if permit.Admissions == nil || permit.Leases == nil {
		return result, ErrUnavailable
	}
	admissions, leases := *permit.Admissions, *permit.Leases
	permit.Admissions, permit.Leases = &admissions, &leases
	m := &maintenance{db, policy, append(ed25519.PublicKey(nil), key...), permit, append([]byte(nil), signature...)}
	options.Quota = m
	store, err := gateway.New(options)
	if err != nil {
		return result, err
	}
	defer store.Close()
	scan.Only = &m.permit.Observation.Object
	return store.ReconcilePublished(ctx, m, scan)
}

type maintenanceKey struct{}
type erasure struct {
	owner   *maintenance
	tx      *sql.Tx
	obs     gateway.ObjectObservation
	settled bool
}

func (m *maintenance) WithObjectGuard(ctx context.Context, obs gateway.ObjectObservation, fn func(context.Context, gateway.ReferenceState) error) error {
	if fn == nil {
		return ErrUnavailable
	}
	if obs != m.permit.Observation {
		return fn(ctx, gateway.ReferenceState{Scope: obs.Object, Decision: gateway.ReferenceHeld, CheckedAt: time.Now().UTC()})
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return ErrUnavailable
	}
	defer tx.Rollback()
	o := obs.Object
	sc := accounting.Scope{ProjectID: o.ProjectID, Environment: o.Environment}
	var id uuid.UUID
	if tx.QueryRowContext(ctx, "SELECT id FROM projects WHERE id=$1 AND environment::text=$2 AND status='active' AND NOT is_archived FOR UPDATE", o.ProjectID, o.Environment).Scan(&id) != nil {
		return ErrUnavailable
	}
	var fence bool
	if tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')", o.ProjectID).Scan(&fence) != nil || fence {
		return ErrUnavailable
	}
	ledger := accounting.Ledger{}
	if ledger.LockScope(ctx, tx, sc, false) != nil {
		return ErrUnavailable
	}
	entry := &erasure{owner: m, tx: tx, obs: obs}
	var present, previous bool
	if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM functions_objects WHERE id=$1), EXISTS(SELECT FROM functions_audit WHERE resource_id=$1 AND project_id=$2 AND environment=$3 AND actor_type='maintenance' AND action='gateway.object.erased' AND outcome='committed' AND metadata->>'evidence'=$4)`, o.ID, o.ProjectID, o.Environment, entry.digest()).Scan(&present, &previous) != nil || present == previous {
		return ErrUnavailable
	}
	if present {
		c, err := ledger.Inspect(ctx, tx, sc, o.ID)
		if err != nil || objectSpec(sc, c.Object) != o || c.Object.State != "verified" || !c.Bytes.Valid || !((c.State == "charged" && c.Bytes.Int64 == o.SizeBytes) || (c.State == "uncharged" && c.Bytes.Int64 == 0)) {
			return ErrUnavailable
		}
	}
	before, err := referenceSnapshot(ctx, tx, obs)
	if err != nil || !before.ancestry || before.references != 0 || before.holds != 0 {
		return ErrUnavailable
	}
	now, err := m.authorized(ctx, tx, obs)
	if err != nil || m.permit.Expires.Sub(now) < 5*time.Second || referenceUnchanged(ctx, tx, obs, before) != nil || ctx.Err() != nil {
		return ErrUnavailable
	}

	state := gateway.ReferenceState{Scope: o, Decision: gateway.ReferenceUnreferenced, CheckedAt: now, AdmissionHolds: m.permit.Admissions, LiveLeases: m.permit.Leases}
	if previous {
		state.Decision = gateway.ReferenceSettled
		if err := fn(ctx, state); err != nil {
			return err
		}
		return tx.Commit()
	}
	if err := fn(context.WithValue(ctx, maintenanceKey{}, entry), state); err != nil {
		return err
	}
	if !entry.settled {
		return ErrUnavailable
	}
	return tx.Commit()
}

// Erased is called only by the private gateway after encrypted intent and
// journal persistence, exact authenticated identity check, unlink and fsync.
func (m *maintenance) Erased(ctx context.Context, o gateway.ObjectSpec) error {
	e, ok := ctx.Value(maintenanceKey{}).(*erasure)
	if !ok || e.owner != m || e.obs.Object != o || e.settled {
		return ErrUnavailable
	}
	if _, err := m.authorized(ctx, e.tx, e.obs); err != nil {
		return err
	}
	projection, err := referenceSnapshot(ctx, e.tx, e.obs)
	if err != nil || !projection.ancestry || projection.references != 0 || projection.holds != 0 {
		return ErrUnavailable
	}
	l := accounting.Ledger{Erasures: e}
	sc := accounting.Scope{ProjectID: o.ProjectID, Environment: o.Environment}
	ids := []uuid.UUID{o.ID}
	if _, err := l.ReleaseErased(ctx, e.tx, sc, ids, m.signature); err != nil {
		return err
	}
	if err := l.FinalizeUnreferenced(ctx, e.tx, sc, ids, e.digest()); err != nil {
		return err
	}
	if _, err := e.tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata) VALUES($1,$2,'gateway-maintenance','maintenance','gateway.object.erased',$3,$4,'committed',jsonb_build_object('evidence',$5::text))`, o.ProjectID, o.Environment, o.ID, uuid.New(), e.digest()); err != nil {
		return ErrUnavailable
	}
	e.settled = true
	return nil
}
func (e *erasure) digest() string {
	h := sha256.Sum256([]byte("superso.functions.gateway.removed/1\x00" + e.obs.HeaderSHA256))
	return hex.EncodeToString(h[:])
}
func (e *erasure) Verify(ctx context.Context, tx *sql.Tx, sc accounting.Scope, objects []accounting.Object, signature []byte) (string, error) {
	raw, err := e.owner.permit.Statement()
	if err != nil || ctx.Value(maintenanceKey{}) != e || tx != e.tx || len(objects) != 1 || objectSpec(sc, objects[0]) != e.obs.Object || !ed25519.Verify(e.owner.key, raw, signature) {
		return "", ErrUnavailable
	}
	return e.digest(), nil
}
func (*maintenance) Reserve(context.Context, gateway.ObjectSpec, int64) (string, error) {
	return "", ErrUnavailable
}
func (*maintenance) Published(context.Context, string, gateway.ObjectSpec) error {
	return ErrUnavailable
}
func (*maintenance) Aborted(context.Context, string, gateway.ObjectSpec) error { return ErrUnavailable }
func (*maintenance) Reconcile(context.Context, gateway.ObjectSpec, bool) error { return ErrUnavailable }
