package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"os"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	bp "superso.io/core/internal/modules/functions/buildplane"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// Public pins only. The issuer can neither scan nor sign a build artifact.
// W05 independently verifies the scanner, verifier and manifest signatures.
type ArtifactPins struct {
	ScannerID, VerifierID, ManifestID, PolicySHA256 string
	Scanner, Verifier                               ed25519.PublicKey
}

type ArtifactReview struct {
	Identity sp.ArtifactIdentity
	Scan     bp.Signed
	Seal     sp.ArtifactSeal
}

type ReviewInput struct {
	Deployment uuid.UUID
	Pins       ArtifactPins
	Review     ArtifactReview
}

func artifactHash(s string) bool {
	raw, e := hex.DecodeString(s)
	return e == nil && len(raw) == 32 && hex.EncodeToString(raw) == s && !bytes.Equal(raw, make([]byte, 32))
}

func (p ArtifactPins) valid() bool {
	for _, k := range []string{p.ScannerID, p.VerifierID, p.ManifestID} {
		if k == "" || len(k) > 128 {
			return false
		}
	}
	for _, k := range []ed25519.PublicKey{p.Scanner, p.Verifier} {
		if len(k) != 32 || bytes.Equal(k, make([]byte, 32)) {
			return false
		}
	}
	return !bytes.Equal(p.Scanner, p.Verifier) && artifactHash(p.PolicySHA256)
}

func (c config) validArtifacts() bool {
	if c.Role != "policy" || c.Artifacts == nil || !c.Artifacts.valid() || len(c.Seed) != 32 {
		return false
	}
	key := ed25519.NewKeyFromSeed(c.Seed)
	defer clear(key)
	for _, p := range []ed25519.PublicKey{c.Artifacts.Scanner, c.Artifacts.Verifier} {
		if bytes.Equal(p, c.Observer) || bytes.Equal(p, key[32:]) || c.Gateway != nil && bytes.Equal(c.Gateway.Profile.Public, p) {
			return false
		}
	}
	return true
}

func (p ArtifactPins) validity(r ArtifactReview, now time.Time) (int64, error) {
	var a ac.ScanReceipt
	var b bp.ArtifactVerification
	s := r.Identity
	if !p.valid() || r.Scan.KeyID != p.ScannerID || r.Seal.Verification.KeyID != p.VerifierID || r.Seal.ManifestKeyID != p.ManifestID || len(r.Seal.ManifestSignature) != 64 ||
		!exact(r.Scan.Payload, &a) || !exact(r.Seal.Verification.Payload, &b) ||
		!ed25519.Verify(p.Scanner, append([]byte("superso.functions.artifact-scan/1\x00"), r.Scan.Payload...), r.Scan.Signature) ||
		!ed25519.Verify(p.Verifier, append([]byte("superso.functions.verified-build-artifact/1\x00"), r.Seal.Verification.Payload...), r.Seal.Verification.Signature) {
		return 0, denied
	}
	if s.Stage != "development" && s.Stage != "staging" && s.Stage != "production" || (s.Environment != "development" && s.Environment != "production") || s.Generation < 1 || s.PolicyEpoch < 0 || s.SizeBytes < 1 || s.SizeBytes > artifact.MaxArtifactBytes || !s.Deadline.After(now) {
		return 0, denied
	}
	for _, id := range []uuid.UUID{s.ProjectID, s.FunctionID, s.SourceID, s.BuildID, s.JobID, s.WorkerID, s.LeaseID, s.ArtifactID} {
		if id == uuid.Nil {
			return 0, denied
		}
	}
	for _, d := range []string{s.ArtifactSHA256, s.ManifestSHA256, s.SBOMSHA256, s.ProvenanceSHA256, s.SourceSHA256, s.SourceManifestSHA256, s.ProfileSHA256, s.FilesSHA256, a.EvidenceSHA256, b.EvidenceSHA256} {
		if !artifactHash(d) {
			return 0, denied
		}
	}
	if a.Schema != "superso.functions.artifact-scan/1" || a.PolicySHA256 != p.PolicySHA256 || a.ProjectID != s.ProjectID || a.BuildID != s.BuildID || a.JobID != s.JobID || a.LeaseID != s.LeaseID || a.Generation != s.Generation || a.PolicyEpoch != s.PolicyEpoch || a.ArtifactID != s.ArtifactID ||
		a.ArtifactSHA256 != s.ArtifactSHA256 || a.ManifestSHA256 != s.ManifestSHA256 || a.SBOMSHA256 != s.SBOMSHA256 || a.ProvenanceSHA256 != s.ProvenanceSHA256 || a.ProfileSHA256 != s.ProfileSHA256 {
		return 0, denied
	}
	if b.ProjectID != s.ProjectID || b.Environment != s.Environment || b.FunctionID != s.FunctionID || b.SourceID != s.SourceID || b.BuildID != s.BuildID || b.JobID != s.JobID || b.LeaseID != s.LeaseID || b.WorkerID != s.WorkerID || b.Generation != s.Generation || b.PolicyEpoch != s.PolicyEpoch || b.ArtifactID != s.ArtifactID ||
		b.ArtifactSHA256 != s.ArtifactSHA256 || b.ManifestSHA256 != s.ManifestSHA256 || b.BuildProfileSHA256 != s.ProfileSHA256 || b.SourceSHA256 != s.SourceSHA256 || b.SourceManifestSHA256 != s.SourceManifestSHA256 || b.VerifiedFilesSHA256 != s.FilesSHA256 || b.IssuedAt.Before(a.IssuedAt) {
		return 0, denied
	}
	for _, window := range [][2]time.Time{{a.IssuedAt, a.ExpiresAt}, {b.IssuedAt, b.ExpiresAt}} {
		if window[0].After(now) || !window[1].After(now) || window[1].After(s.Deadline) || window[1].Sub(window[0]) > time.Minute {
			return 0, denied
		}
	}
	expires := min(a.ExpiresAt.Unix(), b.ExpiresAt.Unix())
	if expires <= now.Unix() {
		return 0, denied
	}
	return expires, nil
}

