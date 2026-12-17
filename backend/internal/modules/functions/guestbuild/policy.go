package guestbuild

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"superso.io/core/internal/modules/functions/buildpolicy"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"time"
)

func steps(language string) ([]Step, error)      { return buildpolicy.Steps(language) }
func environment(language, arch string) []string { return buildpolicy.Environment(language, arch) }
func PolicySHA256(language, arch string) (string, error) {
	return buildpolicy.PolicySHA256(language, arch)
}
func ProfileSHA256(p Policy) (string, error)          { return buildpolicy.ProfileSHA256(p) }
func CompositeProfileSHA256(p Policy) (string, error) { return buildpolicy.CompositeProfileSHA256(p) }
func requiredTemplates(language string) []string      { return buildpolicy.RequiredTemplates(language) }
func validatePolicy(p Policy) error                   { return buildpolicy.Validate(p) }
func verifyPolicy(s SignedPolicy, key ed25519.PublicKey, now time.Time) (Policy, error) {
	var p Policy
	if json.Unmarshal(s.Payload, &p) != nil || (p.Schema != PolicySchema && p.Schema != buildpolicy.PolicySchemaV2) {
		return p, ErrPolicy
	}
	if len(key) != ed25519.PublicKeySize || len(s.Payload) > 32<<10 || fnruntime.ValidateJSON(s.Payload, 32<<10) != nil || !ed25519.Verify(key, append([]byte(p.Schema+"\x00"), s.Payload...), s.Signature) {
		return p, ErrPolicy
	}
	d := json.NewDecoder(bytes.NewReader(s.Payload))
	d.DisallowUnknownFields()
	if d.Decode(&p) != nil {
		return p, ErrPolicy
	}
	canonical, _ := json.Marshal(p)
	if !bytes.Equal(canonical, s.Payload) || validatePolicy(p) != nil || now.Before(p.NotBefore) || !now.Before(p.ExpiresAt) || p.ExpiresAt.Sub(p.NotBefore) > 30*24*time.Hour {
		return p, ErrPolicy
	}
	return p, nil
}

func decodeEnvelope(raw []byte, out any) error {
	if fnruntime.ValidateJSON(raw, 48<<10) != nil {
		return ErrPolicy
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil || len(m) != 2 || m["payload"] == nil || m["signature"] == nil || bytes.Equal(m["payload"], []byte("null")) || bytes.Equal(m["signature"], []byte("null")) {
		return ErrPolicy
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return ErrPolicy
	}
	return nil
}
