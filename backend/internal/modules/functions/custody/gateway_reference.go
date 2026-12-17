package custody

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/gateway"
)

// GatewayReferencePolicy is a trusted, current maintenance-purpose gate. It
// must use the supplied transaction, must not mutate/commit/roll it back, and
// must not acquire Core locks through another connection. Object metadata alone
// is not maintenance identity. No default implementation is supplied.
type GatewayReferencePolicy interface {
	Database() *sql.DB
	AuthorizeGatewayReference(context.Context, *sql.Tx, gateway.ObjectObservation) error
}

// GatewayReferences implements conservative retention only, never erasure.
type GatewayReferences struct {
	db     *sql.DB
	policy GatewayReferencePolicy
}

func NewGatewayReferences(db *sql.DB, policy GatewayReferencePolicy) (*GatewayReferences, error) {
	if db == nil || absent(policy) || policy.Database() != db {
		return nil, ErrUnavailable
	}
	return &GatewayReferences{db: db, policy: policy}, nil
}

var _ gateway.CoreReferenceOracle = (*GatewayReferences)(nil)

func (r *GatewayReferences) WithObjectGuard(ctx context.Context, obs gateway.ObjectObservation, fn func(context.Context, gateway.ReferenceState) error) error {
	if r == nil || r.db == nil || absent(r.policy) || r.policy.Database() != r.db || ctx == nil || fn == nil || !validReferenceObservation(obs) {
		return ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ErrUnavailable
	}
	defer tx.Rollback()
	var env, status string
	var archived bool
	if tx.QueryRowContext(ctx, `SELECT environment::text,status::text,is_archived FROM projects WHERE id=$1 FOR UPDATE`, obs.Object.ProjectID).Scan(&env, &status, &archived) != nil || env != obs.Object.Environment || status != "active" || archived {
		return ErrUnavailable
	}
	var fenced bool
	if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, obs.Object.ProjectID).Scan(&fenced) != nil || fenced {
		return ErrUnavailable
	}
	sc := accounting.Scope{ProjectID: obs.Object.ProjectID, Environment: env}
	ledger := accounting.Ledger{}
	if ledger.LockScope(ctx, tx, sc, false) != nil {
		return ErrUnavailable
	}
	// Lock even an unknown-charge object before the projected reference reads.
	var id uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, obs.Object.ID, sc.ProjectID, sc.Environment).Scan(&id)
	if err != nil && err != sql.ErrNoRows {
		return ErrUnavailable
	}
	known := false
	if err == nil {
		c, e := ledger.Inspect(ctx, tx, sc, id)
		known = e == nil && objectSpec(sc, c.Object) == obs.Object && c.Object.State != "deleted" && c.Object.State != "deleting" && ((c.State == "charged" && c.Bytes.Valid && c.Bytes.Int64 == c.Object.SizeBytes) || (c.State == "uncharged" && c.Bytes.Valid && c.Bytes.Int64 == 0))
		// An existing row with another immutable identity is not this observation.
		if e == nil && objectSpec(sc, c.Object) != obs.Object {
			return ErrUnavailable
		}
	}
	before, err := referenceSnapshot(ctx, tx, obs)
	if err != nil {
		return err
	}
	start, err := referenceNow(ctx, tx, time.Time{}, obs.CreatedAt)
	if err != nil {
		return err
	}
	if r.policy.Database() != r.db || r.policy.AuthorizeGatewayReference(ctx, tx, obs) != nil {
		return ErrUnavailable
	}
	if err = referenceUnchanged(ctx, tx, obs, before); err != nil {
		return err
	}
	now, err := referenceNow(ctx, tx, start, obs.CreatedAt)
	if err != nil {
		return err
	}
	decision := gateway.ReferenceUnknown
	if known && before.ancestry {
		if before.references > 0 {
			decision = gateway.ReferenceReachable
		} else if before.holds > 0 {
			decision = gateway.ReferenceHeld
		}
	}
	// No Access marker, transaction accessor, physical counts or authority issuer.
	// The child becomes unusable immediately when this sole callback exits.
	child, retire := context.WithCancel(ctx)
	err = func() error {
		defer retire()
		return fn(child, gateway.ReferenceState{Scope: obs.Object, Decision: decision, CheckedAt: now})
	}()
	if err != nil {
		return err
	}
	if err = referenceUnchanged(ctx, tx, obs, before); err != nil {
		return err
	}
	if r.policy.Database() != r.db || r.policy.AuthorizeGatewayReference(ctx, tx, obs) != nil {
		return ErrUnavailable
	}
	if err = referenceUnchanged(ctx, tx, obs, before); err != nil {
		return err
	}
	if _, err = referenceNow(ctx, tx, start, obs.CreatedAt); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ErrUnavailable
	}
	if tx.Commit() != nil {
		return ErrUnavailable
	}
	return nil
}

