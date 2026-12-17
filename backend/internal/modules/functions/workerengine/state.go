package workerengine

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"regexp"
	"superso.io/core/internal/modules/functions/security"
	"time"
)

var runtimePattern = regexp.MustCompile(`^[a-z][a-z0-9.-]{2,79}$`)

func kind(s string) bool     { return s == "build" || s == "execution" || s == "readiness" }
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func poolOrdinal(s string) int {
	switch s {
	case "build":
		return 2001
	case "execution":
		return 2002
	default:
		return 2003
	}
}
func peer(ctx context.Context, tx *sql.Tx, p Peer, lock bool) (json.RawMessage, error) {
	if p.ID == uuid.Nil || !kind(p.Pool) || !validDigest(p.CertificateFingerprint) {
		return nil, ErrDenied
	}
	q := `SELECT capabilities FROM functions_workers WHERE id=$1 AND pool=$2 AND certificate_fingerprint=$3 AND state='active' AND revoked_at IS NULL`
	if lock {
		q += ` FOR SHARE`
	}
	var caps json.RawMessage
	err := tx.QueryRowContext(ctx, q, p.ID, p.Pool, p.CertificateFingerprint).Scan(&caps)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDenied
	}
	return caps, err
}
func project(ctx context.Context, tx *sql.Tx, id uuid.UUID, environment string) error {
	var available bool
	err := tx.QueryRowContext(ctx, `SELECT environment::text=$2 AND status='active' AND NOT is_archived AND NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=projects.id AND kind='internal_project_delete') FROM projects WHERE id=$1 FOR UPDATE`, id, environment).Scan(&available)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !available {
		return ErrStale
	}
	return err
}
func loadJob(ctx context.Context, tx *sql.Tx, id uuid.UUID) (Job, error) {
	var j Job
	err := tx.QueryRowContext(ctx, `SELECT id,project_id,environment,kind,function_id,coalesce(build_id,deployment_id,execution_id),build_id,deployment_id,execution_id,deadline_at FROM functions_jobs WHERE id=$1`, id).Scan(&j.ID, &j.ProjectID, &j.Environment, &j.Kind, &j.FunctionID, &j.ResourceID, &j.BuildID, &j.DeploymentID, &j.ExecutionID, &j.DeadlineAt)
	if errors.Is(err, sql.ErrNoRows) {
		return j, ErrStale
	}
	if err != nil {
		return j, err
	}
	var state string
	var enabled bool
	err = tx.QueryRowContext(ctx, `SELECT policy_epoch,state,enabled FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, j.FunctionID, j.ProjectID, j.Environment).Scan(&j.PolicyEpoch, &state, &enabled)
	if err != nil {
		return j, err
	}
	if state == "deleting" || state == "deleted" || j.Kind == "execution" && (!enabled || state != "enabled") {
		return j, ErrStale
	}
	switch j.Kind {
	case "build":
		var canceled bool
		var sourceObject uuid.UUID
		err = tx.QueryRowContext(ctx, `SELECT b.runtime_id,b.source_id,s.object_id,b.cancel_requested_at IS NOT NULL,b.state FROM functions_builds b JOIN functions_sources s ON s.id=b.source_id JOIN functions_objects o ON o.id=s.object_id WHERE b.id=$1 AND s.state='validated' AND o.state='verified' FOR UPDATE OF b FOR SHARE OF s,o`, j.BuildID).Scan(&j.RuntimeID, &j.SourceID, &sourceObject, &canceled, &state)
		if err != nil {
			return j, err
		}
		if canceled || (state != "queued" && state != "retry_wait" && state != "leased" && state != "running") {
			return j, ErrStale
		}
		j.SourceObjectID = &sourceObject
	case "execution":
		var deployment uuid.UUID
		var canceled bool
		err = tx.QueryRowContext(ctx, `SELECT deployment_id,actor_type,actor_key_id,subject_id,cancel_requested_at IS NOT NULL,state FROM functions_executions WHERE id=$1 FOR UPDATE`, j.ExecutionID).Scan(&deployment, &j.ActorType, &j.ActorKeyID, &j.SubjectID, &canceled, &state)
		if err != nil {
			return j, err
		}
		if canceled || (state != "queued" && state != "retry_wait" && state != "leased" && state != "running") {
			return j, ErrStale
		}
		j.DeploymentID = &deployment
		if j.ActorType == "application" {
			if j.ActorKeyID == nil {
				return j, ErrDenied
			}
			var permissions []byte
			var trusted bool
			err = tx.QueryRowContext(ctx, `SELECT permissions,trusted_server FROM api_keys WHERE id=$1 AND project_id=$2 AND is_active AND (expires_at IS NULL OR expires_at>clock_timestamp()) FOR SHARE`, j.ActorKeyID, j.ProjectID).Scan(&permissions, &trusted)
			if err != nil {
				return j, ErrDenied
			}
			var scopes []string
			if json.Unmarshal(permissions, &scopes) != nil || !security.ApplicationScope(scopes, true) || j.SubjectID == nil && !trusted {
				return j, ErrDenied
			}
		}
	case "readiness":
		var canceled bool
		err = tx.QueryRowContext(ctx, `SELECT cancel_requested_at IS NOT NULL,state FROM functions_deployments WHERE id=$1 FOR UPDATE`, j.DeploymentID).Scan(&canceled, &state)
		if err != nil {
			return j, err
		}
		if canceled || state != "preparing" {
			return j, ErrStale
		}
	default:
		return j, ErrInvalid
	}
	if j.Kind != "build" {
		var artifact, source, build, version, configuration uuid.UUID
		var objectState, runtimeState string
		err = tx.QueryRowContext(ctx, `SELECT v.id,v.runtime_id,v.object_id,v.build_id,b.source_id,d.configuration_id,o.state,r.status FROM functions_deployments d JOIN functions_versions v ON v.id=d.version_id JOIN functions_builds b ON b.id=v.build_id JOIN functions_objects o ON o.id=v.object_id JOIN functions_runtimes r ON r.id=v.runtime_id WHERE d.id=$1 FOR SHARE OF d,v,b,o,r`, j.DeploymentID).Scan(&version, &j.RuntimeID, &artifact, &build, &source, &configuration, &objectState, &runtimeState)
		if err != nil {
			return j, err
		}
		if objectState != "verified" || runtimeState != "qualified" {
			return j, ErrUnavailable
		}
		j.VersionID = &version
		j.ArtifactID = &artifact
		j.BuildID = &build
		j.SourceID = &source
		j.ConfigurationID = &configuration
	}
	err = tx.QueryRowContext(ctx, `SELECT runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,status,capabilities,family FROM functions_runtimes WHERE id=$1 AND status='qualified' FOR SHARE`, j.RuntimeID).Scan(&j.Runtime.ID, &j.Runtime.Language, &j.Runtime.ToolchainVersion, &j.Runtime.ImageDigest, &j.Runtime.AdapterDigest, &j.Runtime.OS, &j.Runtime.Arch, &j.Runtime.Protocol, &j.Runtime.Status, &j.Runtime.Capabilities, &j.Runtime.Family)
	if errors.Is(err, sql.ErrNoRows) {
		return j, ErrUnavailable
	}
	j.RuntimeKey = j.Runtime.ID
	return j, err
}
func now(ctx context.Context, tx *sql.Tx) (time.Time, error) {
	var t time.Time
	err := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&t)
	return t, err
}
