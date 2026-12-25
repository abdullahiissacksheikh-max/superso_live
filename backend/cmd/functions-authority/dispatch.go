package main

import (
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"os"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
	"time"
)

func dispatchPurpose(p string) bool {
	return p == "readiness-job" || p == "readiness-assignment" || p == "execution-assignment" || p == "readiness-peer"
}

// Retain the exact worker, capabilities, runtime, tenant, policy, immutable
// content and credential identity. Workerengine independently verifies the
// complete signed readiness profile on claim, assignment and terminal paths.
type DispatchScope struct {
	Stage         string
	Deployment    uuid.UUID
	Subject       sp.QualifiedJob
	ArtifactKeyID string
}

func (s DispatchScope) preimage(purpose string) ([]byte, error) {
	j, p := &s.Subject.Job, s.Subject.Peer
	h, e := hex.DecodeString(p.CertificateFingerprint)
	if !dispatchPurpose(purpose) || e != nil || len(h) != 32 || hex.EncodeToString(h) != p.CertificateFingerprint || p.ID == uuid.Nil || s.Deployment == uuid.Nil || s.Stage != "development" && s.Stage != "staging" && s.Stage != "production" || !sp.StageEnvironment(s.Stage, j.Environment) || p.Pool != j.Kind || j.ID == uuid.Nil || j.ResourceID == uuid.Nil || j.DeadlineAt.IsZero() || j.BuildProfile != nil {
		return nil, denied
	}
	if purpose == "execution-assignment" {
		if validExecution(s.Stage, s.Subject) != nil || j.ExecutionID == nil || *j.ExecutionID != j.ResourceID {
			return nil, denied
		}
		j.ExecutionID = nil
	} else {
		profile, e := readinessJob(s.Subject)
		if e != nil {
			return nil, denied
		}
		if purpose == "readiness-peer" {
			if s.ArtifactKeyID != "" {
				return nil, denied
			}
			return json.Marshal(sp.PeerRuntime{Peer: p, Runtime: j.RuntimeKey})
		}
		profile.Candidate.JobID, profile.Candidate.DeploymentID = uuid.Nil, uuid.Nil
		profile.Candidate.DeadlineAt, profile.IssuedAt, profile.ExpiresAt = time.Time{}, time.Time{}, time.Time{}
		j.ReadinessProfile, j.ReadinessProfileDigest, j.DeploymentID = &profile, "", nil
	}
	if purpose == "readiness-job" && s.ArtifactKeyID != "" || purpose != "readiness-job" && (s.ArtifactKeyID == "" || len(s.ArtifactKeyID) > 128) {
		return nil, denied
	}
	j.ID, j.ResourceID, j.DeadlineAt = uuid.Nil, uuid.Nil, time.Time{}
	return json.Marshal(s)
}

// binding is the SHA-256 of the exact preimage, which the optional observer spool receives.
func (s DispatchScope) binding(purpose string) (string, error) {
	b, e := s.preimage(purpose)
	if e != nil {
		return "", denied
	}
	return hashBytes(b), nil
}

func prepareDispatch(raw []byte, purpose string) ([]byte, error) {
	var in struct {
		Scope           DispatchScope
		Issued, Expires int64
	}
	if !exact(raw, &in) || in.Issued <= 0 || in.Expires <= in.Issued || in.Expires-in.Issued > 300 {
		return nil, denied
	}
	s := &in.Scope.Subject.Job
	// Accept a template only when all generated fields are missing together.
	if s.ID == uuid.Nil && s.ResourceID == uuid.Nil && s.DeadlineAt.IsZero() && s.ExecutionID == nil {
		if s.Kind == "readiness" {
			if s.ReadinessProfile == nil || s.ReadinessProfileDigest != "" || s.DeploymentID != nil {
				return nil, denied
			}
			p := s.ReadinessProfile
			if p.Candidate.JobID != uuid.Nil || p.Candidate.DeploymentID != uuid.Nil || !p.Candidate.DeadlineAt.IsZero() || !p.IssuedAt.IsZero() || !p.ExpiresAt.IsZero() {
				return nil, denied
			}
			p.IssuedAt = time.Now().UTC()
			p.ExpiresAt = p.IssuedAt.Add(2 * time.Minute)
			s.ID, s.ResourceID, s.DeadlineAt = uuid.New(), uuid.New(), p.IssuedAt.Add(time.Duration(p.Candidate.Resources.DeadlineSeconds)*time.Second)
			p.Candidate.JobID, p.Candidate.DeploymentID, p.Candidate.DeadlineAt = s.ID, s.ResourceID, s.DeadlineAt
			s.DeploymentID = &s.ResourceID
		} else {
			s.ID, s.ResourceID, s.DeadlineAt = uuid.New(), uuid.New(), time.Now()
			s.ExecutionID = &s.ResourceID
		}
	}
	binding, e := in.Scope.binding(purpose)
	if e != nil {
		return nil, denied
	}
	if purpose == "readiness-peer" {
		purpose = "peer"
	}
	body, e := json.Marshal(sp.Statement{Deployment: in.Scope.Deployment.String(), Purpose: purpose, Binding: binding, Issued: in.Issued, Expires: in.Expires, Result: json.RawMessage("true")})
	if e != nil {
		return nil, denied
	}
	return append([]byte(sp.Domain), body...), nil
}

