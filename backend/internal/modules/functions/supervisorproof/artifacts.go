package supervisorproof

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	bp "superso.io/core/internal/modules/functions/buildplane"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// ArtifactIdentity is the immutable, post-upload subject of a detached
// observer decision. It deliberately excludes private content and the
// short-lived object receipt produced afresh on every encrypted reread.
type ArtifactIdentity struct {
	Stage, Environment                                                             string
	ProjectID, FunctionID, SourceID, BuildID, JobID, WorkerID, LeaseID, ArtifactID uuid.UUID
	Generation, PolicyEpoch, SizeBytes                                             int64
	Deadline                                                                       time.Time
	ArtifactSHA256, ManifestSHA256, SBOMSHA256, ProvenanceSHA256                   string
	SourceSHA256, SourceManifestSHA256, ProfileSHA256, FilesSHA256                 string
}

// Only these digests cross the issuer socket. Active includes the complete
// original callback (with lease token removed), including the exact current
// gateway receipt on sealing. A challenge response never applies to a reread.
type ArtifactChallenge struct{ Identity, Active, Scan string }
type ArtifactSeal struct {
	Verification      bp.Signed
	ManifestKeyID     string
	ManifestSignature []byte
}

func (p *Policy) artifactIdentity(s ac.Scope, o accounting.Object, i ac.Inspection) (ArtifactIdentity, error) {
	var origin struct{ Request fnruntime.BuildRequest }
	if s.Job.BuildID == nil || s.Job.SourceID == nil || s.Job.BuildProfile == nil || !StageEnvironment(p.Stage, s.Job.Environment) || json.Unmarshal(i.Provenance, &origin) != nil {
		return ArtifactIdentity{}, w.ErrUnavailable
	}
	files, err := digest(i.Parsed.Files)
	if err != nil {
		return ArtifactIdentity{}, err
	}
	return ArtifactIdentity{
		Stage: p.Stage, Environment: s.Job.Environment, ProjectID: s.Job.ProjectID, FunctionID: s.Job.FunctionID, SourceID: *s.Job.SourceID,
		BuildID: *s.Job.BuildID, JobID: s.Job.ID, WorkerID: s.Peer.ID, LeaseID: s.Lease.LeaseID, ArtifactID: o.ID,
		Generation: s.Lease.Generation, PolicyEpoch: s.Job.PolicyEpoch, SizeBytes: o.SizeBytes, Deadline: s.Job.DeadlineAt.UTC(),
		ArtifactSHA256: o.SHA256, ManifestSHA256: artifact.Digest(i.Manifest), SBOMSHA256: i.Parsed.SBOMSHA256,
		ProvenanceSHA256: i.Parsed.ProvenanceSHA256, SourceSHA256: origin.Request.SourceSHA256,
		SourceManifestSHA256: origin.Request.SourceManifestSHA256, ProfileSHA256: s.Job.BuildProfile.Policy.Runtime.ProfileSHA256, FilesSHA256: files,
	}, nil
}

func (p *Policy) review(ctx context.Context, s ac.Scope, o accounting.Object, i ac.Inspection, scan, receipt *bp.Signed, out any) error {
	if p.Proof == nil || p.Proof.socket == "" || s.Lease.LeaseToken != "" {
		return w.ErrUnavailable
	}
	scope, err := p.artifactIdentity(s, o, i)
	if err != nil {
		return err
	}
	var q ArtifactChallenge
	if q.Identity, err = digest(scope); err != nil {
		return err
	}
	purpose := "reviewed-scan"
	subject := []any{s, o, i}
	if scan != nil && receipt != nil {
		purpose = "reviewed-seal"
		if q.Scan, err = digest(*scan); err != nil {
			return err
		}
		subject = append(subject, *scan, *receipt)
	}
	if q.Active, err = digest(subject); err != nil {
		return err
	}
	return p.Proof.read(ctx, purpose, q, out)
}
