package deployments

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"reflect"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"time"
)

func canonicalJSON(b []byte) ([]byte, error) {
	if fnruntime.ValidateJSON(b, 320<<10) != nil {
		return nil, ErrUnavailable
	}
	var v any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if d.Decode(&v) != nil {
		return nil, ErrUnavailable
	}
	return json.Marshal(v)
}
func candidate(ctx context.Context, tx *sql.Tx, p Principal, env string, fid uuid.UUID, gen, epoch int64, req Create) (Candidate, error) {
	c := Candidate{ProjectID: p.ProjectID, Environment: env, FunctionID: fid, Generation: gen, PolicyEpoch: epoch, DeploymentID: uuid.New(), JobID: uuid.New(), VersionID: req.VersionID, ConfigurationID: req.ConfigurationID}
	var objectState, chargeState, runtimeState, buildState string
	e := tx.QueryRowContext(ctx, `SELECT v.object_id,r.id,r.runtime_key,r.image_digest,r.adapter_digest,r.language,r.family,r.os,r.arch,r.status,o.sha256,o.state,o.storage_charge_state,b.state
 FROM functions_versions v JOIN functions_runtimes r ON r.id=v.runtime_id JOIN functions_objects o ON o.id=v.object_id JOIN functions_builds b ON b.id=v.build_id
 WHERE v.id=$1 AND v.project_id=$2 AND v.environment=$3 AND v.function_id=$4
 AND o.project_id=v.project_id AND o.environment=v.environment AND o.kind='artifact'
 AND b.project_id=v.project_id AND b.environment=v.environment AND b.function_id=v.function_id
 FOR SHARE OF v,r,o,b`, req.VersionID, p.ProjectID, env, fid).Scan(&c.ArtifactID, &c.RuntimeID, &c.RuntimeKey, &c.RuntimeImageSHA256, &c.AdapterSHA256, &c.Language, &c.Family, &c.OS, &c.Arch, &runtimeState, &c.ArtifactSHA256, &objectState, &chargeState, &buildState)
	if errors.Is(e, sql.ErrNoRows) {
		return c, ErrNotFound
	}
	if e != nil {
		return c, e
	}
	profile, ok := fnruntime.Profiles()[c.Language]
	if !ok || profile.Family != c.Family || c.OS != "linux" || (c.Arch != "amd64" && c.Arch != "arm64") || runtimeState != "qualified" || objectState != "verified" || chargeState != "charged" || buildState != "succeeded" || !validDigest(c.ArtifactSHA256) || !validDigest(c.RuntimeImageSHA256) || !validDigest(c.AdapterSHA256) {
		return c, ErrUnavailable
	}
	c.ManifestSHA256, e = ManifestIdentityDigest(ctx, tx, p.ProjectID, env, fid, req.VersionID)
	if e != nil {
		return c, e
	}
	var snapErr error
	c.ConfigurationHash, c.Resources, c.ConfigurationSnapshotSHA256, snapErr = configurationSnapshot(ctx, tx, p.ProjectID, env, fid, req.ConfigurationID, true)
	if snapErr != nil {
		return c, snapErr
	}
	clock, e := now(ctx, tx)
	if e != nil {
		return c, e
	}
	c.DeadlineAt = clock.Add(time.Duration(c.Resources.DeadlineSeconds) * time.Second)
	return c, nil
}
func (s *Store) Prepare(ctx context.Context, p Principal, fid, key uuid.UUID, req Create) (Deployment, error) {
	return s.prepare(ctx, p, fid, key, req, nil)
}
func (s *Store) Rollback(ctx context.Context, p Principal, fid, key uuid.UUID, req Rollback) (Deployment, error) {
	if req.TargetDeploymentID == uuid.Nil || req.ExpectedGeneration < 0 {
		return Deployment{}, ErrInvalid
	}
	return s.prepare(ctx, p, fid, key, Create{}, &req)
}
func (s *Store) prepare(ctx context.Context, p Principal, fid, key uuid.UUID, req Create, rollback *Rollback) (Deployment, error) {
	var out Deployment
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil || fid == uuid.Nil || key == uuid.Nil || (rollback == nil && (req.VersionID == uuid.Nil || req.ConfigurationID == uuid.Nil)) {
		return out, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := begin(ctx, s)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	// Serializes capacity checks across projects, before any tenant authority lock.
	if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, AdmissionLock); e != nil {
		return out, e
	}
	env, gen, epoch, e := lock(ctx, tx, p, fid)
	if e != nil {
		return out, e
	}
	op := "M24"
	var request any = struct {
		FunctionID uuid.UUID
		Body       Create
	}{fid, req}
	if rollback != nil {
		op = "M28"
		request = struct {
			FunctionID uuid.UUID
			Body       Rollback
		}{fid, *rollback}
	}
	replayed, found, hash, e := replay(ctx, tx, p, env, op, fid, key, request)
	if e != nil {
		return out, e
	}
	if found {
		return replayed, tx.Commit()
	}
	var rollbackID any
	if rollback != nil {
		if gen != rollback.ExpectedGeneration {
			return out, ErrConflict
		}
		target, e := deployment(ctx, tx, p, env, fid, rollback.TargetDeploymentID)
		if e != nil {
			return out, e
		}
		if target.State != "active" && target.State != "superseded" {
			return out, ErrConflict
		}
		if target.CancelRequested {
			return out, ErrConflict
		}
		req = Create{target.VersionID, target.ConfigurationID}
		rollbackID = target.ID
	}
	if s.Validator == nil || len(s.ProfileKeys) == 0 || !validDigest(s.AdmissionPolicySHA256) {
		return out, ErrUnavailable
	}
	c, e := candidate(ctx, tx, p, env, fid, gen, epoch, req)
	if e != nil {
		return out, e
	}
	beforeNative, e := candidateSnapshot(ctx, tx, c)
	if e != nil {
		return out, e
	}
	receipt, e := s.Validator.Validate(ctx, tx, c)
	if e != nil {
		return out, ErrUnavailable
	}
	clock, e := now(ctx, tx)
	if e != nil {
		return out, e
	}
	profile, e := validateProfile(receipt, s.ProfileKeys, c, s.AdmissionPolicySHA256, clock)
	if e != nil {
		return out, e
	}
	afterNative, e := candidateSnapshot(ctx, tx, c)
	if e != nil || beforeNative != afterNative {
		return out, ErrUnavailable
	}
	// The qualified validator shares this transaction. Recheck the actual native
	// candidate after it returns, preserving the original allocation deadline and
	// identifiers rather than treating a recognizable digest as current identity.
	currentEnv, currentGeneration, currentEpoch, e := lock(ctx, tx, p, fid)
	if e != nil || currentEnv != env || currentGeneration != gen || currentEpoch != epoch {
		return out, ErrUnavailable
	}
	fresh, e := candidate(ctx, tx, p, env, fid, gen, epoch, req)
	if e != nil {
		return out, ErrUnavailable
	}
	fresh.DeploymentID, fresh.JobID, fresh.DeadlineAt = c.DeploymentID, c.JobID, c.DeadlineAt
	clock, e = now(ctx, tx)
	if e != nil || !reflect.DeepEqual(fresh, c) || !c.DeadlineAt.After(clock) || !profile.ExpiresAt.After(clock) {
		return out, ErrUnavailable
	}
	var projectPending, globalPending int
	e = tx.QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE project_id=$1),count(*) FROM functions_jobs WHERE kind='readiness' AND state IN ('queued','leased','running','retry_wait')`, p.ProjectID).Scan(&projectPending, &globalPending)
	if e != nil {
		return out, e
	}
	if projectPending >= profile.MaxProjectPending || globalPending >= profile.MaxGlobalPending {
		return out, ErrQuota
	}
	encoded, e := canonicalSigned(receipt)
	if e != nil {
		return out, e
	}
	sha := digest(encoded)
	// All insertion timestamps use actual clock after lock waits. No backdated
	// transaction-start now() rows can leak into catalog signed snapshots.
	e = tx.QueryRowContext(ctx, `INSERT INTO functions_deployments(id,project_id,environment,function_id,version_id,configuration_id,state,expected_generation,rollback_of,readiness_profile,readiness_profile_digest,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,'preparing',$7,$8,$9,$10,clock_timestamp(),clock_timestamp()) RETURNING created_at`, c.DeploymentID, p.ProjectID, env, fid, req.VersionID, req.ConfigurationID, gen, rollbackID, encoded, sha).Scan(&out.CreatedAt)
	if e != nil {
		return out, e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO functions_jobs(id,project_id,environment,kind,function_id,deployment_id,state,available_at,deadline_at,created_at,updated_at) VALUES($1,$2,$3,'readiness',$4,$5,'queued',clock_timestamp(),$6,clock_timestamp(),clock_timestamp())`, c.JobID, p.ProjectID, env, fid, c.DeploymentID, c.DeadlineAt)
	if e != nil {
		return out, e
	}
	out.ID = c.DeploymentID
	out.ProjectID = p.ProjectID
	out.Environment = env
	out.FunctionID = fid
	out.VersionID = req.VersionID
	out.ConfigurationID = req.ConfigurationID
	out.State = "preparing"
	if e = finish(ctx, tx, p, env, op, fid, key, hash, out, map[string]any{"profile_sha256": sha, "job_id": c.JobID}); e != nil {
		return Deployment{}, e
	}
	return out, tx.Commit()
}