func validReferenceObservation(o gateway.ObjectObservation) bool {
	s := o.Object
	if s.ID == uuid.Nil || s.ProjectID == uuid.Nil || (s.Environment != "development" && s.Environment != "production") || !validDigest(s.SHA256) || !validDigest(o.HeaderSHA256) || s.SizeBytes < 1 || len(s.StorageKey) < 1 || len(s.StorageKey) > 1024 || o.CreatedAt.IsZero() || o.CreatedAt.Year() < 1 || o.CreatedAt.Year() > 9999 {
		return false
	}
	switch s.Kind {
	case "source", "artifact", "input", "result", "log":
		return true
	}
	return false
}

func referenceNow(ctx context.Context, tx *sql.Tx, start, created time.Time) (time.Time, error) {
	var now time.Time
	if ctx.Err() != nil || tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now) != nil || now.IsZero() || created.After(now) || (!start.IsZero() && (now.Before(start) || now.Sub(start) > 5*time.Second)) {
		return time.Time{}, ErrUnavailable
	}
	return now.UTC(), nil
}

type referenceProjection struct {
	body              string
	references, holds int
	ancestry          bool
}

func referenceUnchanged(ctx context.Context, tx *sql.Tx, o gateway.ObjectObservation, b referenceProjection) error {
	a, e := referenceSnapshot(ctx, tx, o)
	if e != nil || a != b {
		return ErrUnavailable
	}
	return nil
}

