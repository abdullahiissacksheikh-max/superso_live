package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"time"

	"github.com/google/uuid"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func scopeHash(subject any) (string, error) {
	b, e := json.Marshal(subject)
	if e != nil {
		return "", denied
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// A deployment approval can cover new execution IDs only for the exact
// pinned image, artifact, configuration, policy epoch, worker and caller.
// Retain all job fields except the new execution identity and deadline.
// Terminal decisions always bind the full original lease, never this template.
func (c config) cohort(subject sp.QualifiedJob) (string, error) {
	j := subject.Job
	if j.ID == uuid.Nil || j.ResourceID == uuid.Nil || j.ExecutionID == nil || *j.ExecutionID != j.ResourceID || j.DeadlineAt.IsZero() || c.validateTemplate(subject) != nil {
		return "", denied
	}
	return c.templateDigest(subject)
}
func (c config) validateTemplate(subject sp.QualifiedJob) error {
	pin, ok := c.Launchers[subject.Peer.CertificateFingerprint]
	if !ok || pin.Pool != subject.Peer.Pool || pin.Runtime != subject.Job.RuntimeKey {
		return denied
	}
	return validExecution(c.Stage, subject)
}
func validExecution(stage string, subject sp.QualifiedJob) error {
	j, p := subject.Job, subject.Peer
	if p.ID == uuid.Nil || p.Pool != "execution" || j.Kind != p.Pool ||
		!sp.StageEnvironment(stage, j.Environment) || j.ProjectID == uuid.Nil || j.FunctionID == uuid.Nil ||
		j.RuntimeID == uuid.Nil || j.RuntimeKey == "" ||
		j.Runtime.ID != j.RuntimeKey || j.Runtime.Status != "qualified" || j.Runtime.Protocol != "superso.functions/1" ||
		j.PolicyEpoch < 0 ||
		j.BuildProfile != nil || j.ReadinessProfile != nil ||
		j.ActorType != "owner" && j.ActorType != "application" && j.ActorType != "trigger" ||
		j.ActorType == "application" && (j.ActorKeyID == nil || *j.ActorKeyID == uuid.Nil) {
		return denied
	}
	for _, id := range []*uuid.UUID{j.DeploymentID, j.ConfigurationID, j.VersionID, j.SourceID, j.ArtifactID, j.BuildID} {
		if id == nil || *id == uuid.Nil {
			return denied
		}
	}
	return nil
}
func (c config) templatePreimage(subject sp.QualifiedJob) ([]byte, error) {
	j, p := subject.Job, subject.Peer
	pin := c.Launchers[p.CertificateFingerprint]
	j.ID, j.ResourceID, j.ExecutionID, j.DeadlineAt = uuid.Nil, uuid.Nil, nil, time.Time{}
	return json.Marshal([]any{c.Stage, c.Deployment, pin, p, j})
}
func (c config) templateDigest(subject sp.QualifiedJob) (string, error) {
	b, e := c.templatePreimage(subject)
	if e != nil {
		return "", denied
	}
	return hashBytes(b), nil
}

func (c config) executionDecision(root *os.Root, q sp.Request) ([]byte, error) {
	var subject sp.QualifiedJob
	var activeThrough int64
	now := time.Now()
	switch q.Purpose {
	case "job":
		if !exact(q.Subject, &subject) {
			return nil, denied
		}
	case "recover":
		var b sp.Physical
		if !exact(q.Subject, &b) {
			return nil, denied
		}
		subject = sp.QualifiedJob{Peer: b.Peer, Job: b.Job}
	default:
		return nil, denied
	}
	// Never generalize build or readiness evidence to a pool-wide decision.
	if subject.Job.Kind != "execution" && subject.Peer.Pool != "execution" {
		return c.exactDecision(root, q)
	}
	binding, e := c.cohort(subject)
	if e != nil {
		return nil, denied
	}
	if q.Purpose == "job" {
		deadline := subject.Job.DeadlineAt
		if !deadline.After(now) || deadline.After(now.Add(time.Minute)) {
			return nil, denied
		}
		peerPre, e := json.Marshal(sp.PeerRuntime{Peer: subject.Peer, Runtime: subject.Job.RuntimeKey})
		if e != nil {
			return nil, denied
		}
		peerReq := sp.Request{Deployment: q.Deployment, Purpose: "peer", Binding: hashBytes(peerPre)}
		current, e := c.approvedFor(root, peerReq, peerPre)
		c.renewShort(e, current, throughSecond(deadline), peerReq, peerPre)
		if e != nil || string(current.Result) != "true" || current.Expires < throughSecond(deadline) {
			return nil, denied
		}
		activeThrough = throughSecond(deadline)
	} else {
		// Worker revocation does not prevent measured cleanup. The database
		// independently gates recovery on expiry, original claim and grace.
		stop, e := c.verifiedStop(c.records, q)
		if e != nil {
			return nil, denied
		}
		activeThrough = stop.Expires
	}
	pre, e := c.templatePreimage(subject)
	if e != nil || hashBytes(pre) != binding {
		return nil, denied
	}
	grantReq := sp.Request{Deployment: q.Deployment, Purpose: "execution-" + q.Purpose, Binding: binding}
	grant, e := c.approvedFor(root, grantReq, pre)
	if q.Purpose == "job" {
		c.renewShort(e, grant, activeThrough, grantReq, pre)
	}
	if e != nil || string(grant.Result) != "true" || q.Purpose == "job" && grant.Expires < activeThrough {
		return nil, denied
	}
	expires := min(activeThrough, grant.Expires)
	signing := time.Now()
	issued := signing.Unix()
	if expires <= issued || q.Purpose == "job" && !subject.Job.DeadlineAt.After(signing) {
		return nil, denied
	}
	return c.sign(sp.Statement{Deployment: q.Deployment, Purpose: q.Purpose, Binding: q.Binding, Issued: issued, Expires: expires, Result: json.RawMessage("true")}, q)
}

// The protocol uses whole-second exclusive expiration. Cover a fractional
// deadline without rounding down a still-live job. Both independent approvals
// must cover that final second and the engine enforces the exact SQL deadline.
func throughSecond(deadline time.Time) int64 {
	end := deadline.Unix()
	if deadline.Nanosecond() != 0 {
		end++
	}
	return end
}