// Queryer is satisfied by *sql.Tx and *sql.DB.
type Queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// configurationSnapshot assembles the readiness configuration facts exactly
// once for both callers: prepare (lock=true, inside its transaction) and the
// independent observer (lock=false, read-only). Values are only digested;
// they are never returned. Errors never include row values.
func configurationSnapshot(ctx context.Context, q Queryer, project uuid.UUID, env string, fid, cfg uuid.UUID, lock bool) (hash string, res Resources, snapshotSHA string, err error) {
	var e error
	var limits, snapshot []byte
	lockConfig, lockSecrets := "", ""
	if lock {
		lockConfig, lockSecrets = " FOR SHARE", " FOR SHARE OF r,s,v"
	}
	e = q.QueryRowContext(ctx, `SELECT content_hash,limits,jsonb_build_object('environment_variables',environment_variables,'limits',limits,'invocation_policy',invocation_policy,'retry_policy',retry_policy) FROM functions_configurations WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4`+lockConfig, cfg, project, env, fid).Scan(&hash, &limits, &snapshot)
	if errors.Is(e, sql.ErrNoRows) {
		return "", Resources{}, "", ErrNotFound
	}
	if e != nil {
		return "", Resources{}, "", e
	}
	if !validDigest(hash) {
		return "", Resources{}, "", ErrUnavailable
	}
	var l struct {
		Memory   int `json:"memory_mib"`
		CPU      int `json:"cpu_millis"`
		Deadline int `json:"deadline_seconds"`
		Tmp      int `json:"tmp_mib"`
	}
	if strict(limits, &l) != nil {
		return "", Resources{}, "", ErrUnavailable
	}
	res = Resources{l.Memory, l.CPU, 64, l.Tmp, l.Deadline, 1 << 20}
	// Lock secret revocation authority without loading ciphertext. Grant rows and
	// secret references are immutable configuration descendants; the validator must
	// freshly check exact broker ceilings/policies inside this same transaction.
	rows, e := q.QueryContext(ctx, `SELECT s.revoked OR v.revoked OR v.purged_at IS NOT NULL OR s.deleted_at IS NOT NULL FROM functions_secret_refs r JOIN functions_secrets s ON s.id=r.secret_id JOIN functions_secret_versions v ON v.id=r.version_id WHERE r.configuration_id=$1 AND r.project_id=$2 AND r.environment=$3`+lockSecrets, cfg, project, env)
	if e != nil {
		return "", Resources{}, "", e
	}
	bad := false
	for rows.Next() {
		var revoked bool
		if e = rows.Scan(&revoked); e != nil {
			rows.Close()
			return "", Resources{}, "", e
		}
		bad = bad || revoked
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return "", Resources{}, "", e
	}
	if bad {
		return "", Resources{}, "", ErrUnavailable
	}
	var refs, grants []byte
	e = q.QueryRowContext(ctx, `SELECT coalesce((SELECT jsonb_agg(jsonb_build_object('secret_id',secret_id,'version_id',version_id,'name',name) ORDER BY name) FROM functions_secret_refs WHERE configuration_id=$1 AND project_id=$2 AND environment=$3),'[]'::jsonb),coalesce((SELECT jsonb_agg(jsonb_build_object('service',service,'actions',actions,'resources',resources,'mode',mode,'limits',limits) ORDER BY service) FROM functions_grants WHERE configuration_id=$1 AND project_id=$2 AND environment=$3),'[]'::jsonb)`, cfg, project, env).Scan(&refs, &grants)
	if e != nil {
		return "", Resources{}, "", e
	}
	combined, _ := json.Marshal(struct{ Configuration, Secrets, Grants json.RawMessage }{snapshot, refs, grants})
	normalized, e := canonicalJSON(combined)
	if e != nil {
		return "", Resources{}, "", e
	}
	return hash, res, digest(normalized), nil
}

// ObservedConfiguration is the lock-free, read-only path for the independent
// observer: content hash, resources and ConfigurationSnapshotSHA256, computed
// by the same code (canonicalJSON, digest) as prepare. No value is returned.
func ObservedConfiguration(ctx context.Context, q Queryer, project uuid.UUID, env string, fid, cfg uuid.UUID) (string, Resources, string, error) {
	return configurationSnapshot(ctx, q, project, env, fid, cfg, false)
}
