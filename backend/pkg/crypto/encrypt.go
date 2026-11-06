// Package crypto provides AES-256-GCM encryption for secrets stored at rest.
//
// The encryption key is derived from the application's JWT secret via SHA-256,
// producing a 32-byte key suitable for AES-256. This means no additional
// environment variable is required.
//
// Ciphertexts are stored as base64 (standard encoding) strings in the database.
// Each encryption call generates a fresh 12-byte random nonce that is prepended
// to the ciphertext before base64 encoding.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

// ErrDecryptFailed is returned when decryption fails (bad key, corrupted data, or tampered ciphertext).
var ErrDecryptFailed = errors.New("decryption failed: invalid key or corrupted ciphertext")

// DeriveKey produces a 32-byte AES-256 key from an arbitrary-length secret
// using SHA-256. The output is deterministic for a given input.
func DeriveKey(secret string) []byte {
	h := sha256.Sum256([]byte(secret))
	return h[:]
}

// Encrypt encrypts plaintext using AES-256-GCM with a freshly generated nonce.
// Returns a base64-encoded string in the format: base64(nonce || ciphertext || tag).
// key must be exactly 32 bytes (use DeriveKey to obtain one).
func Encrypt(key []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("crypto.Encrypt: create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("crypto.Encrypt: create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("crypto.Encrypt: generate nonce: %w", err)
	}

	// Seal appends ciphertext+tag to nonce.
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt decrypts a base64-encoded ciphertext produced by Encrypt.
// key must be the same 32-byte key used during encryption.
// Returns ErrDecryptFailed on any decryption error to avoid leaking details.
func Decrypt(key []byte, ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", ErrDecryptFailed
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", ErrDecryptFailed
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", ErrDecryptFailed
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", ErrDecryptFailed
	}

	nonce, cipherBytes := data[:nonceSize], data[nonceSize:]
	plainBytes, err := gcm.Open(nil, nonce, cipherBytes, nil)
	if err != nil {
		return "", ErrDecryptFailed
	}

	return string(plainBytes), nil
}
