package gateway

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"superso.io/core/internal/modules/functions/artifact"
)

// AESVault is actual envelope key wrapping, not key provisioning. Dedicated
// injected keys/policy must be qualified independently; no environment fallback.
type AESVault struct {
	active string
	keys   map[string][]byte
	policy KeyPolicy
}

func NewAESVault(active string, keys map[string][]byte, policy KeyPolicy) (*AESVault, error) {
	if active == "" || len(active) > 128 || nilish(policy) {
		return nil, ErrUnavailable
	}
	v := &AESVault{active: active, keys: map[string][]byte{}, policy: policy}
	for id, key := range keys {
		if id == "" || len(id) > 128 || len(key) != 32 {
			return nil, ErrIntegrity
		}
		v.keys[id] = append([]byte{}, key...)
	}
	if v.keys[active] == nil {
		return nil, ErrUnavailable
	}
	return v, nil
}
func (v *AESVault) Check(ctx context.Context, s ObjectSpec, id string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if v == nil || nilish(v.policy) || v.keys[id] == nil {
		return ErrUnavailable
	}
	if v.policy.Allow(ctx, id, s, "object-key") != nil {
		return ErrDenied
	}
	return nil
}
func (v *AESVault) Wrap(ctx context.Context, s ObjectSpec, key []byte) (WrappedKey, error) {
	var out WrappedKey
	if len(key) != 32 || v == nil {
		return out, ErrIntegrity
	}
	if err := v.Check(ctx, s, v.active); err != nil {
		return out, err
	}
	block, err := aes.NewCipher(v.keys[v.active])
	if err != nil {
		return out, ErrUnavailable
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		return out, err
	}
	out.KeyID = v.active
	out.Nonce = make([]byte, g.NonceSize())
	if _, err = rand.Read(out.Nonce); err != nil {
		return out, err
	}
	out.Ciphertext = g.Seal(nil, out.Nonce, key, append([]byte("superso.functions.object-key/1\x00"), jsonBinding(s)...))
	return out, nil
}
func (v *AESVault) Unwrap(ctx context.Context, s ObjectSpec, w WrappedKey) ([]byte, error) {
	if err := v.Check(ctx, s, w.KeyID); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(v.keys[w.KeyID])
	if err != nil {
		return nil, ErrUnavailable
	}
	g, err := cipher.NewGCM(block)
	if err != nil || len(w.Nonce) != g.NonceSize() || len(w.Ciphertext) != 32+g.Overhead() {
		return nil, ErrIntegrity
	}
	key, err := g.Open(nil, w.Nonce, w.Ciphertext, append([]byte("superso.functions.object-key/1\x00"), jsonBinding(s)...))
	if err != nil {
		return nil, ErrIntegrity
	}
	return key, nil
}

type EdSigner struct {
	id     string
	key    ed25519.PrivateKey
	policy KeyPolicy
}

func NewEdSigner(id string, key ed25519.PrivateKey, policy KeyPolicy) (*EdSigner, error) {
	if id == "" || len(id) > 128 || len(key) != ed25519.PrivateKeySize || nilish(policy) {
		return nil, ErrUnavailable
	}
	return &EdSigner{id, append(ed25519.PrivateKey{}, key...), policy}, nil
}
func (s *EdSigner) Sign(ctx context.Context, purpose string, payload []byte) (Signed, error) {
	if ctx.Err() != nil {
		return Signed{}, ctx.Err()
	}
	if s == nil || nilish(s.policy) || s.policy.Allow(ctx, s.id, ObjectSpec{}, purpose) != nil {
		return Signed{}, ErrDenied
	}
	if (purpose != "superso.functions.private-object/1" && purpose != "superso.functions.object-erasure/1" && purpose != "superso.functions.object-backup/1") || len(payload) == 0 || len(payload) > signingLimit(purpose) {
		return Signed{}, ErrIntegrity
	}
	return Signed{KeyID: s.id, Payload: append(json.RawMessage{}, payload...), Signature: ed25519.Sign(s.key, append([]byte(purpose+"\x00"), payload...))}, nil
}
func verifySigned(s Signed, keys map[string]ed25519.PublicKey, purpose string) error {
	if len(s.KeyID) < 1 || len(s.KeyID) > 128 {
		return ErrIntegrity
	}
	k := keys[s.KeyID]
	if len(k) != ed25519.PublicKeySize || len(s.Payload) == 0 || len(s.Payload) > signingLimit(purpose) || !ed25519.Verify(k, append([]byte(purpose+"\x00"), s.Payload...), s.Signature) {
		return ErrIntegrity
	}
	return nil
}
func digest(b []byte) string { return artifact.Digest(b) }

