package workerengine

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/management"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func canonicalReadinessJSON(raw []byte) ([]byte, error) {
	if fnruntime.ValidateJSON(raw, 320<<10) != nil {
		return nil, ErrUnavailable
	}
	var v any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if d.Decode(&v) != nil {
		return nil, ErrUnavailable
	}
	return json.Marshal(v)
}

// Historical validation proves original immutable allocation, not current effect
// authority. Revoked runtimes/epochs/policies must not prevent proven cleanup.
func (s *Store) readinessProfile(ctx context.Context, tx *sql.Tx, j Job, live bool) (deployments.Profile, string, error) {
	var p deployments.Profile
	var stored []byte
	var sha string
	var project, function, version, config, job uuid.UUID
	var env, jobKind string
	var expected int64
	if s == nil || len(s.ReadinessKeys) == 0 || j.Kind != "readiness" || j.DeploymentID == nil || j.VersionID == nil || j.ConfigurationID == nil || j.ArtifactID == nil {
		return p, "", ErrUnavailable
	}
	var deadlineMatches bool
	e := tx.QueryRowContext(ctx, `SELECT d.project_id,d.environment,d.function_id,d.version_id,d.configuration_id,d.expected_generation,d.readiness_profile,d.readiness_profile_digest,j.id,j.kind,j.deadline_at=$3 FROM functions_deployments d JOIN functions_jobs j ON j.deployment_id=d.id AND j.project_id=d.project_id AND j.environment=d.environment AND j.function_id=d.function_id WHERE d.id=$1 AND j.id=$2 FOR SHARE OF d`, j.DeploymentID, j.ID, j.DeadlineAt).Scan(&project, &env, &function, &version, &config, &expected, &stored, &sha, &job, &jobKind, &deadlineMatches)
	if e != nil {
		return p, "", ErrUnavailable
	}
	p, e = deployments.ParseRecordedProfile(stored, sha, s.ReadinessKeys)
	if e != nil {
		return p, "", ErrUnavailable
	}
	c := p.Candidate
	if project != j.ProjectID || env != j.Environment || function != j.FunctionID || version != *j.VersionID || config != *j.ConfigurationID || job != j.ID || jobKind != "readiness" || !deadlineMatches || c.ProjectID != j.ProjectID || c.Environment != j.Environment || c.FunctionID != j.FunctionID || c.DeploymentID != *j.DeploymentID || c.JobID != j.ID || c.VersionID != *j.VersionID || c.ConfigurationID != *j.ConfigurationID || c.Generation != expected || c.PolicyEpoch != j.PolicyEpoch || c.ArtifactID != *j.ArtifactID || c.RuntimeID != j.RuntimeID || c.RuntimeKey != j.RuntimeKey || !c.DeadlineAt.Equal(j.DeadlineAt) {
		return p, "", ErrUnavailable
	}
	if !live {
		return p, sha, nil
	}
	if !validDigest(s.ReadinessPolicyHash) || p.AdmissionPolicySHA256 != s.ReadinessPolicyHash || c.PolicyEpoch != j.PolicyEpoch {
		return p, "", ErrStale
	}
	var generation int64
	if tx.QueryRowContext(ctx, `SELECT generation FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3`, j.FunctionID, j.ProjectID, j.Environment).Scan(&generation) != nil || generation != c.Generation {
		return p, "", ErrStale
	}
	var artifactID, runtimeID uuid.UUID
	var artifactSHA, objState, chargeState, buildState string
	var runtime Runtime
	e = tx.QueryRowContext(ctx, `SELECT v.object_id,v.runtime_id,o.sha256,o.state,o.storage_charge_state,b.state,r.runtime_key,r.language,r.toolchain_version,r.image_digest,r.adapter_digest,r.os,r.arch,r.protocol,r.status,r.capabilities,r.family
 FROM functions_versions v JOIN functions_builds b ON b.id=v.build_id AND b.project_id=v.project_id AND b.environment=v.environment AND b.function_id=v.function_id AND b.runtime_id=v.runtime_id
 JOIN functions_objects o ON o.id=v.object_id AND o.project_id=v.project_id AND o.environment=v.environment AND o.kind='artifact' JOIN functions_runtimes r ON r.id=v.runtime_id
 WHERE v.id=$1 AND v.project_id=$2 AND v.environment=$3 AND v.function_id=$4 FOR SHARE OF v,b,o,r`, j.VersionID, j.ProjectID, j.Environment, j.FunctionID).Scan(&artifactID, &runtimeID, &artifactSHA, &objState, &chargeState, &buildState, &runtime.ID, &runtime.Language, &runtime.ToolchainVersion, &runtime.ImageDigest, &runtime.AdapterDigest, &runtime.OS, &runtime.Arch, &runtime.Protocol, &runtime.Status, &runtime.Capabilities, &runtime.Family)
	if e != nil {
		return p, "", ErrUnavailable
	}
	manifestSHA, e := deployments.ManifestIdentityDigest(ctx, tx, j.ProjectID, j.Environment, j.FunctionID, *j.VersionID)
	if e != nil || artifactID != c.ArtifactID || runtimeID != c.RuntimeID || artifactSHA != c.ArtifactSHA256 || objState != "verified" || chargeState != "charged" || buildState != "succeeded" || manifestSHA != c.ManifestSHA256 || runtime.ID != c.RuntimeKey || runtime.Language != c.Language || runtime.Family != c.Family || runtime.ImageDigest != c.RuntimeImageSHA256 || runtime.AdapterDigest != c.AdapterSHA256 || runtime.OS != c.OS || runtime.Arch != c.Arch || runtime.Protocol != fnruntime.Protocol || runtime.Status != "qualified" {
		return p, "", ErrUnavailable
	}
	var hash string
	var limits, snapshot, refs, grants []byte
	e = tx.QueryRowContext(ctx, `SELECT content_hash,limits,jsonb_build_object('environment_variables',environment_variables,'limits',limits,'invocation_policy',invocation_policy,'retry_policy',retry_policy) FROM functions_configurations WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR SHARE`, j.ConfigurationID, j.ProjectID, j.Environment, j.FunctionID).Scan(&hash, &limits, &snapshot)
	if e != nil {
		return p, "", ErrUnavailable
	}
	var l struct {
		Memory   int `json:"memory_mib"`
		CPU      int `json:"cpu_millis"`
		Deadline int `json:"deadline_seconds"`
		Tmp      int `json:"tmp_mib"`
	}
	normalized, e := canonicalReadinessJSON(limits)
	if e != nil {
		return p, "", ErrUnavailable
	}
	d := json.NewDecoder(bytes.NewReader(normalized))
	d.DisallowUnknownFields()
	if d.Decode(&l) != nil || hash != c.ConfigurationHash || l.Memory != c.Resources.MemoryMiB || l.CPU != c.Resources.CPUMillis || l.Deadline != c.Resources.DeadlineSeconds || l.Tmp != c.Resources.TmpMiB {
		return p, "", ErrUnavailable
	}
	e = tx.QueryRowContext(ctx, `SELECT coalesce((SELECT jsonb_agg(jsonb_build_object('secret_id',secret_id,'version_id',version_id,'name',name) ORDER BY name) FROM functions_secret_refs WHERE configuration_id=$1),'[]'::jsonb),coalesce((SELECT jsonb_agg(jsonb_build_object('service',service,'actions',actions,'resources',resources,'mode',mode,'limits',limits) ORDER BY service) FROM functions_grants WHERE configuration_id=$1),'[]'::jsonb),NOT EXISTS(SELECT 1 FROM functions_secret_refs x JOIN functions_secrets s ON s.id=x.secret_id JOIN functions_secret_versions v ON v.id=x.version_id WHERE x.configuration_id=$1 AND (s.revoked OR s.deleted_at IS NOT NULL OR v.revoked OR v.purged_at IS NOT NULL))`, j.ConfigurationID).Scan(&refs, &grants, &deadlineMatches)
	if e != nil || !deadlineMatches {
		return p, "", ErrUnavailable
	}
	combined, _ := json.Marshal(struct{ Configuration, Secrets, Grants json.RawMessage }{snapshot, refs, grants})
	normalized, e = canonicalReadinessJSON(combined)
	if e != nil || digest(normalized) != c.ConfigurationSnapshotSHA256 {
		return p, "", ErrUnavailable
	}
	clock, e := now(ctx, tx)
	if e != nil || !j.DeadlineAt.After(clock) || !p.ExpiresAt.After(clock) {
		return p, "", ErrStale
	}
	return p, sha, nil
}
func (s *Store) attachReadiness(ctx context.Context, tx *sql.Tx, j *Job) error {
	if j.Kind != "readiness" {
		return nil
	}
	p, sha, e := s.readinessProfile(ctx, tx, *j, true)
	if e != nil {
		return e
	}
	j.ReadinessProfile = &p
	j.ReadinessProfileDigest = sha
	return nil
}
func (s *Store) historicalReadiness(ctx context.Context, tx *sql.Tx, j Job) (deployments.Resources, error) {
	if j.ReadinessProfile == nil || !validDigest(j.ReadinessProfileDigest) {
		return deployments.Resources{}, ErrUnavailable
	}
	p, sha, e := s.readinessProfile(ctx, tx, j, false)
	if e != nil || sha != j.ReadinessProfileDigest {
		return deployments.Resources{}, ErrUnavailable
	}
	a, _ := json.Marshal(p)
	b, _ := json.Marshal(j.ReadinessProfile)
	if !bytes.Equal(a, b) {
		return deployments.Resources{}, ErrUnavailable
	}
	return p.Candidate.Resources, nil
}