func (c config) dispatch(root *os.Root, q sp.Request) ([]byte, error) {
	scope := DispatchScope{Stage: c.Stage, Deployment: c.Deployment}
	var until time.Time
	switch q.Purpose {
	case "job":
		if !exact(q.Subject, &scope.Subject) {
			return nil, denied
		}
		a := scope.Subject
		if a.Job.Kind != "readiness" && a.Peer.Pool != "readiness" {
			if c.ExecutionPolicy {
				return c.executionDecision(root, q)
			}
			return c.exactDecision(root, q)
		}
		pin, ok := c.Launchers[a.Peer.CertificateFingerprint]
		if !ok || pin.Pool != "readiness" || pin.Runtime != a.Job.RuntimeKey {
			return nil, denied
		}
		pre, e := scope.preimage("readiness-peer")
		if e != nil {
			return nil, denied
		}
		peerReq := sp.Request{Deployment: q.Deployment, Purpose: "peer", Binding: hashBytes(pre)}
		granted, e := c.approvedFor(root, peerReq, pre)
		c.renewShort(e, granted, throughSecond(a.Job.DeadlineAt), peerReq, pre)
		if e != nil || string(granted.Result) != "true" || granted.Expires < throughSecond(a.Job.DeadlineAt) {
			return nil, denied
		}
		until = a.Job.DeadlineAt
	case "assignment":
		var parts []json.RawMessage
		var b sp.Physical
		if !exact(q.Subject, &parts) || len(parts) != 2 || !exact(parts[0], &b) || !exact(parts[1], &scope.ArtifactKeyID) {
			return nil, denied
		}
		j, l := b.Job, b.Lease
		if _, e := w.PhysicalScope(b.Peer, j, l); e != nil || l.LeaseToken != "" || !sameID(l.SourceID, j.SourceID) || !sameID(l.ArtifactID, j.ArtifactID) || !l.DeadlineAt.Equal(j.DeadlineAt) || l.ExpiresAt.After(j.DeadlineAt) || j.Kind == "execution" && (l.ExecutionAttemptID == nil || *l.ExecutionAttemptID == uuid.Nil) || j.Kind == "readiness" && l.ExecutionAttemptID != nil {
			return nil, denied
		}
		scope.Subject = sp.QualifiedJob{Peer: b.Peer, Job: j}
		until = l.ExpiresAt
	default:
		return nil, denied
	}
	purpose := scope.Subject.Job.Kind + "-" + q.Purpose
	pre, e := scope.preimage(purpose)
	if e != nil {
		return nil, denied
	}
	grantReq := sp.Request{Deployment: q.Deployment, Purpose: purpose, Binding: hashBytes(pre)}
	grant, e := c.approvedFor(root, grantReq, pre)
	now := time.Now()
	deadline := scope.Subject.Job.DeadlineAt
	c.renewShort(e, grant, throughSecond(deadline), grantReq, pre)
	if e != nil || string(grant.Result) != "true" || !until.After(now) || deadline.After(now.Add(time.Minute)) || grant.Expires < throughSecond(deadline) {
		return nil, denied
	}
	return c.sign(sp.Statement{Deployment: q.Deployment, Purpose: q.Purpose, Binding: q.Binding, Issued: now.Unix(), Expires: throughSecond(until), Result: json.RawMessage("true")}, q)
}
