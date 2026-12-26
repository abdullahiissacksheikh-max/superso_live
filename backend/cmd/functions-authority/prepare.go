package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"io"
	"time"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// Offline input contains only public control metadata. No activation seed,
// bearer token, credential, runtime output or operator key is accepted.
type PolicyInput struct {
	Stage           string
	Deployment      uuid.UUID
	Pin             obs.Pin
	Subject         sp.QualifiedJob
	Issued, Expires int64
}

// Prepare an unsigned domain-separated message for external review. This
// command cannot sign, register, or install the returned policy.
func prepare(r io.Reader, purpose string) ([]byte, error) {
	raw, e := io.ReadAll(io.LimitReader(r, (256<<10)+1))
	if purpose == "build-policy" {
		if e != nil {
			return nil, denied
		}
		return policyMessage(raw, time.Now())
	}
	if e == nil && len(raw) <= 4096 && purpose == "control" {
		return prepareControl(bytes.TrimSpace(raw))
	}
	if e == nil && len(raw) <= 256<<10 && purpose == "drained-eof" {
		return prepareDrain(bytes.TrimSpace(raw))
	}
	if e == nil && len(raw) <= 256<<10 && (purpose == "readiness-admit" || purpose == "readiness-finish") {
		return prepareReadiness(bytes.TrimSpace(raw), purpose)
	}
	if e == nil && len(raw) <= 256<<10 && (purpose == "broker-profile" || purpose == "broker-fingerprint") {
		return prepareBroker(bytes.TrimSpace(raw), purpose)
	}
	if e == nil && len(raw) <= 256<<10 && purpose == "expire-preparation" {
		var in struct {
			Deployment      uuid.UUID
			Stage           string
			Subject         w.PreparationExpiry
			Issued, Expires int64
		}
		if !exact(bytes.TrimSpace(raw), &in) || in.Deployment == uuid.Nil || in.Issued <= 0 || in.Expires <= in.Issued || in.Expires-in.Issued > 300 {
			return nil, denied
		}
		v := in.Subject
		v.Deadline = v.Deadline.UTC()
		if !v.Valid() || in.Expires <= v.Deadline.Unix() ||
			in.Stage != "development" && in.Stage != "staging" && in.Stage != "production" || !sp.StageEnvironment(in.Stage, v.Environment) {
			return nil, denied
		}
		hash, e := scopeHash(v)
		if e != nil {
			return nil, denied
		}
		body, e := json.Marshal(sp.Statement{Deployment: in.Deployment.String(), Purpose: purpose, Binding: hash, Issued: in.Issued, Expires: in.Expires, Result: json.RawMessage("true")})
		if e != nil {
			return nil, denied
		}
		return append([]byte(sp.Domain), body...), nil
	}
	if e == nil && len(raw) <= 256<<10 && purpose == "artifact-review" {
		return prepareReview(bytes.TrimSpace(raw))
	}
	if e == nil && len(raw) <= 256<<10 && gatewayGrant(purpose) {
		return prepareGateway(bytes.TrimSpace(raw), purpose)
	}
	if e == nil && len(raw) <= 256<<10 && dispatchPurpose(purpose) {
		return prepareDispatch(bytes.TrimSpace(raw), purpose)
	}
	var in PolicyInput
	if e != nil || len(raw) > 256<<10 || !exact(bytes.TrimSpace(raw), &in) {
		return nil, denied
	}
	cert := in.Subject.Peer.CertificateFingerprint
	digest, e := hex.DecodeString(cert)
	if e != nil || len(digest) != 32 || hex.EncodeToString(digest) != cert || in.Stage != "development" && in.Stage != "staging" && in.Stage != "production" ||
		in.Deployment == uuid.Nil || in.Issued <= 0 || in.Expires <= in.Issued || in.Expires-in.Issued > 300 ||
		len(in.Pin.Key) != ed25519.PublicKeySize || bytes.Equal(in.Pin.Key, make([]byte, 32)) {
		return nil, denied
	}
	c := config{Stage: in.Stage, Deployment: in.Deployment, Launchers: map[string]obs.Pin{cert: in.Pin}}
	j := in.Subject.Job
	if j.ID == uuid.Nil && j.ResourceID == uuid.Nil && j.ExecutionID == nil && j.DeadlineAt.IsZero() {
		// Pre-admission authoring requires the four moving fields to be
		// absent together. The live evaluator always requires actual IDs.
		if e := c.validateTemplate(in.Subject); e != nil {
			return nil, denied
		}
	} else if _, e := c.cohort(in.Subject); e != nil {
		return nil, denied
	}
	var binding string
	switch purpose {
	case "execution-job", "execution-recover":
		binding, e = c.templateDigest(in.Subject)
	case "peer":
		binding, e = scopeHash(sp.PeerRuntime{Peer: in.Subject.Peer, Runtime: j.RuntimeKey})
	default:
		return nil, denied
	}
	if e != nil {
		return nil, denied
	}
	st := sp.Statement{Deployment: in.Deployment.String(), Purpose: purpose, Binding: binding, Issued: in.Issued, Expires: in.Expires, Result: json.RawMessage("true")}
	body, e := json.Marshal(st)
	if e != nil {
		return nil, denied
	}
	return append([]byte(sp.Domain), body...), nil
}

