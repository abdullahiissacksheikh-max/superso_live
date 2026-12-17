package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"io"

	"github.com/google/uuid"
)

// SecretBinding is immutable associated data. An engineering key is never
// accepted implicitly: the caller must provide a dedicated custody-managed key.
type SecretBinding struct {
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment"`
	SecretID    uuid.UUID `json:"secret_id"`
	Version     int64     `json:"version"`
	KeyID       string    `json:"key_id"`
}

func (b SecretBinding) aad() ([]byte, error) {
	if b.ProjectID == uuid.Nil || b.SecretID == uuid.Nil || b.Version < 1 || b.KeyID == "" || len(b.KeyID) > 128 || (b.Environment != "development" && b.Environment != "production") {
		return nil, ErrDenied
	}
	return json.Marshal(b)
}
func aead(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, ErrDenied
	}
	c, e := aes.NewCipher(key)
	if e != nil {
		return nil, ErrDenied
	}
	return cipher.NewGCM(c)
}

// SealSecret produces versioned randomized ciphertext, not a management response.
// Key wrapping, revocation checks and custody are required before persistence use.
func SealSecret(key, plaintext []byte, b SecretBinding) ([]byte, error) {
	if len(plaintext) == 0 || len(plaintext) > 16384 {
		return nil, ErrDenied
	}
	ad, e := b.aad()
	if e != nil {
		return nil, e
	}
	a, e := aead(key)
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = io.ReadFull(rand.Reader, nonce); e != nil {
		return nil, e
	}
	out := append([]byte{1}, nonce...)
	return a.Seal(out, nonce, plaintext, ad), nil
}
func OpenSecret(key, blob []byte, b SecretBinding) ([]byte, error) {
	ad, e := b.aad()
	if e != nil {
		return nil, e
	}
	a, e := aead(key)
	if e != nil {
		return nil, e
	}
	if len(blob) < 1+a.NonceSize()+a.Overhead() || len(blob) > 1+a.NonceSize()+a.Overhead()+16384 || blob[0] != 1 {
		return nil, ErrDenied
	}
	n := blob[1 : 1+a.NonceSize()]
	v, e := a.Open(nil, n, blob[1+a.NonceSize():], ad)
	if e != nil {
		return nil, ErrDenied
	}
	return v, nil
}
