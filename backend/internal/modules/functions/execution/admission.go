package execution

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/management"
	"time"
)

// Admit always returns a durable accepted handle. A sync caller may subsequently
// wait for a real worker outcome; this module never fabricates a completed result.
func (s *Store) Admit(ctx context.Context, p Principal, req Admission) (out Accepted, retErr error) {
	defer func() {
		if retErr != nil {
			out = Accepted{}
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if req.FunctionID == uuid.Nil || req.InputObjectID == uuid.Nil || req.IdempotencyKey == uuid.Nil || req.Mode != "sync" && req.Mode != "async" {
		return out, ErrInvalid
	}
	if s == nil || s.DB == nil {
		return out, ErrUnavailable
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	// All positive global queue admissions share this namespace. Cancellation only
	// removes reservations and needs no global lock; future producers must reuse it.
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(1398097486,1793)`); err != nil {
		return out, err
	}
	if err = s.authorize(ctx, tx, p, "admit", true); err != nil {
		return out, err
	}
	// Resolve tenant/function ancestry before touching private input custody.
	var scopedFunction uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, req.FunctionID, p.ProjectID, p.Environment).Scan(&scopedFunction)
	if errors.Is(err, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, err
	}
	if missingExecutionCapability(s.Inputs) {
		return out, ErrUnavailable
	}
	var stored bool
	err = tx.QueryRowContext(ctx, `SELECT state='verified' AND kind='input' FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3`, req.InputObjectID, p.ProjectID, p.Environment).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !stored {
		return out, ErrInvalid
	}
	if err != nil {
		return out, err
	}
	charge, err := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}, req.InputObjectID)
	if err != nil || charge.State != "charged" || !charge.Bytes.Valid || charge.Bytes.Int64 != charge.Object.SizeBytes || charge.Object.Kind != "input" || charge.Object.State != "verified" {
		return out, ErrUnavailable
	}
	input, err := s.Inputs.VerifyInput(ctx, tx, p, req.InputObjectID)
	if err != nil {
		return out, ErrUnavailable
	}
	if !validDigest(input.RequestFingerprint) || input.PlaintextBytes < 1 || input.PlaintextBytes > 256<<10 || int64(input.PlaintextBytes) != charge.Object.SizeBytes {
		return out, ErrInvalid
	}
	body, _ := json.Marshal(struct {
		Function          uuid.UUID
		Mode, Fingerprint string
	}{req.FunctionID, req.Mode, input.RequestFingerprint})
	hash := digest(body)
	operation := "A01"
	if owner(p) {
		operation = "M32"
	}
	reply, found, err := replay(ctx, tx, p, operation, req.IdempotencyKey, hash)
	if err != nil {
		return out, err
	}
	if found {
		if decodeAcceptedCache(reply, &out) != nil || !acceptedFor(out, p, req.FunctionID) {
			return out, ErrUnavailable
		}
		return out, tx.Commit()
	}
	authority, budget, err := s.admissionChecks(ctx, tx, p, req.FunctionID, 0)
	if err != nil {
		return out, err
	}

	out, err = insertAdmission(ctx, tx, p, req, authority, budget, hash, "")
	if err != nil {
		return out, err
	}
	return out, tx.Commit()
}

func deployment(ctx context.Context, tx *sql.Tx, p Principal, function uuid.UUID) (DeploymentAuthority, error) {
	return deploymentFor(ctx, tx, p.ProjectID, p.Environment, function)
}

func deploymentFor(ctx context.Context, tx *sql.Tx, project uuid.UUID, environment string, function uuid.UUID) (DeploymentAuthority, error) {
	var a DeploymentAuthority
	var active *uuid.UUID
	var enabled bool
	var state string
	err := tx.QueryRowContext(ctx, `SELECT id,active_deployment_id,enabled,state,policy_epoch FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, function, project, environment).Scan(&a.FunctionID, &active, &enabled, &state, &a.PolicyEpoch)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	if err != nil {
		return a, err
	}
	if !enabled || state != "enabled" || active == nil {
		return a, ErrDenied
	}
	var runtimeState, objectState, chargeState, deploymentState string
	var vars, limits, policy, retry []byte
	err = tx.QueryRowContext(ctx, `SELECT d.id,d.version_id,d.configuration_id,v.runtime_id,v.object_id,r.runtime_key,r.image_digest,r.adapter_digest,o.sha256,r.status,o.state,o.storage_charge_state,d.state,v.manifest,c.environment_variables,c.limits,c.invocation_policy,c.retry_policy
 FROM functions_deployments d JOIN functions_versions v ON v.id=d.version_id JOIN functions_runtimes r ON r.id=v.runtime_id JOIN functions_objects o ON o.id=v.object_id AND o.kind='artifact' JOIN functions_configurations c ON c.id=d.configuration_id
 WHERE d.id=$1 AND d.project_id=$2 AND d.environment=$3 AND d.function_id=$4 AND d.cancel_requested_at IS NULL FOR SHARE OF d,v,r,o,c`, *active, project, environment, function).Scan(&a.DeploymentID, &a.VersionID, &a.ConfigurationID, &a.RuntimeID, &a.ArtifactID, &a.RuntimeKey, &a.ImageDigest, &a.AdapterDigest, &a.ArtifactDigest, &runtimeState, &objectState, &chargeState, &deploymentState, &a.Manifest, &vars, &limits, &policy, &retry)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrUnavailable
	}
	if err != nil {
		return a, err
	}
	if runtimeState != "qualified" || objectState != "verified" || chargeState != "charged" || deploymentState != "active" {
		return a, ErrUnavailable
	}
	for _, part := range []struct {
		body []byte
		out  any
	}{{vars, &a.Configuration.EnvironmentVariables}, {limits, &a.Configuration.Limits}, {policy, &a.Configuration.InvocationPolicy}, {retry, &a.Configuration.RetryPolicy}} {
		if json.Unmarshal(part.body, part.out) != nil {
			return a, ErrUnavailable
		}
	}
	// Decode the complete immutable grant/reference snapshot for qualification.
	// Revocation is additionally SQL-fenced; qualification verifies its semantics.
	rows, err := tx.QueryContext(ctx, `SELECT ref.name,ref.secret_id,ref.version_id,NOT s.revoked AND s.deleted_at IS NULL AND NOT v.revoked AND v.purged_at IS NULL FROM functions_secret_refs ref JOIN functions_secrets s ON s.id=ref.secret_id JOIN functions_secret_versions v ON v.id=ref.version_id WHERE ref.configuration_id=$1 ORDER BY ref.name COLLATE "C" FOR SHARE OF s,v`, a.ConfigurationID)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	a.Configuration.Secrets = []management.SecretBinding{}
	a.Configuration.Grants = []management.Grant{}
	for rows.Next() {
		var usable bool
		var ref management.SecretBinding
		if err = rows.Scan(&ref.Name, &ref.SecretID, &ref.VersionID, &usable); err != nil {
			return a, err
		}
		if !usable {
			return a, ErrUnavailable
		}
		a.Configuration.Secrets = append(a.Configuration.Secrets, ref)
	}
	if err = rows.Err(); err != nil {
		return a, err
	}
	rows.Close()
	grants, err := tx.QueryContext(ctx, `SELECT service,actions,resources,mode,limits FROM functions_grants WHERE configuration_id=$1 ORDER BY service COLLATE "C" FOR SHARE`, a.ConfigurationID)
	if err != nil {
		return a, err
	}
	defer grants.Close()
	for grants.Next() {
		var grant management.Grant
		var actions, resources, limits []byte
		if err = grants.Scan(&grant.Service, &actions, &resources, &grant.Mode, &limits); err != nil {
			return a, err
		}
		var budget struct {
			MaxCalls int `json:"max_calls"`
			MaxBytes int `json:"max_bytes"`
		}
		if json.Unmarshal(actions, &grant.Actions) != nil || json.Unmarshal(resources, &grant.Resources) != nil || json.Unmarshal(limits, &budget) != nil {
			return a, ErrUnavailable
		}
		grant.MaxCalls = budget.MaxCalls
		grant.Limits.MaxBytes = budget.MaxBytes
		a.Configuration.Grants = append(a.Configuration.Grants, grant)
	}
	return a, grants.Err()
}
func invocationPolicy(ctx context.Context, tx *sql.Tx, p Principal, policy management.InvocationPolicy) error {
	if policy.Mode != "authenticated" && policy.Mode != "server" {
		return ErrDenied
	}
	if policy.MaxPerMinute < 1 || policy.MaxPerMinute > 60 || policy.AllowedKeyIDs == nil {
		return ErrUnavailable
	}
	if owner(p) {
		return nil
	}
	allowed := len(policy.AllowedKeyIDs) == 0
	for _, id := range policy.AllowedKeyIDs {
		if id == p.KeyID {
			allowed = true
		}
	}
	if !allowed {
		return ErrDenied
	}
	if policy.Mode == "authenticated" {
		if p.SubjectID == "" {
			return ErrDenied
		}
		return nil
	}
	if p.SubjectID != "" || len(policy.AllowedKeyIDs) == 0 {
		return ErrDenied
	}
	var trusted bool
	if err := tx.QueryRowContext(ctx, `SELECT trusted_server FROM api_keys WHERE id=$1`, p.KeyID).Scan(&trusted); err != nil {
		return err
	}
	if !trusted {
		return ErrDenied
	}
	return nil
}

// admissionChecks runs only after current actor/function scope and replay. The
// caller holds the existing global admission fence through its bounded TX.
func (s *Store) admissionChecks(ctx context.Context, tx *sql.Tx, p Principal, function uuid.UUID, extra int64) (authority DeploymentAuthority, budget reservation, err error) {
	authority, err = deployment(ctx, tx, p, function)
	if err != nil {
		return authority, budget, err
	}
	if err = invocationPolicy(ctx, tx, p, authority.Configuration.InvocationPolicy); err != nil {
		return authority, budget, err
	}
	limits := authority.Configuration.Limits
	retry := authority.Configuration.RetryPolicy
	budget, err = expectedReservation(limits, retry)
	if err != nil {
		return authority, budget, err
	}

	if err = admissionCapacity(ctx, tx, p.ProjectID, budget, extra); err != nil {
		return authority, budget, err
	}
	if err = rates(ctx, tx, p, function, authority.Configuration.InvocationPolicy.MaxPerMinute); err != nil {
		return authority, budget, err
	}
	var dbNow time.Time
	if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&dbNow); err != nil {
		return authority, budget, err
	}
	deadline := dbNow.Add(time.Duration(limits.DeadlineSeconds) * time.Second)
	authority.DeadlineAt = deadline
	if err = s.Authority.Qualify(ctx, tx, p, authority); err != nil {
		return authority, budget, ErrUnavailable
	}
	return authority, budget, nil
}