func signingLimit(purpose string) int {
	if purpose == "superso.functions.object-backup/1" {
		return 8 << 20
	}
	return 16 << 10
}

const metadataLimit = 4 << 20

func (v *AESVault) metadataCipher(ctx context.Context, id string) (cipher.AEAD, error) {
	if v == nil || nilish(v.policy) || v.keys[id] == nil {
		return nil, ErrUnavailable
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if v.policy.Allow(ctx, id, ObjectSpec{}, "object-metadata") != nil {
		return nil, ErrDenied
	}
	derive := hmac.New(sha256.New, v.keys[id])
	derive.Write([]byte("superso.functions.private-metadata-key/1"))
	key := derive.Sum(nil)
	defer clear(key)
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, ErrUnavailable
	}
	return cipher.NewGCM(block)
}
func (v *AESVault) SealMetadata(ctx context.Context, scope string, plain []byte) (WrappedKey, error) {
	var out WrappedKey
	if v == nil || len(scope) < 1 || len(scope) > 256 || len(plain) < 1 || len(plain) > metadataLimit {
		return out, ErrIntegrity
	}
	g, e := v.metadataCipher(ctx, v.active)
	if e != nil {
		return out, e
	}
	n := ((len(plain) + 4 + 4095) / 4096) * 4096
	padded := make([]byte, n)
	defer clear(padded)
	// #nosec G115 -- plaintext length is bounded by metadataLimit above
	binary.BigEndian.PutUint32(padded[:4], uint32(len(plain)))
	copy(padded[4:], plain)
	out.KeyID = v.active
	out.Nonce = make([]byte, g.NonceSize())
	if _, e = rand.Read(out.Nonce); e != nil {
		return out, e
	}
	out.Ciphertext = g.Seal(nil, out.Nonce, padded, []byte("superso.functions.private-metadata/1\x00"+scope))
	return out, nil
}
func (v *AESVault) OpenMetadata(ctx context.Context, scope string, w WrappedKey) ([]byte, error) {
	if len(scope) < 1 || len(scope) > 256 {
		return nil, ErrIntegrity
	}
	g, e := v.metadataCipher(ctx, w.KeyID)
	if e != nil {
		return nil, e
	}
	if len(w.Nonce) != g.NonceSize() || len(w.Ciphertext) < 4096+g.Overhead() || len(w.Ciphertext) > metadataLimit+4096+g.Overhead() || (len(w.Ciphertext)-g.Overhead())%4096 != 0 {
		return nil, ErrIntegrity
	}
	padded, e := g.Open(nil, w.Nonce, w.Ciphertext, []byte("superso.functions.private-metadata/1\x00"+scope))
	if e != nil {
		return nil, ErrIntegrity
	}
	defer clear(padded)
	n := binary.BigEndian.Uint32(padded[:4])
	if n < 1 || n > metadataLimit || int(n) > len(padded)-4 {
		return nil, ErrIntegrity
	}
	for _, b := range padded[4+int(n):] {
		if b != 0 {
			return nil, ErrIntegrity
		}
	}
	return append([]byte{}, padded[4:4+int(n)]...), nil
}