// Readiness strips secret/grant references but must not silently substitute the
// nonsecret configuration or metadata passed to the fixed probe adapter.
func readinessConfiguration(ctx context.Context, tx *sql.Tx, j Job, out *management.Configuration) error {
	if out == nil || j.ReadinessProfile == nil {
		return ErrUnavailable
	}
	var expected management.Configuration
	var variables, policy, retry []byte
	e := tx.QueryRowContext(ctx, `SELECT id,project_id,environment,function_id,revision,created_at,environment_variables,invocation_policy,retry_policy FROM functions_configurations WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR SHARE`, j.ConfigurationID, j.ProjectID, j.Environment, j.FunctionID).Scan(&expected.ID, &expected.ProjectID, &expected.Environment, &expected.FunctionID, &expected.Revision, &expected.CreatedAt, &variables, &policy, &retry)
	if e != nil || json.Unmarshal(variables, &expected.EnvironmentVariables) != nil || json.Unmarshal(policy, &expected.InvocationPolicy) != nil || json.Unmarshal(retry, &expected.RetryPolicy) != nil {
		return ErrUnavailable
	}
	got := *out
	got.Secrets = nil
	got.Grants = nil
	r := j.ReadinessProfile.Candidate.Resources
	expected.Limits = management.ResourceLimits{MemoryMiB: r.MemoryMiB, CPUMillis: r.CPUMillis, DeadlineSeconds: r.DeadlineSeconds, TmpMiB: r.TmpMiB}
	a, _ := json.Marshal(got)
	b, _ := json.Marshal(expected)
	if !bytes.Equal(a, b) {
		return ErrUnavailable
	}
	return nil
}
