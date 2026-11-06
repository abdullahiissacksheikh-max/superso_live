package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/google/uuid"
	apiKeyErrors "superso.io/core/internal/modules/apikey/errors"
)

// SecretCipher uses a dedicated externally managed key, never a database or JWT secret.
// Keep this key stable and backed up in the deployment's secret manager.
type SecretCipher struct{ aead cipher.AEAD }

// NewSecretCipher accepts a standard base64-encoded, exactly 32-byte key.
// An absent key disables secret operations, without disabling hash authentication.
func NewSecretCipher(encoded string) (*SecretCipher, error) {
	if encoded == "" {
		return nil, nil
	}
	key, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("API_KEY_ENCRYPTION_KEY must be base64 encoding of exactly 32 bytes")
	}
	defer clear(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, apiKeyErrors.ErrSecretUnavailable
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, apiKeyErrors.ErrSecretUnavailable
	}
	return &SecretCipher{aead: aead}, nil
}

// Envelope v1: version byte || fresh 96-bit nonce || authenticated ciphertext.
func secretAAD(id, projectID uuid.UUID, hash string) []byte {
	return []byte("superso/api-key-secret/v1/" + projectID.String() + "/" + id.String() + "/" + hash)
}
func (s *SecretCipher) encrypt(id, projectID uuid.UUID, hash, plain string) ([]byte, error) {
	if s == nil {
		return nil, apiKeyErrors.ErrSecretUnavailable
	}
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, apiKeyErrors.ErrSecretUnavailable
	}
	envelope := append([]byte{1}, nonce...)
	return s.aead.Seal(envelope, nonce, []byte(plain), secretAAD(id, projectID, hash)), nil
}
func (s *SecretCipher) decrypt(id, projectID uuid.UUID, hash string, envelope []byte) (string, error) {
	if s == nil || len(envelope) < 1+s.aead.NonceSize()+s.aead.Overhead() || envelope[0] != 1 {
		return "", apiKeyErrors.ErrSecretUnavailable
	}
	n := s.aead.NonceSize()
	plain, err := s.aead.Open(nil, envelope[1:1+n], envelope[1+n:], secretAAD(id, projectID, hash))
	if err != nil {
		return "", apiKeyErrors.ErrSecretUnavailable
	}
	defer clear(plain)
	result := string(plain)
	if hashKey(result) != hash {
		return "", apiKeyErrors.ErrSecretUnavailable
	}
	return result, nil
}
