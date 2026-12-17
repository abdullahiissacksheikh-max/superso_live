package workerengine

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"superso.io/core/internal/modules/functions/buildplane"
)

// attachProfiles pins native immutable admission evidence before any external
// qualifier/resolver sees the job. Caller owns project/function/runtime locks.
func (s *Store) attachProfiles(ctx context.Context, tx *sql.Tx, j *Job) error {
	if e := s.attachReadiness(ctx, tx, j); e != nil {
		return e
	}
	if j.Kind != "build" {
		return nil
	}
	if j.BuildID == nil || j.SourceID == nil || j.SourceObjectID == nil {
		return ErrUnavailable
	}
	p, sha, e := buildplane.RecordedProfile(ctx, tx, *j.BuildID, s.BuildPolicyKeys)
	if e != nil {
		return ErrUnavailable
	}
	q := p.Policy.Runtime
	clock, e := now(ctx, tx)
	if e != nil || !q.ExpiresAt.After(clock) || q.IssuedAt.After(clock) || q.AdmissionPolicySHA256 != s.BuildAdmissionPolicyHash || !validDigest(s.BuildAdmissionPolicyHash) || q.RuntimeID != j.RuntimeID || q.RuntimeKey != j.RuntimeKey || q.Language != j.Runtime.Language || q.Family != j.Runtime.Family || q.OS != j.Runtime.OS || q.Arch != j.Runtime.Arch || q.ImageDigest != j.Runtime.ImageDigest || q.AdapterDigest != j.Runtime.AdapterDigest || !p.Policy.Offline.ExpiresAt.After(j.DeadlineAt) {
		return ErrUnavailable
	}
	// The logical reservation validator checks pinned source/object/runtime
	// ancestry and original exact storage/resource policy without current Q.
	if e := buildProfileAncestry(ctx, tx, *j); e != nil {
		return e
	}
	j.BuildProfile = &p
	j.BuildProfileDigest = sha
	caps, e := buildCapabilities(j.Runtime.Capabilities, p, sha)
	if e != nil {
		return e
	}
	j.Runtime.Capabilities = caps
	encoded, e := json.Marshal(j)
	if e != nil || len(encoded) > 12<<10 {
		return ErrUnavailable
	}
	return nil
}
func buildProfileAncestry(ctx context.Context, tx *sql.Tx, j Job) error {
	var valid bool
	e := tx.QueryRowContext(ctx, `SELECT b.project_id=$2 AND b.environment=$3 AND b.function_id=$4 AND b.runtime_id=$5 AND b.source_id=$6 AND b.deadline_at=$7 AND s.object_id=$8 AND s.project_id=b.project_id AND s.environment=b.environment AND s.function_id=b.function_id AND o.project_id=b.project_id AND o.environment=b.environment AND o.kind='source' AND rs.project_id=b.project_id AND rs.environment=b.environment AND rs.expires_at=b.deadline_at AND rs.settled_at IS NULL
 FROM functions_builds b JOIN functions_sources s ON s.id=b.source_id JOIN functions_objects o ON o.id=s.object_id JOIN functions_reservations rs ON rs.build_id=b.id AND rs.kind='build' WHERE b.id=$1`, j.BuildID, j.ProjectID, j.Environment, j.FunctionID, j.RuntimeID, j.SourceID, j.DeadlineAt, j.SourceObjectID).Scan(&valid)
	if e != nil || !valid {
		return ErrUnavailable
	}
	return nil
}

const buildCapabilityPrefix = "superso.functions.offline-build-profile/2/sha256/"
const buildReceiptPrefix = "superso.functions.offline-build-receipt/2/sha256/"

func buildCapabilities(raw []byte, p buildplane.RecordedBuildProfile, sha string) ([]byte, error) {
	var fields []string
	if len(raw) > 2048 || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, ErrUnavailable
	}
	for _, value := range fields {
		if strings.HasPrefix(value, "superso.functions.offline-build-profile/") || strings.HasPrefix(value, "superso.functions.offline-build-receipt/") {
			return nil, ErrUnavailable
		}
	}
	// Canonical capabilities remains array<string>; exact immutable profile
	// identity selects the worker's protected signed policy, never arbitrary paths.
	fields = append(fields, buildCapabilityPrefix+p.Policy.Runtime.ProfileSHA256, buildReceiptPrefix+sha)
	out, e := json.Marshal(fields)
	if e != nil || len(out) > 4096 {
		return nil, ErrUnavailable
	}
	return out, nil
}

// historicalBuild never needs fresh runtime/host qualification or receipt
// freshness, but retained trusted public keys and the original sealed receipt
// must still prove the exact original allocation. No current defaults substitute.
func (s *Store) historicalBuild(ctx context.Context, tx *sql.Tx, j Job) error {
	if j.BuildProfile == nil || j.BuildID == nil || !validDigest(j.BuildProfileDigest) {
		return ErrUnavailable
	}
	p, sha, e := buildplane.RecordedProfile(ctx, tx, *j.BuildID, s.BuildPolicyKeys)
	if e != nil || sha != j.BuildProfileDigest {
		return ErrUnavailable
	}
	a, _ := json.Marshal(p.Receipt)
	b, _ := json.Marshal(j.BuildProfile.Receipt)
	if !bytes.Equal(a, b) {
		return ErrUnavailable
	}
	return nil
}

// hydrateBuildProfile restores only derived Go fields from a retained verified
// receipt. Sealed JSON deliberately does not serialize the parsed Policy field.
// It must run before exposing a replay-decoded Job to any external hook.
func (s *Store) hydrateBuildProfile(ctx context.Context, tx *sql.Tx, j *Job) error {
	if j.Kind != "build" || j.BuildProfile == nil {
		return nil
	}
	if e := s.historicalBuild(ctx, tx, *j); e != nil {
		return e
	}
	p, _, e := buildplane.RecordedProfile(ctx, tx, *j.BuildID, s.BuildPolicyKeys)
	if e != nil {
		return ErrUnavailable
	}
	j.BuildProfile = &p
	return nil
}
