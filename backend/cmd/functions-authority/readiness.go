package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"os"
	"time"

	"github.com/google/uuid"
	d "superso.io/core/internal/modules/functions/deployments"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// A profile signer is separate from the online challenge key and the
// independent observer. Its public key is pinned in native ReadinessKeys.
type ReadinessIssuer struct {
	KeyID                               string
	Seed                                []byte
	MaxProjectPending, MaxGlobalPending int
	EvidenceSHA256                      string
}

func (c config) validIssuer() bool {
	i := c.Readiness
	if i == nil || c.Role != "policy" || len(i.Seed) != 32 || bytes.Equal(i.Seed, make([]byte, 32)) || bytes.Equal(i.Seed, c.Seed) {
		return false
	}
	key := ed25519.NewKeyFromSeed(i.Seed)
	defer clear(key)
	return !bytes.Equal(key[32:], c.ArtifactObserver) && !bytes.Equal(key[32:], c.Observer) && i.scope(c, ed25519.PublicKey(key[32:]), d.Candidate{}).valid()
}

// Observer approval binds the full immutable candidate plus quota, stage,
// evidence and profile key. Only the SQL transaction chooses the random
// identifiers and the exact deadline within the approved resource budget.
type ReadinessScope struct {
	Stage                               string
	Deployment                          uuid.UUID
	KeyID                               string
	Public                              ed25519.PublicKey
	MaxProjectPending, MaxGlobalPending int
	EvidenceSHA256                      string
	Candidate                           d.Candidate
}

