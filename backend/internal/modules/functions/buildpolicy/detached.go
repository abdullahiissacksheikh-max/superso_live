package buildpolicy

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"time"
)

// Detached is an existing boot-authority envelope carried outside the measured
// disk. It contains no signing key. Both issuer and guest recheck the signature.
type Detached struct {
	Payload   json.RawMessage `json:"payload"`
	Signature []byte          `json:"signature"`
}

// Resolve selects a signature for the exact admitted policy, including
// evidence and validity, rather than the stable profile identity alone.
func Resolve(p Policy, key ed25519.PublicKey, signatures map[string][]byte) (Detached, error) {
	if p.Schema != PolicySchemaV2 || Validate(p) != nil || len(key) != ed25519.PublicKeySize {
		return Detached{}, ErrPolicy
	}
	raw, e := json.Marshal(p)
	if e != nil || len(raw) > 32<<10 {
		return Detached{}, ErrPolicy
	}
	sig := signatures[digest(raw)]
	if !ed25519.Verify(key, append([]byte(p.Schema+"\x00"), raw...), sig) {
		return Detached{}, ErrPolicy
	}
	return Detached{Payload: raw, Signature: append([]byte(nil), sig...)}, nil
}

// Approvals checks the exact canonical payloads before enabling build slots.
// No authorization is inferred from a digest alone.
func Approvals(key ed25519.PublicKey, entries []Detached, now time.Time) (map[string][]byte, error) {
	if len(key) != ed25519.PublicKeySize || len(entries) == 0 || len(entries) > 128 {
		return nil, ErrPolicy
	}
	signatures := make(map[string][]byte, len(entries))
	for _, entry := range entries {
		var p Policy
		if len(entry.Payload) > 32<<10 || json.Unmarshal(entry.Payload, &p) != nil || now.Before(p.NotBefore) || !now.Before(p.ExpiresAt) || p.ExpiresAt.Sub(p.NotBefore) > 30*24*time.Hour {
			return nil, ErrPolicy
		}
		pin := digest(entry.Payload)
		if _, exists := signatures[pin]; exists {
			return nil, ErrPolicy
		}
		signatures[pin] = append([]byte(nil), entry.Signature...)
		signed, e := Resolve(p, key, signatures)
		if e != nil || !bytes.Equal(signed.Payload, entry.Payload) {
			return nil, ErrPolicy
		}
	}
	return signatures, nil
}
