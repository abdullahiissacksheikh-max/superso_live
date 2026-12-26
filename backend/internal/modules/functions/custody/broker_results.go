package custody

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/workerengine"
)

// BrokerResults uses only the caller's native capability-authorized transaction.
// It provisions no gateway, key, native authority or plaintext SQL fallback.
type BrokerResults struct {
	DB      *sql.DB
	Objects *Objects
}

var _ broker.ResponseCustody = (*BrokerResults)(nil)

func (s *BrokerResults) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.DB
}
func (s *BrokerResults) currentBroker(ctx context.Context, tx *sql.Tx, scope broker.Scope) (accounting.BrokerOperation, error) {
	var out accounting.BrokerOperation
	if s == nil || s.DB == nil || s.Objects == nil || absent(s.Objects.Gateway) || tx == nil {
		return out, ErrUnavailable
	}
	p, j, l, c := scope.Peer, scope.Job, scope.Lease, scope.Claims
	if c.ActorType == "trigger" {
		if c.ActorKeyID != uuid.Nil || c.SubjectID != "" || !workerengine.TriggerAuthorized(ctx, tx, j) {
			return out, ErrUnavailable
		}
	} else if c.ActorType != "owner" && c.ActorType != "application" {
		return out, ErrUnavailable
	}
	now, err := clock(ctx, tx)
	if err != nil || brokercap.Validate(c, now) != nil || p.Pool != "execution" || p.ID != c.WorkerID || p.CertificateFingerprint != c.CertificateFingerprint || j.Kind != "execution" || j.ID != c.JobID || j.ProjectID != c.ProjectID || j.Environment != c.Environment || j.FunctionID != c.FunctionID || j.PolicyEpoch != c.PolicyEpoch || j.ExecutionID == nil || *j.ExecutionID != c.ExecutionID || j.DeploymentID == nil || *j.DeploymentID != c.DeploymentID || j.ConfigurationID == nil || *j.ConfigurationID != c.ConfigurationID || l.ExecutionAttemptID == nil || *l.ExecutionAttemptID != c.AttemptID || l.JobID != j.ID || l.LeaseID != c.LeaseID || l.Generation != c.Generation || l.Kind != j.Kind || l.ProjectID != j.ProjectID || l.Environment != j.Environment || l.FunctionID != j.FunctionID || l.ResourceID != j.ResourceID || scope.MaxResponseBytes < 1 || scope.MaxResponseBytes > int64(c.MaxResponseBytes) {
		return out, ErrUnavailable
	}
	var allowed bool
	err = tx.QueryRowContext(ctx, `SELECT coalesce(p.environment::text=j.environment AND p.status='active' AND NOT p.is_archived AND NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=p.id AND kind='internal_project_delete') AND f.enabled AND f.state='enabled' AND f.policy_epoch=$6 AND w.state='active' AND w.revoked_at IS NULL AND w.pool='execution' AND w.certificate_fingerprint=$7 AND j.kind='execution' AND l.kind=j.kind AND j.state IN ('leased','running') AND l.state IN ('leased','running') AND l.execution_id=e.id AND l.execution_attempt_id=j.attempt_id AND l.execution_attempt_id=$8 AND e.state IN ('leased','running') AND e.cancel_requested_at IS NULL AND e.deadline_at=j.deadline_at AND e.id=$9 AND d.id=$10 AND cfg.id=$11 AND cfg.revision=$12 AND cfg.content_hash=$13 AND v.id=$14 AND v.runtime_id=$15 AND v.object_id=$16 AND a.execution_id=e.id AND a.worker_id=w.id AND a.lease_generation=l.generation AND a.state IN ('leased','running') AND a.completed_at IS NULL AND e.actor_type=$17 AND e.actor_key_id IS NOT DISTINCT FROM nullif($18::uuid,'00000000-0000-0000-0000-000000000000'::uuid) AND e.subject_id IS NOT DISTINCT FROM nullif($19,'') AND j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp() AND $20::timestamptz>clock_timestamp(),false)
 FROM functions_jobs j JOIN projects p ON p.id=j.project_id JOIN functions_functions f ON f.id=j.function_id AND f.project_id=j.project_id AND f.environment=j.environment JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.project_id=j.project_id AND l.environment=j.environment AND l.worker_id=j.worker_id AND l.generation=j.generation JOIN functions_workers w ON w.id=l.worker_id JOIN functions_executions e ON e.id=j.execution_id AND e.project_id=j.project_id AND e.environment=j.environment AND e.function_id=j.function_id JOIN functions_deployments d ON d.id=e.deployment_id AND d.project_id=e.project_id AND d.environment=e.environment AND d.function_id=e.function_id JOIN functions_configurations cfg ON cfg.id=d.configuration_id AND cfg.project_id=e.project_id AND cfg.environment=e.environment AND cfg.function_id=e.function_id JOIN functions_versions v ON v.id=d.version_id AND v.project_id=e.project_id AND v.environment=e.environment AND v.function_id=e.function_id JOIN functions_attempts a ON a.id=l.execution_attempt_id AND a.project_id=e.project_id AND a.environment=e.environment
 WHERE j.id=$1 AND l.id=$2 AND l.worker_id=$3 AND l.generation=$4 AND j.function_id=$5 FOR SHARE OF p,f,j,l,w,e,d,cfg,v,a`, j.ID, l.LeaseID, p.ID, l.Generation, j.FunctionID, j.PolicyEpoch, p.CertificateFingerprint, l.ExecutionAttemptID, c.ExecutionID, c.DeploymentID, c.ConfigurationID, c.ConfigurationRevision, c.ConfigurationSHA256, c.VersionID, c.RuntimeID, c.ArtifactID, c.ActorType, c.ActorKeyID, c.SubjectID, c.ExpiresAt).Scan(&allowed)
	if err != nil || !allowed {
		return out, ErrUnavailable
	}
	if c.ActorType == "application" {
		if err = (nativeauth.Authority{}).Authorize(ctx, tx, execution.Principal{ProjectID: c.ProjectID, Environment: c.Environment, KeyID: c.ActorKeyID, SubjectID: c.SubjectID}, "invoke-status"); err != nil {
			return out, ErrUnavailable
		}
	} else if c.ActorType == "owner" {
		var owner uuid.UUID
		if tx.QueryRowContext(ctx, `SELECT developer_id FROM projects WHERE id=$1`, c.ProjectID).Scan(&owner) != nil {
			return out, ErrUnavailable
		}
		if err = (nativeauth.Authority{}).Authorize(ctx, tx, execution.Principal{ProjectID: c.ProjectID, Environment: c.Environment, OwnerID: owner}, "invoke-status"); err != nil {
			return out, ErrUnavailable
		}
	}
	out, err = (accounting.Ledger{}).InspectBrokerOperation(ctx, tx, accounting.Scope{ProjectID: c.ProjectID, Environment: c.Environment}, scope.Operation.ID)
	if err != nil || !reflect.DeepEqual(out, scope.Operation) || out.ExecutionID != c.ExecutionID || out.ConfigurationID != c.ConfigurationID {
		return accounting.BrokerOperation{}, ErrUnavailable
	}
	return out, nil
}
func (s *BrokerResults) PublishBrokerResult(ctx context.Context, tx *sql.Tx, scope broker.Scope, raw json.RawMessage) (uuid.UUID, error) {
	o, err := s.currentBroker(ctx, tx, scope)
	if err != nil || o.SettledAt.Valid {
		return uuid.Nil, ErrUnavailable
	}
	body, err := canonical(raw)
	if err != nil || int64(len(body)) > scope.MaxResponseBytes || int64(len(body)) > o.ReservedBytes.Int64 {
		clear(body)
		return uuid.Nil, ErrUnavailable
	}
	defer clear(body)
	ledger := accounting.Ledger{}
	sc := o.Scope
	var id uuid.UUID
	var obj accounting.Object
	fresh := false
	err = tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='result' AND sha256=$3 FOR UPDATE`, sc.ProjectID, sc.Environment, digest(body)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		fresh = true
		id = uuid.New()
		obj = accounting.Object{ID: id, Kind: "result", SHA256: digest(body), StorageKey: resultStorageKey(sc, digest(body), id), SizeBytes: int64(len(body)), State: "verified"}
		if err = ledger.InsertUncharged(ctx, tx, sc, obj); err != nil {
			return uuid.Nil, err
		}
		beforeIO, err := brokerCustodySnapshot(ctx, tx, sc, o.ExecutionID, obj.ID)
		if err != nil {
			return uuid.Nil, err
		}
		if err = s.Objects.put(ctx, tx, objectSpec(sc, obj), body); err != nil {
			return uuid.Nil, err
		}
		if err = requireBrokerCustodySnapshot(ctx, tx, sc, o.ExecutionID, obj.ID, beforeIO); err != nil {
			return uuid.Nil, err
		}
	} else if err != nil {
		return uuid.Nil, err
	} else {
		c, err := ledger.Inspect(ctx, tx, sc, id)
		if err != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != c.Object.SizeBytes || c.Object.SizeBytes != int64(len(body)) || c.Object.State != "verified" || c.Object.Kind != "result" || c.Object.StorageKey != resultStorageKey(sc, c.Object.SHA256, id) {
			return uuid.Nil, ErrUnavailable
		}
		obj = c.Object
	}
	verifier := brokerResultVerifier{store: s, scope: scope, wantSHA: digest(body)}
	if fresh {
		verifier.fresh, verifier.wantBytes = true, int64(len(body))
	}
	if _, err = ledger.SettleBrokerResponse(ctx, tx, sc, o.ID, id, verifier); err != nil {
		return uuid.Nil, err
	}
	// The logical operation changed only through the ledger's atomic success
	// settlement. Carry its fresh exact row for the final independent current check.
	scope.Operation, err = ledger.InspectBrokerOperation(ctx, tx, sc, o.ID)
	if err != nil {
		return uuid.Nil, err
	}
	if _, err = s.currentBroker(ctx, tx, scope); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

type brokerResultVerifier struct {
	store   *BrokerResults
	scope   broker.Scope
	wantSHA string
	// fresh marks an object put in this same, still uncommitted transaction.
	// SettleBrokerResponse calls the verifier with that transaction, and the
	// independent observer authorizes a custody open only for a committed
	// object, so a fresh object is not read back. What the open checked is
	// enforced before the put in PublishBrokerResult: canonical(raw) (JSON
	// shape, 256 KiB cap), len <= MaxResponseBytes and <= the reserved bytes;
	// Objects.put verified the gateway-signed receipt for these exact bytes
	// (size and SHA-256 bound to the spec). wantBytes pins the size here.
	fresh     bool
	wantBytes int64
}

func (v brokerResultVerifier) VerifyBrokerResponse(ctx context.Context, tx *sql.Tx, o accounting.BrokerOperation, obj accounting.Object) error {
	if !reflect.DeepEqual(o, v.scope.Operation) || obj.Kind != "result" || obj.State != "verified" || obj.ManifestSHA256 != nil || obj.SigningKeyID != nil || obj.StorageKey != resultStorageKey(o.Scope, obj.SHA256, obj.ID) || v.wantSHA != "" && v.wantSHA != obj.SHA256 {
		return ErrUnavailable
	}
	if v.fresh && (v.wantSHA == "" || obj.SHA256 != v.wantSHA || obj.SizeBytes != v.wantBytes || obj.SizeBytes < 1 || obj.SizeBytes > v.scope.MaxResponseBytes) {
		return ErrUnavailable
	}
	if _, err := v.store.currentBroker(ctx, tx, v.scope); err != nil {
		return err
	}
	if v.fresh {
		// No cipher IO happens in between, so the check above is the final one.
		return nil
	}
	beforeIO, err := brokerCustodySnapshot(ctx, tx, o.Scope, o.ExecutionID, obj.ID)
	if err != nil {
		return err
	}
	raw, err := v.store.Objects.open(ctx, tx, objectSpec(o.Scope, obj), v.scope.MaxResponseBytes)
	if err != nil {
		return err
	}
	defer clear(raw)
	if err = requireBrokerCustodySnapshot(ctx, tx, o.Scope, o.ExecutionID, obj.ID, beforeIO); err != nil {
		return err
	}
	body, err := canonical(raw)
	if err != nil {
		clear(body)
		return ErrUnavailable
	}
	defer clear(body)
	if digest(body) != obj.SHA256 || int64(len(body)) != obj.SizeBytes {
		return ErrUnavailable
	}
	_, err = v.store.currentBroker(ctx, tx, v.scope)
	return err
}
func (s *BrokerResults) ReadBrokerResult(ctx context.Context, tx *sql.Tx, scope broker.Scope) (json.RawMessage, error) {
	o, err := s.currentBroker(ctx, tx, scope)
	if err != nil || !o.SettledAt.Valid || !o.ResultObjectID.Valid || o.State != "succeeded" {
		return nil, ErrUnavailable
	}
	c, err := (accounting.Ledger{}).Inspect(ctx, tx, o.Scope, o.ResultObjectID.UUID)
	if err != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != c.Object.SizeBytes || c.Object.Kind != "result" || c.Object.State != "verified" || c.Object.ManifestSHA256 != nil || c.Object.SigningKeyID != nil || c.Object.StorageKey != resultStorageKey(o.Scope, c.Object.SHA256, c.Object.ID) {
		return nil, ErrUnavailable
	}
	beforeIO, err := brokerCustodySnapshot(ctx, tx, o.Scope, o.ExecutionID, c.Object.ID)
	if err != nil {
		return nil, err
	}
	raw, err := s.Objects.open(ctx, tx, objectSpec(o.Scope, c.Object), scope.MaxResponseBytes)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	if err = requireBrokerCustodySnapshot(ctx, tx, o.Scope, o.ExecutionID, c.Object.ID, beforeIO); err != nil {
		return nil, err
	}
	body, err := canonical(raw)
	if err != nil {
		clear(body)
		return nil, ErrUnavailable
	}
	after, err := (accounting.Ledger{}).Inspect(ctx, tx, o.Scope, c.Object.ID)
	if err != nil || !unchangedResultCharge(c, after) {
		clear(body)
		return nil, ErrUnavailable
	}
	if _, err = s.currentBroker(ctx, tx, scope); err != nil {
		clear(body)
		return nil, err
	}
	return body, nil
}

// brokerCustodySnapshot fences every column of native quota, current object,
// execution reservations and operation scope across external cipher adapters.
// Cipher IO cannot perform logical writes. Native settlement happens afterwards.
// Ordered project/quota/physical authority locks are held by the caller.
func brokerCustodySnapshot(ctx context.Context, tx *sql.Tx, s accounting.Scope, executionID, objectID uuid.UUID) (string, error) {
	var snapshot sql.NullString
	var reservations, operations int
	err := tx.QueryRowContext(ctx, `WITH r AS (
 SELECT * FROM functions_reservations WHERE project_id=$1 AND environment=$2 AND execution_id=$4 ORDER BY id LIMIT 2
 ), ops AS (
 SELECT * FROM functions_service_operations WHERE project_id=$1 AND environment=$2 AND execution_id=$4 ORDER BY id LIMIT 101
 ), s AS (SELECT jsonb_build_object(
 'quota',(SELECT to_jsonb(q) FROM functions_quotas q WHERE q.project_id=$1),
 'object',(SELECT to_jsonb(o) FROM functions_objects o WHERE o.id=$3 AND o.project_id=$1 AND o.environment=$2),
 'reservations',coalesce((SELECT jsonb_agg(to_jsonb(r) ORDER BY r.id) FROM r),'[]'::jsonb),
 'operations',coalesce((SELECT jsonb_agg(to_jsonb(ops) ORDER BY ops.id) FROM ops),'[]'::jsonb))::text AS body)
 SELECT CASE WHEN octet_length(body)<=1048576 THEN body ELSE NULL END,(SELECT count(*) FROM r),(SELECT count(*) FROM ops) FROM s`, s.ProjectID, s.Environment, objectID, executionID).Scan(&snapshot, &reservations, &operations)
	if err != nil || !snapshot.Valid || snapshot.String == "" || reservations != 1 || operations < 1 || operations > 100 {
		return "", ErrUnavailable
	}
	return snapshot.String, nil
}
func requireBrokerCustodySnapshot(ctx context.Context, tx *sql.Tx, s accounting.Scope, executionID, objectID uuid.UUID, before string) error {
	after, err := brokerCustodySnapshot(ctx, tx, s, executionID, objectID)
	if err != nil || before != after {
		return ErrUnavailable
	}
	return nil
}