func (i *ReadinessIssuer) scope(c config, key ed25519.PublicKey, b d.Candidate) ReadinessScope {
	b.JobID, b.DeploymentID, b.DeadlineAt = uuid.Nil, uuid.Nil, time.Time{}
	return ReadinessScope{c.Stage, c.Deployment, i.KeyID, key, i.MaxProjectPending, i.MaxGlobalPending, i.EvidenceSHA256, b}
}
func (s ReadinessScope) valid() bool {
	_, e := d.AdmissionPolicySHA256(s.MaxProjectPending, s.MaxGlobalPending)
	h, err := hex.DecodeString(s.EvidenceSHA256)
	return e == nil && err == nil && len(h) == 32 && hex.EncodeToString(h) == s.EvidenceSHA256 && !bytes.Equal(h, make([]byte, 32)) && (s.Stage == "development" || s.Stage == "staging" || s.Stage == "production") && s.Deployment != uuid.Nil && len(s.Public) == 32 && !bytes.Equal(s.Public, make([]byte, 32)) && s.KeyID != "" && len(s.KeyID) <= 120
}
func (s ReadinessScope) profile(b d.Candidate, issued, expires time.Time) d.Profile {
	policy, _ := d.AdmissionPolicySHA256(s.MaxProjectPending, s.MaxGlobalPending)
	return d.Profile{Schema: d.ProfilePurpose, Candidate: b, AdmissionPolicySHA256: policy, MaxProjectPending: s.MaxProjectPending, MaxGlobalPending: s.MaxGlobalPending, Protocol: "superso.functions/1", SyntheticOnly: true, Network: "none", EvidenceSHA256: s.EvidenceSHA256, IssuedAt: issued, ExpiresAt: expires}
}
func prepareReadiness(raw []byte, purpose string) ([]byte, error) {
	var in struct {
		Scope           ReadinessScope
		Issued, Expires int64
	}
	if !exact(raw, &in) || !in.Scope.valid() || in.Issued <= 0 || in.Expires <= in.Issued || in.Expires-in.Issued > 300 {
		return nil, denied
	}
	b := in.Scope.Candidate
	if !sp.StageEnvironment(in.Scope.Stage, b.Environment) || b.JobID != uuid.Nil || b.DeploymentID != uuid.Nil || !b.DeadlineAt.IsZero() {
		return nil, denied
	}
	// Check bounds using ephemeral local values only. These values are never
	// part of the approval and cannot be supplied by the caller.
	t := time.Unix(in.Issued, 0).UTC()
	b.JobID, b.DeploymentID, b.DeadlineAt = uuid.New(), uuid.New(), t.Add(time.Duration(b.Resources.DeadlineSeconds)*time.Second)
	profile := in.Scope.profile(b, t, time.Unix(in.Expires, 0).UTC())
	if d.CheckProfileFields(profile, b, profile.AdmissionPolicySHA256, t) != nil {
		return nil, denied
	}
	binding, e := scopeHash(in.Scope)
	if e != nil {
		return nil, denied
	}
	body, e := json.Marshal(sp.Statement{Deployment: in.Scope.Deployment.String(), Purpose: purpose, Binding: binding, Issued: in.Issued, Expires: in.Expires, Result: json.RawMessage("true")})
	if e != nil {
		return nil, denied
	}
	return append([]byte(sp.Domain), body...), nil
}
func readinessSubject(q sp.Request) (d.Profile, error) {
	var b sp.Physical
	if !exact(q.Subject, &b) || b.Lease.LeaseToken != "" || b.Peer.Pool != "readiness" || b.Job.Kind != "readiness" || b.Job.ReadinessProfile == nil || b.Job.DeploymentID == nil {
		return d.Profile{}, denied
	}
	if _, e := w.PhysicalScope(b.Peer, b.Job, b.Lease); e != nil {
		return d.Profile{}, denied
	}
	return readinessJob(sp.QualifiedJob{Peer: b.Peer, Job: b.Job})
}
func readinessJob(b sp.QualifiedJob) (d.Profile, error) {
	if b.Job.ReadinessProfile == nil || b.Job.DeploymentID == nil || b.Job.Kind != "readiness" || b.Peer.Pool != "readiness" || b.Job.ExecutionID != nil || b.Job.BuildProfile != nil {
		return d.Profile{}, denied
	}
	p := *b.Job.ReadinessProfile
	v := p.Candidate
	j := b.Job
	if j.SourceID == nil || *j.SourceID == uuid.Nil || j.BuildID == nil || *j.BuildID == uuid.Nil || j.RuntimeID != v.RuntimeID || j.ResourceID != v.DeploymentID || j.PolicyEpoch != v.PolicyEpoch ||
		j.VersionID == nil || *j.VersionID != v.VersionID || j.ArtifactID == nil || *j.ArtifactID != v.ArtifactID || j.ConfigurationID == nil || *j.ConfigurationID != v.ConfigurationID ||
		j.Runtime.Status != "qualified" || j.Runtime.ID != v.RuntimeKey || j.Runtime.ImageDigest != v.RuntimeImageSHA256 || j.Runtime.AdapterDigest != v.AdapterSHA256 || j.Runtime.Family != v.Family || j.Runtime.Language != v.Language || j.Runtime.OS != v.OS || j.Runtime.Arch != v.Arch || j.Runtime.Protocol != p.Protocol {
		return d.Profile{}, denied
	}
	if v.JobID != b.Job.ID || v.ProjectID != b.Job.ProjectID || v.FunctionID != b.Job.FunctionID || v.DeploymentID != *b.Job.DeploymentID || v.RuntimeKey != b.Job.RuntimeKey || v.Environment != b.Job.Environment || !v.DeadlineAt.Equal(b.Job.DeadlineAt) || d.CheckProfileFields(p, v, p.AdmissionPolicySHA256, time.Now()) != nil {
		return d.Profile{}, denied
	}
	return p, nil
}
func (c config) issueReadiness(root *os.Root, q sp.Request) ([]byte, error) {
	if !c.validIssuer() {
		return nil, denied
	}
	var b d.Candidate
	var prior d.Profile
	purpose := "readiness-admit"
	switch q.Purpose {
	case "readiness-profile":
		if !exact(q.Subject, &b) {
			return nil, denied
		}
	case "readiness-release":
		var err error
		prior, err = readinessSubject(q)
		if err != nil {
			return nil, denied
		}
		b = prior.Candidate
		purpose = "readiness-finish"
	default:
		return nil, denied
	}
	key := ed25519.NewKeyFromSeed(c.Readiness.Seed)
	defer clear(key)
	scope := c.Readiness.scope(c, ed25519.PublicKey(key[32:]), b)
	pre, e := json.Marshal(scope)
	if e != nil || !sp.StageEnvironment(c.Stage, b.Environment) || b.JobID == b.DeploymentID {
		return nil, denied
	}
	hash := hashBytes(pre)
	grant, e := c.approvedFor(root, sp.Request{Purpose: purpose, Deployment: q.Deployment, Binding: hash}, pre)
	now := time.Now().UTC()
	p := scope.profile(b, now, time.Unix(grant.Expires, 0).UTC())
	if e != nil || string(grant.Result) != "true" || d.CheckProfileFields(p, b, p.AdmissionPolicySHA256, now) != nil || b.DeadlineAt.After(now.Add(time.Duration(b.Resources.DeadlineSeconds)*time.Second)) {
		return nil, denied
	}
	var result = json.RawMessage("true")
	if q.Purpose == "readiness-profile" {
		payload, e := json.Marshal(p)
		if e != nil {
			return nil, denied
		}
		sig := ed25519.Sign(key, append([]byte(d.ProfilePurpose+"\x00"), payload...))
		result, e = json.Marshal(d.Signed{KeyID: scope.KeyID, Payload: payload, Signature: sig})
		if e != nil {
			return nil, denied
		}
	} else {
		// Pin the release to the exact recorded profile and issuing key. The
		// supervisor never releases this recomputed signature to the caller.
		var subject sp.Physical
		if prior.AdmissionPolicySHA256 != p.AdmissionPolicySHA256 || prior.EvidenceSHA256 != p.EvidenceSHA256 || !exact(q.Subject, &subject) {
			return nil, denied
		}
		payload, e := json.Marshal(prior)
		if e != nil {
			return nil, denied
		}
		sig := ed25519.Sign(key, append([]byte(d.ProfilePurpose+"\x00"), payload...))
		digest, e := scopeHash(d.Signed{KeyID: scope.KeyID, Payload: payload, Signature: sig})
		if e != nil || digest != subject.Job.ReadinessProfileDigest {
			return nil, denied
		}
	}
	return c.sign(sp.Statement{Deployment: q.Deployment, Purpose: q.Purpose, Binding: q.Binding, Issued: now.Unix(), Expires: min(grant.Expires, throughSecond(b.DeadlineAt)), Result: result}, q)
}
