package observer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	d "superso.io/core/internal/modules/functions/deployments"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// readinessScope mirrors cmd/functions-authority ReadinessScope.
type readinessScope struct {
	Stage                               string
	Deployment                          uuid.UUID
	KeyID                               string
	Public                              ed25519.PublicKey
	MaxProjectPending, MaxGlobalPending int
	EvidenceSHA256                      string
	Candidate                           d.Candidate
}

// readinessAdmit verifies "readiness-admit" and "readiness-finish" (policy).
// Every candidate field is derived from the DB or the owner manifest. The
// configuration snapshot is recomputed with the SAME code as prepare
// (deployments.ObservedConfiguration: canonicalJSON + digest), lock-free; its
// values are only digested and never leave the deployments package. Any error
// from those reads is discarded (never wrapped, logged or spooled).
func (o *Observer) readinessAdmit(ctx context.Context, raw []byte, purpose string) (json.RawMessage, error) {
	m := o.Manifest
	var s readinessScope
	if m.Role != "policy" || !strict(raw, &s) || s.Stage != m.Stage || s.Deployment != m.Deployment {
		return nil, ErrRefused
	}
	if k, ok := m.ReadinessKeys[s.KeyID]; !ok || !bytes.Equal(k, s.Public) || s.MaxProjectPending != m.ReadinessMaxProjectPending ||
		s.MaxGlobalPending != m.ReadinessMaxGlobalPending || s.EvidenceSHA256 != m.ReadinessEvidenceSHA256 || m.ReadinessEvidenceSHA256 == "" {
		return nil, ErrRefused
	}
	c := s.Candidate
	if c.JobID != uuid.Nil || c.DeploymentID != uuid.Nil || !c.DeadlineAt.IsZero() || !sp.StageEnvironment(m.Stage, c.Environment) ||
		c.RuntimeKey != m.Runtime || c.VersionID == uuid.Nil || c.ConfigurationID == uuid.Nil {
		return nil, ErrRefused
	}
	// Owner gate FIRST: no configuration column is read for any other project.
	if o.OwnerProject(ctx, c.ProjectID) != nil {
		return nil, ErrRefused
	}
	v, e := o.Facts.Version(ctx, c.ProjectID, c.Environment, c.FunctionID, c.VersionID)
	if e != nil || !v.ArtifactCharged || c.Generation != v.Generation || c.PolicyEpoch != v.PolicyEpoch || c.ArtifactID != v.ArtifactID ||
		c.ArtifactSHA256 != v.ArtifactSHA256 || c.RuntimeID != v.RuntimeID || c.RuntimeKey != v.Runtime.ID || v.Runtime.Status != "qualified" ||
		c.RuntimeImageSHA256 != v.Runtime.ImageDigest || c.AdapterSHA256 != v.Runtime.AdapterDigest || c.Language != v.Runtime.Language ||
		c.Family != v.Runtime.Family || c.OS != v.Runtime.OS || c.Arch != v.Runtime.Arch {
		return nil, ErrRefused
	}
	if manifest, e := o.Facts.ManifestIdentity(ctx, c.ProjectID, c.Environment, c.FunctionID, c.VersionID); e != nil || manifest != c.ManifestSHA256 {
		return nil, ErrRefused
	}
	hash, res, snapshot, e := o.Facts.Configuration(ctx, c.ProjectID, c.Environment, c.FunctionID, c.ConfigurationID)
	if e != nil || hash != c.ConfigurationHash || res != c.Resources || snapshot != c.ConfigurationSnapshotSHA256 {
		return nil, ErrRefused
	}
	if purpose == "readiness-finish" {
		// Finish additionally requires the profile issued at admission to be
		// recorded, signed by this key, on a preparing deployment.
		stored, e := o.Facts.PreparingProfiles(ctx, c.ProjectID, c.Environment, c.FunctionID, c.VersionID, c.ConfigurationID)
		if e != nil {
			return nil, ErrRefused
		}
		found := false
		for _, r := range stored {
			var signed d.Signed
			if json.Unmarshal(r.Raw, &signed) != nil || signed.KeyID != s.KeyID {
				continue
			}
			p, e := d.ParseRecordedProfile(r.Raw, r.Digest, map[string]ed25519.PublicKey{s.KeyID: s.Public})
			if e != nil || p.EvidenceSHA256 != s.EvidenceSHA256 {
				continue
			}
			p.Candidate.JobID, p.Candidate.DeploymentID, p.Candidate.DeadlineAt = uuid.Nil, uuid.Nil, time.Time{}
			if bytes.Equal(mustJSON(p.Candidate), mustJSON(c)) {
				found = true
			}
		}
		if !found {
			return nil, ErrRefused
		}
	} else if purpose != "readiness-admit" {
		return nil, ErrRefused
	}
	return json.RawMessage("true"), nil
}
