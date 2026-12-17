package management

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"superso.io/core/internal/modules/functions/security"
)

// Custody is supplied by a trusted dedicated Functions vault process/configuration.
// Its implementation must not derive keys from dashboard JWTs or engineering env.
type Custody interface {
	KeyID() string
	RequestMAC(context.Context, []byte) (string, error)
	Seal(context.Context, security.SecretBinding, []byte) (ciphertext, wrappedKey, nonce []byte, err error)
}

// DedicatedKeys is an injectable local envelope-encryption implementation, not a
// key provisioning/rotation/backup service. Wrap and MAC keys must be distinct.
type DedicatedKeys struct {
	id        string
	wrap, mac []byte
}

func NewDedicatedKeys(id string, wrap, mac []byte) (*DedicatedKeys, error) {
	if id == "" || len(id) > 120 || len(wrap) != 32 || len(mac) != 32 || subtle.ConstantTimeCompare(wrap, mac) == 1 {
		return nil, ErrUnavailable
	}
	return &DedicatedKeys{id: id, wrap: append([]byte{}, wrap...), mac: append([]byte{}, mac...)}, nil
}
func (k *DedicatedKeys) KeyID() string { return k.id }
func (k *DedicatedKeys) RequestMAC(_ context.Context, body []byte) (string, error) {
	h := hmac.New(sha256.New, k.mac)
	h.Write([]byte("superso.functions.management-idempotency/1\x00"))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil)), nil
}
func (k *DedicatedKeys) Seal(_ context.Context, b security.SecretBinding, value []byte) ([]byte, []byte, []byte, error) {
	if b.KeyID != k.id {
		return nil, nil, nil, ErrUnavailable
	}
	dataKey := make([]byte, 32)
	if _, err := rand.Read(dataKey); err != nil {
		return nil, nil, nil, err
	}
	defer clear(dataKey)
	blob, err := security.SealSecret(dataKey, value, b)
	if err != nil {
		return nil, nil, nil, ErrInvalid
	}
	wrapBinding := b
	wrapBinding.KeyID = "wrap:" + b.KeyID
	wrapped, err := security.SealSecret(k.wrap, dataKey, wrapBinding)
	if err != nil {
		return nil, nil, nil, ErrUnavailable
	}
	// security.SealSecret format is version(1), nonce(12), ciphertext+GCM tag.
	return append([]byte{}, blob[13:]...), wrapped, append([]byte{}, blob[1:13]...), nil
}