// Envelope assembly accepts only a valid detached signature over the exact
// reviewed message. Verification of freshness is repeated on every live use.
func assemble(r io.Reader) ([]byte, error) {
	var in struct {
		Message, Signature []byte
		Observer           ed25519.PublicKey
	}
	raw, e := io.ReadAll(io.LimitReader(r, (32<<10)+1))
	if e != nil || len(raw) > 32<<10 || !exact(bytes.TrimSpace(raw), &in) || len(in.Observer) != 32 || bytes.Equal(in.Observer, make([]byte, 32)) || !ed25519.Verify(in.Observer, in.Message, in.Signature) {
		return nil, denied
	}
	body, ok := bytes.CutPrefix(in.Message, []byte(sp.Domain))
	var s sp.Statement
	now := time.Now().Unix()
	if !ok || !exact(body, &s) || s.Challenge != "" || s.Issued <= 0 || s.Issued > now || s.Expires <= now || s.Expires-s.Issued > 300 {
		return nil, denied
	}
	if s.Purpose != "artifact-review" && s.Purpose != "drained-eof" && len(raw) > 4096 {
		return nil, denied
	}
	if s.Purpose == "drained-eof" {
		if !validDrainResult(s.Result) {
			return nil, denied
		}
	} else if s.Purpose == "artifact-review" {
		var review ArtifactReview
		if len(s.Result) > 16<<10 || !exact(s.Result, &review) {
			return nil, denied
		}
		digest, e := scopeHash(review.Identity)
		if e != nil || digest != s.Binding {
			return nil, denied
		}
	} else if s.Purpose == "broker-profile" {
		if !validBrokerSnapshot(s.Result) {
			return nil, denied
		}
	} else if gatewayGrant(s.Purpose) {
		var ticket uuid.UUID
		if !exact(s.Result, &ticket) || ticket == uuid.Nil {
			return nil, denied
		}
	} else if (s.Purpose != "broker-fingerprint" && s.Purpose != "expire-preparation" && s.Purpose != "peer" && s.Purpose != "execution-job" && s.Purpose != "execution-recover" && s.Purpose != "readiness-admit" && s.Purpose != "readiness-finish" && !dispatchPurpose(s.Purpose)) || string(s.Result) != "true" {
		return nil, denied
	}
	id, e := uuid.Parse(s.Deployment)
	if e != nil || id == uuid.Nil || id.String() != s.Deployment {
		return nil, denied
	}
	hash, e := hex.DecodeString(s.Binding)
	if e != nil || len(hash) != 32 || hex.EncodeToString(hash) != s.Binding {
		return nil, denied
	}
	return json.Marshal(sp.Envelope{Statement: s, Signature: in.Signature})
}
