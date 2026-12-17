package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	bp "superso.io/core/internal/modules/functions/buildpolicy"
	"time"
)

func publicDigest(b []byte) string { d := sha256.Sum256(b); return hex.EncodeToString(d[:]) }

// Input is canonical JSON without a trailing newline. Signing is external.
func policyMessage(raw []byte, now time.Time) ([]byte, error) {
	var p bp.Policy
	if len(raw) > 32<<10 || !exact(raw, &p) || p.Schema != bp.PolicySchemaV2 || bp.Validate(p) != nil || now.Before(p.NotBefore) || !now.Before(p.ExpiresAt) || p.ExpiresAt.Sub(p.NotBefore) > 30*24*time.Hour {
		return nil, denied
	}
	return append([]byte(bp.PolicySchemaV2+"\x00"), raw...), nil
}

type policyResponse struct {
	Policy    json.RawMessage
	Authority ed25519.PublicKey
	Signature []byte
}
type policyPins struct {
	BuildBootAuthority   ed25519.PublicKey
	BuildPolicyApprovals []bp.Detached
}

func assemblePolicy(r io.Reader, pin string, now time.Time) ([]byte, error) {
	raw, e := io.ReadAll(io.LimitReader(r, (40<<10)+1))
	var a policyResponse
	if e != nil || len(raw) > 40<<10 || !exact(raw, &a) || len(a.Authority) != ed25519.PublicKeySize || bytes.Equal(a.Authority, make([]byte, 32)) || publicDigest(a.Authority) != pin {
		return nil, denied
	}
	msg, e := policyMessage(a.Policy, now)
	if e != nil || !ed25519.Verify(a.Authority, msg, a.Signature) {
		return nil, denied
	}
	return json.Marshal(policyPins{a.Authority, []bp.Detached{{Payload: a.Policy, Signature: a.Signature}}})
}
