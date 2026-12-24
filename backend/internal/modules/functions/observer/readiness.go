package observer

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	d "superso.io/core/internal/modules/functions/deployments"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// VersionTruth is the DB truth for one version of an enabled function.
type VersionTruth struct {
	PolicyEpoch, Generation       int64
	BuildID, SourceID, ArtifactID uuid.UUID
	ArtifactSHA256                string
	ArtifactCharged               bool
	RuntimeID                     uuid.UUID
	Runtime                       w.Runtime
}

// StoredProfile is one preparing deployment's recorded readiness profile.
type StoredProfile struct {
	Raw    []byte
	Digest string
}

// dispatchScope mirrors cmd/functions-authority DispatchScope.
type dispatchScope struct {
	Stage         string
	Deployment    uuid.UUID
	Subject       sp.QualifiedJob
	ArtifactKeyID string
}

// readinessTemplate verifies the DispatchScope preimage for "readiness-job"
// (physical) and "readiness-assignment" (policy). Strongest fact: the job's
// readiness profile must equal, after the authority's exact zeroing, a profile
// that is RECORDED on a preparing deployment of this function/version/
// configuration AND carries a valid signature by a pinned readiness key: the
// API role cannot forge that signature. Every other field is checked against
// the owner manifest and the read-only DB.
func (o *Observer) readinessTemplate(ctx context.Context, raw []byte, purpose string) (json.RawMessage, error) {
	m := o.Manifest
	var s dispatchScope
	if !strict(raw, &s) || s.Stage != m.Stage || s.Deployment != m.Deployment {
		return nil, ErrRefused
	}
	switch purpose {
	case "readiness-job":
		if m.Role != "physical" || s.ArtifactKeyID != "" {
			return nil, ErrRefused
		}
	case "readiness-assignment":
		if m.Role != "policy" || !pinnedArtifactKey(m.ArtifactKeyIDs, s.ArtifactKeyID) {
			return nil, ErrRefused
		}
	default:
		return nil, ErrRefused
	}
	peer, j := s.Subject.Peer, s.Subject.Job
	if peer.Pool != "readiness" || o.peerFacts(ctx, peer, j.RuntimeKey) != nil {
		return nil, ErrRefused
	}
	// Template shape (dispatch.go preimage for readiness purposes).
	if j.ID != uuid.Nil || j.ResourceID != uuid.Nil || !j.DeadlineAt.IsZero() || j.DeploymentID != nil || j.ExecutionID != nil ||
		j.Kind != "readiness" || !sp.StageEnvironment(m.Stage, j.Environment) || j.ReadinessProfile == nil || j.ReadinessProfileDigest != "" ||
		j.BuildProfile != nil || j.BuildProfileDigest != "" || j.SourceObjectID != nil || j.VersionID == nil || j.BuildID == nil ||
		j.SourceID == nil || j.ArtifactID == nil || j.ConfigurationID == nil || j.RuntimeKey != m.Runtime ||
		j.ActorType != "" || j.ActorKeyID != nil || j.SubjectID != nil {
		return nil, ErrRefused
	}
	if o.OwnerProject(ctx, j.ProjectID) != nil {
		return nil, ErrRefused
	}
	v, e := o.Facts.Version(ctx, j.ProjectID, j.Environment, j.FunctionID, *j.VersionID)
	if e != nil || v.PolicyEpoch != j.PolicyEpoch || v.BuildID != *j.BuildID || v.SourceID != *j.SourceID || v.ArtifactID != *j.ArtifactID ||
		v.RuntimeID != j.RuntimeID || v.Runtime.ID != j.RuntimeKey || v.Runtime.Status != "qualified" || !bytes.Equal(mustJSON(v.Runtime), mustJSON(j.Runtime)) {
		return nil, ErrRefused
	}
	caps, e := o.Facts.WorkerCapabilities(ctx, peer.ID)
	if e != nil || !sameJSON(caps, j.WorkerCapabilities) {
		return nil, ErrRefused
	}
	stored, e := o.Facts.PreparingProfiles(ctx, j.ProjectID, j.Environment, j.FunctionID, *j.VersionID, *j.ConfigurationID)
	if e != nil || len(m.ReadinessKeys) == 0 {
		return nil, ErrRefused
	}
	want := mustJSON(j.ReadinessProfile)
	matched := false
	for _, sp := range stored {
		p, e := d.ParseRecordedProfile(sp.Raw, sp.Digest, m.ReadinessKeys)
		if e != nil || p.Candidate.PolicyEpoch != v.PolicyEpoch || p.Candidate.Generation != v.Generation || p.Candidate.ArtifactID != v.ArtifactID {
			continue
		}
		// The authority's exact zeroing (dispatch.go preimage).
		p.Candidate.JobID, p.Candidate.DeploymentID = uuid.Nil, uuid.Nil
		p.Candidate.DeadlineAt, p.IssuedAt, p.ExpiresAt = time.Time{}, time.Time{}, time.Time{}
		if bytes.Equal(mustJSON(p), want) {
			matched = true
		}
	}
	if !matched {
		return nil, ErrRefused
	}
	if purpose == "readiness-assignment" {
		key, e := o.Facts.ArtifactSigningKey(ctx, *j.ArtifactID)
		if e != nil || key != s.ArtifactKeyID {
			return nil, ErrRefused
		}
	}
	return json.RawMessage("true"), nil
}

func pinnedArtifactKey(keys []string, k string) bool {
	for _, x := range keys {
		if x == k && k != "" && len(k) <= 128 {
			return true
		}
	}
	return false
}