func insertAdmission(ctx context.Context, tx *sql.Tx, p Principal, req Admission, authority DeploymentAuthority, budget reservation, hash, fingerprintKey string) (Accepted, error) {
	return insertAdmissionFor(ctx, tx, p, req, authority, budget, hash, fingerprintKey, inputOperation(p))
}

func insertAdmissionFor(ctx context.Context, tx *sql.Tx, p Principal, req Admission, authority DeploymentAuthority, budget reservation, hash, fingerprintKey, operation string) (out Accepted, err error) {
	deadline := authority.DeadlineAt
	if operation != inputOperation(p) && !(owner(p) && operation == "M38") {
		return out, ErrDenied
	}
	actorType := "application"
	var keyID any = p.KeyID
	var subject any = p.SubjectID
	if owner(p) {
		actorType = "owner"
		keyID = nil
		subject = nil
	} else if p.SubjectID == "" {
		subject = nil
	}
	out.Execution, err = insertAdmissionGraph(ctx, tx, p.ProjectID, p.Environment, req.FunctionID, req.InputObjectID, actorType, keyID, subject, authority, budget)
	if err != nil {
		return out, err
	}
	out.Kind = "accepted"
	var cache any = out
	if fingerprintKey != "" {
		cache = inputCache{Schema: inputCacheSchema, FingerprintKeyID: fingerprintKey, Accepted: out}
	}
	if err = record(ctx, tx, p, operation, req.IdempotencyKey, req.FunctionID, out.Execution.ID, hash, 202, cache); err != nil {
		return out, err
	}
	var live bool
	if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()<$1`, deadline).Scan(&live); err != nil {
		return out, err
	}
	if !live {
		return out, ErrUnavailable
	}
	return out, nil
}

// admissionCapacity is shared by all qualified native producers under the global fence.
func admissionCapacity(ctx context.Context, tx *sql.Tx, project uuid.UUID, budget reservation, extra int64) error {
	var err error
	var queue, maxQueue int
	var used, reserved, storageCap int64
	err = tx.QueryRowContext(ctx, `SELECT queued,max_queue,storage_bytes,reserved_storage_bytes,max_storage_bytes FROM functions_quotas WHERE project_id=$1 FOR UPDATE`, project).Scan(&queue, &maxQueue, &used, &reserved, &storageCap)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUnavailable
	}
	if err != nil {
		return err
	}
	if queue >= maxQueue || queue < 0 || used < 0 || reserved < 0 || used > storageCap || reserved > storageCap-used || extra < 0 || extra > 256<<10 || budget.StorageBytes > storageCap-used-reserved || extra > storageCap-used-reserved-budget.StorageBytes {
		return ErrQuota
	}
	var global int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_executions WHERE state IN ('queued','retry_wait')`).Scan(&global); err != nil {
		return err
	}
	if global >= 1000 {
		return ErrQuota
	}
	return nil
}