func prepareReview(raw []byte) ([]byte, error) {
	var in ReviewInput
	if !exact(raw, &in) || in.Deployment == uuid.Nil {
		return nil, denied
	}
	now := time.Now().UTC()
	expires, e := in.Pins.validity(in.Review, now)
	if e != nil {
		return nil, denied
	}
	binding, e := scopeHash(in.Review.Identity)
	if e != nil {
		return nil, denied
	}
	value, e := json.Marshal(in.Review)
	if e != nil || len(value) > 16<<10 {
		return nil, denied
	}
	msg, e := json.Marshal(sp.Statement{Deployment: in.Deployment.String(), Purpose: "artifact-review", Binding: binding, Issued: now.Unix(), Expires: expires, Result: value})
	if e != nil {
		return nil, denied
	}
	return append([]byte(sp.Domain), msg...), nil
}

func (c config) artifactDecision(root *os.Root, q sp.Request) ([]byte, error) {
	var request sp.ArtifactChallenge
	if !c.validArtifacts() || !exact(q.Subject, &request) || !artifactHash(request.Identity) || !artifactHash(request.Active) {
		return nil, denied
	}
	grant, e := c.approved(root, sp.Request{Deployment: q.Deployment, Purpose: "artifact-review", Binding: request.Identity})
	var review ArtifactReview
	if e != nil || len(grant.Result) > 16<<10 || !exact(grant.Result, &review) || review.Identity.Stage != c.Stage {
		return nil, denied
	}
	hash, e := scopeHash(review.Identity)
	if e != nil || hash != request.Identity {
		return nil, denied
	}
	var result any
	switch q.Purpose {
	case "reviewed-scan":
		if request.Scan != "" {
			return nil, denied
		}
		result = review.Scan
	case "reviewed-seal":
		scan, e := scopeHash(review.Scan)
		if e != nil || scan != request.Scan {
			return nil, denied
		}
		result = review.Seal
	default:
		return nil, denied
	}
	response, e := json.Marshal(result)
	if e != nil {
		return nil, denied
	}
	now := time.Now().UTC()
	expires, e := c.Artifacts.validity(review, now)
	if e != nil || grant.Expires <= now.Unix() {
		return nil, denied
	}
	return c.sign(sp.Statement{Purpose: q.Purpose, Binding: q.Binding, Deployment: q.Deployment, Issued: now.Unix(), Expires: min(expires, grant.Expires), Result: response}, q)
}
