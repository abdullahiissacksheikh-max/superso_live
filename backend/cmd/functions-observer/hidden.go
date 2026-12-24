package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/observer"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// HiddenFacts: rebuild digest-only subjects through the read-only role.
// Each query mirrors the API code that builds the hashed subject, minus row
// locks (the role has no UPDATE privilege; the observer never writes).
// hiddenLimit = verifier maxCandidates + 1, so an overflow is refused.
const hiddenLimit = 257

var _ observer.HiddenFacts = facts{}

// ExpiredPreparations mirrors workerengine.TimeoutPreparations
// (queued_preparation.go): the same columns, coalesce and UTC normalization,
// restricted to the pinned projects.
func (f facts) ExpiredPreparations(ctx context.Context, projects []uuid.UUID) ([]w.PreparationExpiry, error) {
	ids := make([]string, 0, len(projects))
	for _, p := range projects {
		ids = append(ids, p.String())
	}
	rows, e := f.db.QueryContext(ctx, `SELECT project_id,function_id,coalesce(build_id,deployment_id),id,environment,kind,deadline_at
 FROM functions_jobs WHERE project_id=ANY($1::uuid[]) AND environment IN ('development','production') AND kind IN ('build','readiness') AND state='queued' AND deadline_at<=clock_timestamp()
 ORDER BY deadline_at,id LIMIT $2`, ids, hiddenLimit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []w.PreparationExpiry
	for rows.Next() {
		var v w.PreparationExpiry
		if e = rows.Scan(&v.ProjectID, &v.FunctionID, &v.ResourceID, &v.JobID, &v.Environment, &v.Kind, &v.Deadline); e != nil {
			return nil, e
		}
		v.Deadline = v.Deadline.UTC()
		out = append(out, v)
	}
	return out, rows.Err()
}

// PendingActivations mirrors persistence.activateTx (transactions.go): a
// ready, uncancelled deployment of a function that is not being deleted,
// with a qualified runtime, verified artifact, succeeded build and existing
// configuration.
func (f facts) PendingActivations(ctx context.Context, project uuid.UUID, environment string) ([]observer.Activation, error) {
	rows, e := f.db.QueryContext(ctx, `SELECT d.function_id,d.id FROM functions_deployments d
 JOIN functions_functions fn ON fn.id=d.function_id AND fn.project_id=d.project_id AND fn.environment=d.environment
 JOIN functions_versions v ON v.id=d.version_id JOIN functions_runtimes r ON r.id=v.runtime_id
 JOIN functions_objects o ON o.id=v.object_id JOIN functions_builds b ON b.id=v.build_id
 JOIN functions_configurations c ON c.id=d.configuration_id
 WHERE d.project_id=$1 AND d.environment=$2 AND d.cancel_requested_at IS NULL AND d.state='ready'
 AND fn.state NOT IN ('deleting','deleted') AND r.status='qualified' AND o.state='verified' AND b.state='succeeded'
 ORDER BY d.id LIMIT $3`, project, environment, hiddenLimit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []observer.Activation
	for rows.Next() {
		var a observer.Activation
		if e = rows.Scan(&a.Function, &a.Deployment); e != nil {
			return nil, e
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// InvocationAuthorities mirrors execution.deploymentFor (admission.go) for
// every enabled function with an active deployment; a function whose chain
// the API would refuse is skipped. DeadlineAt stays zero, as Qualify hashes it.
func (f facts) InvocationAuthorities(ctx context.Context, project uuid.UUID, environment string) ([]execution.DeploymentAuthority, error) {
	rows, e := f.db.QueryContext(ctx, `SELECT id FROM functions_functions WHERE project_id=$1 AND environment=$2 AND enabled AND state='enabled' AND active_deployment_id IS NOT NULL ORDER BY id LIMIT $3`, project, environment, hiddenLimit)
	if e != nil {
		return nil, e
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return nil, e
		}
		ids = append(ids, id)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return nil, e
	}
	var out []execution.DeploymentAuthority
	for _, id := range ids {
		a, e := f.deploymentFor(ctx, project, environment, id)
		if errors.Is(e, errSkip) {
			continue
		}
		if e != nil {
			return nil, e
		}
		out = append(out, a)
	}
	return out, nil
}

var errSkip = errors.New("not invocable")

// deploymentFor is execution.deploymentFor line for line, without FOR
// UPDATE / FOR SHARE. ErrNotFound/ErrDenied/ErrUnavailable there = errSkip here.
func (f facts) deploymentFor(ctx context.Context, project uuid.UUID, environment string, function uuid.UUID) (execution.DeploymentAuthority, error) {
	var a execution.DeploymentAuthority
	var active *uuid.UUID
	var enabled bool
	var state string
	err := f.db.QueryRowContext(ctx, `SELECT id,active_deployment_id,enabled,state,policy_epoch FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3`, function, project, environment).Scan(&a.FunctionID, &active, &enabled, &state, &a.PolicyEpoch)
	if errors.Is(err, sql.ErrNoRows) {
		return a, errSkip
	}
	if err != nil {
		return a, err
	}
	if !enabled || state != "enabled" || active == nil {
		return a, errSkip
	}
	var runtimeState, objectState, chargeState, deploymentState string
	var vars, limits, policy, retry []byte
	err = f.db.QueryRowContext(ctx, `SELECT d.id,d.version_id,d.configuration_id,v.runtime_id,v.object_id,r.runtime_key,r.image_digest,r.adapter_digest,o.sha256,r.status,o.state,o.storage_charge_state,d.state,v.manifest,c.environment_variables,c.limits,c.invocation_policy,c.retry_policy
 FROM functions_deployments d JOIN functions_versions v ON v.id=d.version_id JOIN functions_runtimes r ON r.id=v.runtime_id JOIN functions_objects o ON o.id=v.object_id AND o.kind='artifact' JOIN functions_configurations c ON c.id=d.configuration_id
 WHERE d.id=$1 AND d.project_id=$2 AND d.environment=$3 AND d.function_id=$4 AND d.cancel_requested_at IS NULL`, *active, project, environment, function).Scan(&a.DeploymentID, &a.VersionID, &a.ConfigurationID, &a.RuntimeID, &a.ArtifactID, &a.RuntimeKey, &a.ImageDigest, &a.AdapterDigest, &a.ArtifactDigest, &runtimeState, &objectState, &chargeState, &deploymentState, &a.Manifest, &vars, &limits, &policy, &retry)
	if errors.Is(err, sql.ErrNoRows) {
		return a, errSkip
	}
	if err != nil {
		return a, err
	}
	if runtimeState != "qualified" || objectState != "verified" || chargeState != "charged" || deploymentState != "active" {
		return a, errSkip
	}
	for _, part := range []struct {
		body []byte
		out  any
	}{{vars, &a.Configuration.EnvironmentVariables}, {limits, &a.Configuration.Limits}, {policy, &a.Configuration.InvocationPolicy}, {retry, &a.Configuration.RetryPolicy}} {
		if json.Unmarshal(part.body, part.out) != nil {
			return a, errSkip
		}
	}
	// No ORDER BY, exactly as the API: row order is the server's. If it ever
	// differs between the two reads, the digests differ and the verifier refuses.
	rows, err := f.db.QueryContext(ctx, `SELECT ref.name,ref.secret_id,ref.version_id,NOT s.revoked AND s.deleted_at IS NULL AND NOT v.revoked AND v.purged_at IS NULL FROM functions_secret_refs ref JOIN functions_secrets s ON s.id=ref.secret_id JOIN functions_secret_versions v ON v.id=ref.version_id WHERE ref.configuration_id=$1`, a.ConfigurationID)
	if err != nil {
		return a, err
	}
	a.Configuration.Secrets = []management.SecretBinding{}
	a.Configuration.Grants = []management.Grant{}
	for rows.Next() {
		var usable bool
		var ref management.SecretBinding
		if err = rows.Scan(&ref.Name, &ref.SecretID, &ref.VersionID, &usable); err != nil {
			rows.Close()
			return a, err
		}
		if !usable {
			rows.Close()
			return a, errSkip
		}
		a.Configuration.Secrets = append(a.Configuration.Secrets, ref)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return a, err
	}
	grants, err := f.db.QueryContext(ctx, `SELECT service,actions,resources,mode,limits FROM functions_grants WHERE configuration_id=$1`, a.ConfigurationID)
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
			return a, errSkip
		}
		grant.MaxCalls = budget.MaxCalls
		grant.Limits.MaxBytes = budget.MaxBytes
		a.Configuration.Grants = append(a.Configuration.Grants, grant)
	}
	return a, grants.Err()
}

// ExecutionScopes and BuildScopes cannot be rebuilt exactly, so they refuse.
// The API hashes the Job and Lease DECRYPTED from the sealed claim reply
// (workerengine resolveTx → WithLogAuthority / workersecrets), not DB rows:
//   - Lease.ExpiresAt and Lease.DeadlineAt are Go times marshalled in the API
//     process's local zone at claim (claim.go: clock.Add(15s)); the stored
//     claim_reply_expires_at has the instant but not that zone representation;
//   - Job.WorkerCapabilities is the claim-time worker row, and Runtime,
//     ReadinessProfile and the re-hydrated BuildProfile would need the claim
//     flow (and build-policy keys) repeated exactly.
func (f facts) ExecutionScopes(context.Context, uuid.UUID, string) ([]workerlogs.Scope, error) {
	return nil, observer.ErrRefused
}
func (f facts) BuildScopes(context.Context, uuid.UUID, string) ([]workerlogs.Scope, error) {
	return nil, observer.ErrRefused
}