// insertAdmissionGraph performs only the common durable native graph mutation.
// Caller owns current identity/policy, capacity, rates and operation-specific audit/replay.
func insertAdmissionGraph(ctx context.Context, tx *sql.Tx, project uuid.UUID, environment string, function, input uuid.UUID, actorType string, keyID, subject any, authority DeploymentAuthority, budget reservation) (out Execution, err error) {
	deadline := authority.DeadlineAt
	out, err = scan(tx.QueryRowContext(ctx, `INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_key_id,subject_id,actor_type,state,input_object_id,deadline_at,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,'queued',$8,$9,clock_timestamp(),clock_timestamp()) RETURNING `+columns, project, environment, function, authority.DeploymentID, keyID, subject, actorType, input, deadline))
	if err != nil {
		return out, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at,created_at,updated_at) VALUES($1,$2,'execution',$3,$4,'queued',clock_timestamp(),$5,clock_timestamp(),clock_timestamp())`, project, environment, function, out.ID, deadline)
	if err != nil {
		return out, err
	}
	budgetJSON, _ := json.Marshal(budget)
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at,created_at,updated_at) VALUES($1,$2,$3,'execution',$4,$5,clock_timestamp(),clock_timestamp())`, project, environment, out.ID, budgetJSON, deadline)
	if err != nil {
		return out, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_quotas SET queued=queued+1,reserved_storage_bytes=reserved_storage_bytes+$2,updated_at=clock_timestamp() WHERE project_id=$1`, project, budget.StorageBytes)
	if err != nil {
		return out, err
	}
	return out, nil
}
