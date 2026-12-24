package observer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// BuildTruth is the DB truth for one build job (lock-free, read-only).
type BuildTruth struct {
	PolicyEpoch              int64
	JobDeadline              time.Time
	SourceID, SourceObjectID uuid.UUID
	RuntimeID                uuid.UUID
	Runtime                  w.Runtime       // catalog row (base capabilities)
	Offline                  json.RawMessage // canonical StoredPolicy from the build reservation
}

const (
	buildProfilePrefix = "superso.functions.offline-build-profile/2/sha256/"
	buildReceiptPrefix = "superso.functions.offline-build-receipt/2/sha256/"
)

// buildJob verifies an EXACT build "job" decision (physical). Build jobs never
// use templates. Strongest facts: the job's offline build receipt must carry a
// valid signature by a pinned build-policy key, its offline policy must be an
// owner-pinned profile (policy-v3), and it must be byte-equal to the receipt
// recorded on this build's reservation.
func (o *Observer) buildJob(ctx context.Context, raw []byte) (json.RawMessage, error) {
	m := o.Manifest
	var s sp.QualifiedJob
	if m.Role != "physical" || !strict(raw, &s) {
		return nil, ErrRefused
	}
	p, j := s.Peer, s.Job
	if p.Pool != "build" || o.peerFacts(ctx, p, j.RuntimeKey) != nil {
		return nil, ErrRefused
	}
	now := o.Now()
	if j.Kind != "build" || j.ID == uuid.Nil || j.BuildID == nil || j.ResourceID != *j.BuildID || j.SourceID == nil || j.SourceObjectID == nil ||
		j.DeploymentID != nil || j.ExecutionID != nil || j.VersionID != nil || j.ArtifactID != nil || j.ConfigurationID != nil ||
		j.ReadinessProfile != nil || j.ReadinessProfileDigest != "" || j.ActorType != "" || j.ActorKeyID != nil || j.SubjectID != nil ||
		!sp.StageEnvironment(m.Stage, j.Environment) || j.RuntimeKey != m.Runtime || j.BuildProfile == nil ||
		!j.DeadlineAt.After(now) || j.DeadlineAt.After(now.Add(5*time.Minute)) {
		return nil, ErrRefused
	}
	if o.OwnerProject(ctx, j.ProjectID) != nil || len(m.BuildKeys) == 0 {
		return nil, ErrRefused
	}
	receipt, e := json.Marshal(j.BuildProfile.Receipt)
	if e != nil {
		return nil, ErrRefused
	}
	h := sha256.Sum256(receipt)
	sha := hex.EncodeToString(h[:])
	rec, e := buildplane.ParseRecordedBuildProfile(receipt, m.BuildKeys)
	if e != nil || sha != j.BuildProfileDigest {
		return nil, ErrRefused
	}
	profile, e := buildpolicy.ProfileSHA256(rec.Policy.Offline)
	if e != nil || !pinnedArtifactKey(m.BuildProfiles, profile) {
		return nil, ErrRefused
	}
	q := rec.Policy.Runtime
	if !q.IssuedAt.Before(now) || !q.ExpiresAt.After(j.DeadlineAt) || q.RuntimeID != j.RuntimeID || q.RuntimeKey != j.RuntimeKey ||
		q.ImageDigest != j.Runtime.ImageDigest || q.AdapterDigest != j.Runtime.AdapterDigest {
		return nil, ErrRefused
	}
	t, e := o.Facts.Build(ctx, j.ProjectID, j.Environment, j.FunctionID, *j.BuildID, j.ID)
	if e != nil || t.PolicyEpoch != j.PolicyEpoch || !t.JobDeadline.Equal(j.DeadlineAt) || t.SourceID != *j.SourceID ||
		t.SourceObjectID != *j.SourceObjectID || t.RuntimeID != j.RuntimeID || t.Runtime.ID != j.RuntimeKey || t.Runtime.Status != "qualified" ||
		!bytes.Equal(t.Offline, receipt) {
		return nil, ErrRefused
	}
	// The job's runtime is the catalog row with the two profile capabilities
	// appended exactly as workerengine.buildCapabilities does.
	var base []string
	if json.Unmarshal(t.Runtime.Capabilities, &base) != nil || base == nil {
		return nil, ErrRefused
	}
	want := t.Runtime
	want.Capabilities = mustJSON(append(base, buildProfilePrefix+q.ProfileSHA256, buildReceiptPrefix+sha))
	if !bytes.Equal(mustJSON(want), mustJSON(j.Runtime)) {
		return nil, ErrRefused
	}
	caps, e := o.Facts.WorkerCapabilities(ctx, p.ID)
	if e != nil || !sameJSON(caps, j.WorkerCapabilities) {
		return nil, ErrRefused
	}
	return json.RawMessage("true"), nil
}
