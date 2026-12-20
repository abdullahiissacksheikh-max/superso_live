package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"time"

	"superso.io/core/internal/modules/functions/artifact"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

const observerUnit = "/run/credentials/superso-artifact-observe.service"

// The supervisor supplies the public observer pin independently of the review.
// Never sign a caller-supplied statement or accept a target purpose over stdin.
type observation struct {
	Observer ed25519.PublicKey
	Input    reviewInput
}

func (o observation) distinct(c config) bool {
	if !validKey(o.Observer) {
		return false
	}
	for _, k := range []ed25519.PublicKey{c.Manifest, c.Reviewer, c.Verifier, c.Scanner, c.Gateway} {
		if bytes.Equal(k, o.Observer) {
			return false
		}
	}
	return true
}
func (o observation) receipt(c config, in inputs, a workload, manifest []byte, expires time.Time, key ed25519.PrivateKey) ([]byte, error) {
	r := o.Input.Review
	expected := reviewInput{c.Deployment, pins{c.ScannerID, c.VerifierID, c.ManifestID, a.PolicySHA256, c.Scanner, c.Verifier}, review{a.Identity, in.Scan, sp.ArtifactSeal{Verification: in.Verification, ManifestKeyID: c.ManifestID, ManifestSignature: r.Seal.ManifestSignature}}}
	if digest(expected) != digest(o.Input) || artifact.Verify(manifest, a.Identity.ArtifactSHA256, c.ManifestID, r.Seal.ManifestSignature, c.Manifest) != nil {
		return nil, denied
	}
	now := time.Now().UTC()
	end := min(expires.Unix(), a.ExpiresAt.Unix(), a.Identity.Deadline.Unix())
	if _, err := c.review(in.Workload, now); err != nil || end <= now.Unix() || end-now.Unix() > 60 {
		return nil, denied
	}
	result, err := json.Marshal(r)
	if err != nil || len(result) > 16<<10 {
		return nil, denied
	}
	st := sp.Statement{Deployment: c.Deployment.String(), Purpose: "artifact-review", Binding: digest(a.Identity), Issued: now.Unix(), Expires: end, Result: result}
	raw, err := json.Marshal(st)
	if err != nil {
		return nil, denied
	}
	return json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(key, append([]byte(sp.Domain), raw...))})
}
