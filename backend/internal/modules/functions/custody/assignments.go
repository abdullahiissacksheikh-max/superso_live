package custody

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/nativeauth"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
)

// AssignmentArtifactPolicy qualifies the retained artifact-signature key for
// THIS original assigned identity on each use. It is read-only and uses tx for
// Core state. LeaseToken is cleared; no key/proof is returned on the wire.
type AssignmentArtifactPolicy interface {
	AllowAssignmentArtifact(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, string) error
}

type Assignments struct {
	db      *sql.DB
	objects *Objects
	keys    map[string]ed25519.PublicKey
	policy  AssignmentArtifactPolicy
}

var _ workerengine.Assignments = (*Assignments)(nil)

// NewAssignments snapshots retained public keys; it provisions no host/runtime,
// native qualification or credential fallback. Current-purpose policy is mandatory.
func NewAssignments(db *sql.DB, objects *Objects, keys map[string]ed25519.PublicKey, policy AssignmentArtifactPolicy) (*Assignments, error) {
	if db == nil || objects == nil || absent(objects.Gateway) || absent(policy) || len(keys) == 0 {
		return nil, ErrUnavailable
	}
	s := &Assignments{db: db, objects: objects, keys: map[string]ed25519.PublicKey{}, policy: policy}
	for id, key := range keys {
		if len(id) < 1 || len(id) > 128 || len(key) != ed25519.PublicKeySize {
			return nil, ErrUnavailable
		}
		s.keys[id] = append(ed25519.PublicKey(nil), key...)
	}
	return s, nil
}
func (s *Assignments) scope(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) (workerengine.Lease, error) {
	if s == nil || s.db == nil || s.objects == nil || absent(s.objects.Gateway) || absent(s.policy) {
		return workerengine.Lease{}, ErrUnavailable
	}
	l, err := workerengine.AssignmentLease(ctx, tx, s.db, p, j)
	if err != nil {
		return workerengine.Lease{}, ErrUnavailable
	}
	return l, nil
}
func (s *Assignments) allowKey(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, key string) error {
	if len(s.keys[key]) != ed25519.PublicKeySize {
		return ErrUnavailable
	}
	before, err := workerengine.AssignmentSnapshot(ctx, tx, s.db, p, j)
	if err != nil {
		return ErrUnavailable
	}
	l.LeaseToken = ""
	cloneID := func(p *uuid.UUID) *uuid.UUID {
		if p == nil {
			return nil
		}
		v := *p
		return &v
	}
	l.ArtifactID = cloneID(l.ArtifactID)
	l.SourceID = cloneID(l.SourceID)
	l.ExecutionAttemptID = cloneID(l.ExecutionAttemptID)
	// Detached key-policy arguments never alias the engine's original authority.
	jobBytes, _ := json.Marshal(j)
	var detached workerengine.Job
	if json.Unmarshal(jobBytes, &detached) != nil {
		return ErrUnavailable
	}
	// BuildProfile derives its unexported policy from the verified original scope;
	// policy sees IDs/digests and must not reinterpret this detached transport copy.
	policyBefore, _ := json.Marshal(struct {
		Job   workerengine.Job
		Lease workerengine.Lease
	}{detached, l})
	if s.policy.AllowAssignmentArtifact(ctx, tx, p, detached, l, key) != nil {
		return ErrUnavailable
	}
	policyAfter, _ := json.Marshal(struct {
		Job   workerengine.Job
		Lease workerengine.Lease
	}{detached, l})
	if !bytes.Equal(policyBefore, policyAfter) {
		return ErrUnavailable
	}
	after, err := workerengine.AssignmentSnapshot(ctx, tx, s.db, p, j)
	if err != nil || before != after {
		return ErrUnavailable
	}
	return nil
}
func assignmentKnownCharge(c accounting.Charge, j workerengine.Job, kind string, limit int64) bool {
	want := strings.Join([]string{"private", j.ProjectID.String(), j.Environment, kind, c.Object.SHA256, c.Object.ID.String()}, "/")
	return c.State == "charged" && c.Bytes.Valid && c.Bytes.Int64 == c.Object.SizeBytes && c.Object.SizeBytes > 0 && c.Object.SizeBytes <= limit && c.Object.Kind == kind && c.Object.State == "verified" && c.Object.StorageKey == want && c.Origin.Valid && c.Reference.Valid && c.ChargedAt.Valid && !c.ReleasedAt.Valid && !c.ReleaseEvidence.Valid
}
func (s *Assignments) buildManifest(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) (string, error) {
	if j.Kind != "build" || j.SourceID == nil || j.SourceObjectID == nil || j.BuildID == nil || j.BuildProfile == nil {
		return "", ErrUnavailable
	}
	assigned := &Assigned{DB: s.db, Objects: s.objects}
	charge, err := assigned.object(ctx, tx, j, l, "source")
	if err != nil || !assignmentKnownCharge(charge, j, "source", 10<<20) {
		return "", ErrUnavailable
	}
	var raw []byte
	var sourceSHA, manifestSHA string
	var ancestry bool
	err = tx.QueryRowContext(ctx, `SELECT source.manifest,r.budget->>'source_sha256',r.budget->>'source_manifest_sha256',source.project_id=b.project_id AND source.environment=b.environment AND source.function_id=b.function_id AND r.project_id=b.project_id AND r.environment=b.environment AND r.settled_at IS NULL FROM functions_builds b JOIN functions_sources source ON source.id=b.source_id JOIN functions_reservations r ON r.build_id=b.id AND r.kind='build' WHERE b.id=$1 AND b.project_id=$2 AND b.environment=$3 AND b.function_id=$4 AND source.id=$5 FOR SHARE OF b,source,r`, j.BuildID, j.ProjectID, j.Environment, j.FunctionID, j.SourceID).Scan(&raw, &sourceSHA, &manifestSHA, &ancestry)
	if err != nil || !ancestry || sourceSHA != charge.Object.SHA256 {
		return "", ErrUnavailable
	}
	manifest, err := fnruntime.ValidateManifest(raw, j.Runtime.Language, j.RuntimeKey)
	if err != nil {
		return "", ErrUnavailable
	}
	canonical, _ := json.Marshal(manifest)
	if digest(canonical) != manifestSHA {
		return "", ErrUnavailable
	}
	return manifestSHA, nil
}
func sameAssignmentID(raw string, want uuid.UUID) bool {
	id, err := uuid.Parse(raw)
	return err == nil && id == want && want != uuid.Nil
}
func (s *Assignments) artifactManifest(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease) (string, string, error) {
	if j.VersionID == nil || j.ArtifactID == nil || j.DeploymentID == nil || j.SourceID == nil || j.BuildID == nil {
		return "", "", ErrUnavailable
	}
	charge, err := (&Assigned{DB: s.db, Objects: s.objects}).object(ctx, tx, j, l, "artifact")
	if err != nil || !assignmentKnownCharge(charge, j, "artifact", 100<<20) {
		return "", "", ErrUnavailable
	}
	var raw, signature []byte
	var key sql.NullString
	var valid bool
	err = tx.QueryRowContext(ctx, `SELECT CASE WHEN octet_length(v.signed_manifest) BETWEEN 1 AND 1048576 THEN v.signed_manifest END,CASE WHEN octet_length(v.manifest_signature)=64 THEN v.manifest_signature END,v.manifest_key_id,v.manifest=convert_from(v.signed_manifest,'UTF8')::jsonb AND v.project_id=d.project_id AND v.environment=d.environment AND v.function_id=d.function_id AND v.runtime_id=$6 AND v.object_id=$7 AND v.build_id=$8 FROM functions_versions v JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$1 AND v.id=$2 AND d.project_id=$3 AND d.environment=$4 AND d.function_id=$5 FOR SHARE OF v,d`, j.DeploymentID, j.VersionID, j.ProjectID, j.Environment, j.FunctionID, j.RuntimeID, j.ArtifactID, j.BuildID).Scan(&raw, &signature, &key, &valid)
	if err != nil || !valid || !key.Valid || len(raw) == 0 || len(signature) != 64 || charge.Object.ManifestSHA256 == nil || *charge.Object.ManifestSHA256 != digest(raw) || charge.Object.SigningKeyID == nil || *charge.Object.SigningKeyID != key.String {
		return "", "", ErrUnavailable
	}
	expected, err := deployments.ManifestIdentityDigest(ctx, tx, j.ProjectID, j.Environment, j.FunctionID, *j.VersionID)
	if err != nil || expected != digest(raw) {
		return "", "", ErrUnavailable
	}
	if err = s.allowKey(ctx, tx, p, j, l, key.String); err != nil {
		return "", "", err
	}
	manifest, err := artifact.ParseManifest(raw)
	if err != nil || artifact.Verify(raw, charge.Object.SHA256, key.String, signature, s.keys[key.String]) != nil || !sameAssignmentID(manifest.ProjectID, j.ProjectID) || !sameAssignmentID(manifest.FunctionID, j.FunctionID) || !sameAssignmentID(manifest.SourceID, *j.SourceID) || !sameAssignmentID(manifest.BuildID, *j.BuildID) || manifest.Environment != j.Environment || manifest.RuntimeID != j.RuntimeKey || manifest.RuntimeImageDigest != j.Runtime.ImageDigest || manifest.AdapterDigest != j.Runtime.AdapterDigest || manifest.OS != j.Runtime.OS || manifest.Arch != j.Runtime.Arch {
		return "", "", ErrUnavailable
	}
	if err = s.allowKey(ctx, tx, p, j, l, key.String); err != nil {
		return "", "", err
	}
	return digest(raw), key.String, nil
}
func assignmentActor(ctx context.Context, tx *sql.Tx, j workerengine.Job) error {
	if j.Kind != "execution" || j.ExecutionID == nil {
		return ErrUnavailable
	}
	p := execution.Principal{ProjectID: j.ProjectID, Environment: j.Environment}
	switch j.ActorType {
	case "trigger":
		if !workerengine.TriggerAssignment(ctx, tx, j) {
			return ErrUnavailable
		}
		return nil
	case "owner":
		if j.ActorKeyID != nil || j.SubjectID != nil {
			return ErrUnavailable
		}
		if tx.QueryRowContext(ctx, `SELECT developer_id FROM projects WHERE id=$1`, j.ProjectID).Scan(&p.OwnerID) != nil {
			return ErrUnavailable
		}
	case "application":
		if j.ActorKeyID == nil {
			return ErrUnavailable
		}
		p.KeyID = *j.ActorKeyID
		if j.SubjectID != nil {
			p.SubjectID = *j.SubjectID
		}
	default:
		return ErrUnavailable
	}
	if (nativeauth.Authority{}).Authorize(ctx, tx, p, "invoke-status") != nil {
		return ErrUnavailable
	}
	return nil
}
func (s *Assignments) input(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) (json.RawMessage, error) {
	var object uuid.UUID
	if tx.QueryRowContext(ctx, `SELECT input_object_id FROM functions_executions WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 AND deployment_id=$5 AND actor_type=$6 AND actor_key_id IS NOT DISTINCT FROM $7::uuid AND subject_id IS NOT DISTINCT FROM $8::text`, j.ExecutionID, j.ProjectID, j.Environment, j.FunctionID, j.DeploymentID, j.ActorType, j.ActorKeyID, j.SubjectID).Scan(&object) != nil {
		return nil, ErrUnavailable
	}
	ledger := accounting.Ledger{}
	sc := accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}
	charge, err := ledger.Inspect(ctx, tx, sc, object)
	if err != nil || !assignmentKnownCharge(charge, j, "input", 256<<10) || charge.Object.ManifestSHA256 != nil || charge.Object.SigningKeyID != nil {
		return nil, ErrUnavailable
	}
	before, err := workerengine.AssignmentSnapshot(ctx, tx, s.db, p, j)
	if err != nil {
		return nil, ErrUnavailable
	}
	raw, err := s.objects.open(ctx, tx, objectSpec(sc, charge.Object), 256<<10)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer clear(raw)
	after, err := workerengine.AssignmentSnapshot(ctx, tx, s.db, p, j)
	if err != nil || before != after {
		return nil, ErrUnavailable
	}
	body, err := canonical(raw)
	if err != nil || !bytes.Equal(body, raw) {
		clear(body)
		return nil, ErrUnavailable
	}
	return body, nil
}
func (s *Assignments) Resolve(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) (out workerengine.Assignment, retErr error) {
	defer func() {
		if retErr != nil {
			clear(out.Input)
			out = workerengine.Assignment{}
		}
	}()
	l, err := s.scope(ctx, tx, p, j)
	if err != nil {
		return out, ErrUnavailable
	}
	if j.Kind == "execution" {
		if err = assignmentActor(ctx, tx, j); err != nil {
			return out, err
		}
	}
	before, err := workerengine.AssignmentSnapshot(ctx, tx, s.db, p, j)
	if err != nil {
		return out, ErrUnavailable
	}
	out = workerengine.Assignment{JobID: j.ID, Kind: j.Kind, Runtime: j.Runtime, Context: workerengine.AssignmentContext{FunctionID: j.FunctionID, ProjectID: j.ProjectID, Environment: j.Environment}}
	if j.Kind == "build" {
		out.ManifestSHA256, err = s.buildManifest(ctx, tx, j, l)
		if err != nil {
			return workerengine.Assignment{}, ErrUnavailable
		}
	} else {
		if j.Kind != "readiness" && j.Kind != "execution" || j.ConfigurationID == nil {
			return out, ErrUnavailable
		}
		var key string
		out.ManifestSHA256, key, err = s.artifactManifest(ctx, tx, p, j, l)
		if err != nil {
			return out, ErrUnavailable
		}
		config, err := management.ReadAssignmentConfiguration(ctx, tx, j.ProjectID, j.Environment, j.FunctionID, *j.ConfigurationID)
		if err != nil {
			return out, ErrUnavailable
		}
		out.Context.DeploymentID = j.DeploymentID
		if j.Kind == "readiness" {
			if j.ReadinessProfile == nil {
				return out, ErrUnavailable
			}
			actual, _ := json.Marshal(config.ConfigurationCreate)
			if digest(actual) != j.ReadinessProfile.Candidate.ConfigurationHash {
				return out, ErrUnavailable
			}
			r := j.ReadinessProfile.Candidate.Resources
			config.Limits = management.ResourceLimits{MemoryMiB: r.MemoryMiB, CPUMillis: r.CPUMillis, DeadlineSeconds: r.DeadlineSeconds, TmpMiB: r.TmpMiB}
			config.Secrets = []management.SecretBinding{}
			config.Grants = []management.Grant{}
			out.Input = json.RawMessage("null")
		} else {
			out.Context.ExecutionID = j.ExecutionID
			out.Context.ExecutionAttemptID = l.ExecutionAttemptID
			out.Context.SubjectID = j.SubjectID
			out.Input, err = s.input(ctx, tx, p, j)
			if err != nil {
				return out, ErrUnavailable
			}
			if err = assignmentActor(ctx, tx, j); err != nil {
				return out, err
			}
		}
		// Cipher/policy IO cannot revoke the retained artifact key then expose data.
		if err = s.allowKey(ctx, tx, p, j, l, key); err != nil {
			return out, ErrUnavailable
		}
		out.Configuration = &config
	}
	after, err := workerengine.AssignmentSnapshot(ctx, tx, s.db, p, j)
	if err != nil || before != after {
		return out, ErrUnavailable
	}
	// Do not return pointers/slices aliased to the original scope or provider hooks.
	wire, err := json.Marshal(out)
	if err != nil {
		return out, ErrUnavailable
	}
	var detached workerengine.Assignment
	defer clear(wire)
	if len(wire) > fnruntime.MaxFrameBytes {
		return out, ErrUnavailable
	}
	if json.Unmarshal(wire, &detached) != nil {
		return out, ErrUnavailable
	}
	return detached, nil
}

// Database lets nativeassembly verify the resolver's store before publication.
func (s *Assignments) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.db
}