// Fixed minimal projections only. No manifest, policy JSON, tenant input/output,
// sealed claim, token, credential or secret envelope is selected. LIMIT precedes
// aggregation. These are positive observations, not an absence-proof protocol.
const referenceProjectionSQL = `WITH
 sr AS (SELECT id,project_id,environment,function_id,object_id,state FROM functions_sources WHERE project_id=$1 AND environment=$2 AND object_id=$3 ORDER BY id LIMIT 1001 FOR SHARE),
 vr AS (SELECT id,project_id,environment,function_id,build_id,object_id FROM functions_versions WHERE project_id=$1 AND environment=$2 AND object_id=$3 ORDER BY id LIMIT 1001 FOR SHARE),
 er AS (SELECT id,project_id,environment,function_id,deployment_id,input_object_id,result_object_id,state FROM functions_executions WHERE project_id=$1 AND environment=$2 AND (input_object_id=$3 OR result_object_id=$3) ORDER BY id LIMIT 1001 FOR SHARE),
 obr AS (SELECT id,project_id,environment,payload_object_id,origin_execution_id FROM functions_outbox WHERE project_id=$1 AND environment=$2 AND payload_object_id=$3 ORDER BY id LIMIT 1001 FOR SHARE),
 lr AS (SELECT id,project_id,environment,build_id,deployment_id,attempt_id,lease_id,object_id FROM functions_log_chunks WHERE project_id=$1 AND environment=$2 AND object_id=$3 ORDER BY id LIMIT 1001 FOR SHARE),
 sor AS (SELECT id,project_id,environment,execution_id,attempt_id,result_object_id,state FROM functions_service_operations WHERE project_id=$1 AND environment=$2 AND result_object_id=$3 ORDER BY id LIMIT 1001 FOR SHARE),
 jh AS (SELECT id,project_id,environment,kind,function_id,build_id,deployment_id,execution_id,state,generation,lease_id,attempt_id,deadline_at FROM functions_jobs WHERE project_id=$1 AND environment=$2 AND state!='terminal' ORDER BY id LIMIT 1001 FOR SHARE),
 rh AS (SELECT id,project_id,environment,execution_id,build_id,kind,expires_at,settled_at,charged_storage_bytes FROM functions_reservations WHERE project_id=$1 AND environment=$2 AND settled_at IS NULL ORDER BY id LIMIT 1001 FOR SHARE),
 sh AS (SELECT id,project_id,environment,execution_id,attempt_id,state,response_reserved_bytes,response_consumed_bytes,response_settled_at,result_object_id FROM functions_service_operations WHERE project_id=$1 AND environment=$2 AND response_reserved_bytes IS NOT NULL AND response_settled_at IS NULL ORDER BY id LIMIT 1001 FOR SHARE),
 p AS (SELECT id,environment,status,is_archived FROM projects WHERE id=$1),
 q AS (SELECT project_id,environment,revision,storage_bytes,reserved_storage_bytes,max_storage_bytes,queued,running,max_queue,max_concurrency FROM functions_quotas WHERE project_id=$1 AND environment=$2),
 o AS (SELECT id,project_id,environment,kind,storage_key,sha256,size_bytes,state,manifest_sha256,signing_key_id,storage_charge_state,storage_charged_bytes,storage_charge_origin,storage_charge_ref,storage_charged_at,storage_released_at,storage_release_evidence_sha256 FROM functions_objects WHERE id=$3 AND project_id=$1 AND environment=$2),
 counts AS (SELECT ARRAY[(SELECT count(*) FROM sr),(SELECT count(*) FROM vr),(SELECT count(*) FROM er),(SELECT count(*) FROM obr),(SELECT count(*) FROM lr),(SELECT count(*) FROM sor),(SELECT count(*) FROM jh),(SELECT count(*) FROM rh),(SELECT count(*) FROM sh)] AS n),
 s AS (SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(p)) FROM p),(SELECT jsonb_agg(to_jsonb(q)) FROM q),(SELECT jsonb_agg(to_jsonb(o)) FROM o),
 (SELECT jsonb_agg(to_jsonb(sr) ORDER BY id) FROM sr),(SELECT jsonb_agg(to_jsonb(vr) ORDER BY id) FROM vr),(SELECT jsonb_agg(to_jsonb(er) ORDER BY id) FROM er),
 (SELECT jsonb_agg(to_jsonb(obr) ORDER BY id) FROM obr),(SELECT jsonb_agg(to_jsonb(lr) ORDER BY id) FROM lr),(SELECT jsonb_agg(to_jsonb(sor) ORDER BY id) FROM sor),
 (SELECT jsonb_agg(to_jsonb(jh) ORDER BY id) FROM jh),(SELECT jsonb_agg(to_jsonb(rh) ORDER BY id) FROM rh),(SELECT jsonb_agg(to_jsonb(sh) ORDER BY id) FROM sh),
 EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete'))::text AS body)
 SELECT CASE WHEN octet_length(body)<=1048576 AND (SELECT max(x) FROM unnest(n) x)<=1000 THEN body ELSE NULL END,
 n[1]+n[2]+n[3]+n[4]+n[5]+n[6],n[7]+n[8]+n[9],
 NOT EXISTS(SELECT 1 FROM (SELECT project_id,environment FROM sr UNION ALL SELECT project_id,environment FROM vr UNION ALL SELECT project_id,environment FROM er UNION ALL SELECT project_id,environment FROM obr UNION ALL SELECT project_id,environment FROM lr UNION ALL SELECT project_id,environment FROM sor) r WHERE r.project_id!=$1 OR r.environment!=$2)
 FROM s CROSS JOIN counts`

func referenceSnapshot(ctx context.Context, tx *sql.Tx, o gateway.ObjectObservation) (referenceProjection, error) {
	var p referenceProjection
	var body sql.NullString
	if tx.QueryRowContext(ctx, referenceProjectionSQL, o.Object.ProjectID, o.Object.Environment, o.Object.ID).Scan(&body, &p.references, &p.holds, &p.ancestry) != nil || !body.Valid || body.String == "" {
		return p, ErrUnavailable
	}
	p.body = body.String
	return p, nil
}
