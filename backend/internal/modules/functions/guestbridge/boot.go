package guestbridge

import (
	"crypto/ed25519"
	"encoding/json"
	"time"
)

const bootDomain = "superso.functions.guest-boot-profile/1\x00"

// BootProfile is provisioned on the read-only qualified root image, never a
// guest-supplied 'qualified' flag or tenant/application file. Public keys only.
type BootProfile struct {
	BrokerPipes    bool              `json:"broker_pipes,omitempty"`
	BuilderSHA256  string            `json:"builder_sha256,omitempty"`
	Schema         string            `json:"schema"`
	KeyID          string            `json:"key_id"`
	RuntimeKey     string            `json:"runtime_key"`
	Kind           string            `json:"kind"`
	AdapterSHA256  string            `json:"adapter_sha256"`
	AssignmentKeys map[string][]byte `json:"assignment_keys"`
	NotBefore      time.Time         `json:"not_before"`
	ExpiresAt      time.Time         `json:"expires_at"`
}
type SignedBootProfile struct {
	Payload   json.RawMessage `json:"payload"`
	Signature []byte          `json:"signature"`
}

func VerifyBootProfile(s SignedBootProfile, key ed25519.PublicKey, now time.Time) (BootProfile, error) {
	var p BootProfile
	if len(s.Payload) > 16<<10 || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, append([]byte(bootDomain), s.Payload...), s.Signature) || exact(s.Payload, &p, "broker_pipes", "schema", "key_id", "runtime_key", "kind", "adapter_sha256", "builder_sha256", "assignment_keys", "not_before", "expires_at") != nil || p.Schema != "superso.functions.guest-boot-profile/1" || p.KeyID == "" || p.RuntimeKey == "" || (p.Kind != "execution" && p.Kind != "readiness" && p.Kind != "build") || !digest(p.AdapterSHA256) || now.Before(p.NotBefore) || !now.Before(p.ExpiresAt) || p.ExpiresAt.Sub(p.NotBefore) > 30*24*time.Hour || len(p.AssignmentKeys) == 0 || len(p.AssignmentKeys) > 4 {
		return p, ErrUnavailable
	}
	if p.BrokerPipes && p.Kind != "execution" {
		return p, ErrUnavailable
	}
	if p.Kind == "build" {
		if !digest(p.BuilderSHA256) {
			return p, ErrUnavailable
		}
	} else if p.BuilderSHA256 != "" {
		return p, ErrUnavailable
	}
	for id, k := range p.AssignmentKeys {
		if id == "" || len(id) > 80 || len(k) != ed25519.PublicKeySize {
			return p, ErrUnavailable
		}
	}
	return p, nil
}
func (p BootProfile) assignmentKeys() map[string]ed25519.PublicKey {
	keys := map[string]ed25519.PublicKey{}
	for id, k := range p.AssignmentKeys {
		keys[id] = ed25519.PublicKey(k)
	}
	return keys
}
