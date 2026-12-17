package control

import (
	"context"
	"database/sql"
	"math"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/persistence"
)

// NativeEnableValidator reuses the activation qualification contract for an
// already-active deployment. A nonnil callback is not evidence of qualification:
// composition must supply an independently qualified verifier that supports
// active deployments, real custody/signatures, secrets, policy and worker state.
// This adapter never activates, commits, changes authority, or starts a worker.
// Store.Update owns the passed transaction and applies the returned fencing
// decision. Direct use of this Go helper is not a transaction-ownership credential.
type NativeEnableValidator struct {
	qualify persistence.ActivationValidator
}

func NewNativeEnableValidator(qualify persistence.ActivationValidator) (*NativeEnableValidator, error) {
	if qualify == nil {
		return nil, ErrUnavailable
	}
	return &NativeEnableValidator{qualify: qualify}, nil
}

type nativeEnableSnapshot struct {
	environment string
	generation  int64
	epoch       int64
	digest      string
}

// The caller already holds project->function locks. Reusing those exact locks
// in this transaction also permits a defensive direct invocation without an
// unlocked read. These basic native states never replace the mandatory verifier.
// f.runtime_id is the mutable future-build default. A qualified same-family
// default may differ from the immutable active version/build runtime; only that
// pinned version/build runtime is joined below, never equality with the default.
// SQL hashes only enumerated identity/status/revision/digest/provenance metadata.
// No configuration values, secret plaintext/ciphertext/keys, manifest bytes,
// signed proofs or worker-private material are queried or returned here.
func currentNativeEnable(ctx context.Context, tx *sql.Tx, p Principal, function, deployment uuid.UUID) (nativeEnableSnapshot, error) {
	var snapshot nativeEnableSnapshot
	environment, err := lockedProject(ctx, tx, p, true)
	if err != nil {
		return snapshot, ErrUnavailable
	}
	err = tx.QueryRowContext(ctx, `SELECT f.generation,f.policy_epoch,
 encode(sha256(convert_to(jsonb_build_array(
  jsonb_build_array(p.id,p.developer_id,p.environment,p.status,p.is_archived),
  jsonb_build_array(f.id,f.project_id,f.environment,f.name,f.description,f.runtime_id,f.enabled,f.state,f.generation,f.policy_epoch,f.active_deployment_id,f.created_at,f.updated_at),
  jsonb_build_array(d.id,d.project_id,d.environment,d.function_id,d.version_id,d.configuration_id,d.state,d.expected_generation,d.activation_generation,d.cancel_requested_at,d.updated_at),
  jsonb_build_array(v.id,v.project_id,v.environment,v.function_id,v.build_id,v.runtime_id,v.object_id,v.number),
  jsonb_build_array(c.id,c.project_id,c.environment,c.function_id,c.revision,c.content_hash),
  jsonb_build_array(r.id,r.runtime_key,r.status,r.language,r.toolchain_version,r.image_digest,r.adapter_digest,r.os,r.arch,r.protocol,r.family),
  jsonb_build_array(o.id,o.project_id,o.environment,o.kind,o.storage_key,o.sha256,o.size_bytes,o.state,o.storage_charge_state,o.storage_charged_bytes,o.storage_charge_ref,o.storage_charged_at),
  jsonb_build_array(b.id,b.project_id,b.environment,b.function_id,b.source_id,b.runtime_id,b.state)
 )::text,'UTF8')),'hex')
 FROM projects p
 JOIN functions_functions f ON f.project_id=p.id AND f.environment=p.environment::text
 JOIN functions_deployments d ON d.id=f.active_deployment_id AND d.project_id=f.project_id AND d.environment=f.environment AND d.function_id=f.id
 JOIN functions_versions v ON v.id=d.version_id AND v.project_id=f.project_id AND v.environment=f.environment AND v.function_id=f.id
 JOIN functions_configurations c ON c.id=d.configuration_id AND c.project_id=f.project_id AND c.environment=f.environment AND c.function_id=f.id
 JOIN functions_runtimes r ON r.id=v.runtime_id
 JOIN functions_objects o ON o.id=v.object_id AND o.project_id=f.project_id AND o.environment=f.environment
 JOIN functions_builds b ON b.id=v.build_id AND b.project_id=f.project_id AND b.environment=f.environment AND b.function_id=f.id AND b.runtime_id=v.runtime_id
 WHERE p.id=$1 AND p.developer_id=$2 AND f.id=$3 AND d.id=$4 AND f.environment=$5
 AND f.state IN ('enabled','disabled') AND f.enabled=(f.state='enabled')
 AND d.state='active' AND d.cancel_requested_at IS NULL
 AND d.activation_generation IS NOT NULL AND d.activation_generation>=0 AND d.activation_generation<=f.generation
 AND r.status='qualified' AND o.kind='artifact' AND o.state='verified'
 AND o.storage_charge_state='charged' AND o.storage_charged_bytes=o.size_bytes
 AND b.state='succeeded'
 FOR UPDATE OF f,d FOR SHARE OF v,c,r,o,b`, p.ProjectID, p.DeveloperID, function, deployment, environment).Scan(&snapshot.generation, &snapshot.epoch, &snapshot.digest)
	if err != nil || snapshot.generation < 0 || snapshot.generation == math.MaxInt64 || snapshot.epoch < 0 || snapshot.epoch == math.MaxInt64 || len(snapshot.digest) != 64 {
		return nativeEnableSnapshot{}, ErrUnavailable
	}
	snapshot.environment = environment
	return snapshot, nil
}

func (v *NativeEnableValidator) ValidateEnable(ctx context.Context, tx *sql.Tx, p Principal, function, deployment uuid.UUID) (bool, error) {
	if v == nil || v.qualify == nil || ctx == nil || tx == nil || !p.valid() || function == uuid.Nil || deployment == uuid.Nil {
		return false, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if ctx.Err() != nil {
		return false, ErrUnavailable
	}
	before, err := currentNativeEnable(ctx, tx, p, function, deployment)
	if err != nil {
		return false, ErrUnavailable
	}
	decision, err := v.qualify(ctx, tx, persistence.Scope{ProjectID: p.ProjectID, OwnerID: p.DeveloperID, Environment: before.environment}, function, deployment)
	if err != nil || ctx.Err() != nil {
		return false, ErrUnavailable
	}
	after, err := currentNativeEnable(ctx, tx, p, function, deployment)
	if err != nil || before != after || ctx.Err() != nil {
		return false, ErrUnavailable
	}
	return decision, nil
}

var _ EnableValidator = (*NativeEnableValidator)(nil)
