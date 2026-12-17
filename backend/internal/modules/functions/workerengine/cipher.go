package workerengine

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// AESReplayCipher is an injectable worker-domain cipher, not key provisioning.
// Keep historical keys until every referencing live/unsettled physical lease
// has been durably reconciled, including deadline grace and recovery backlog.
// A deadline alone never proves ciphertext or held resource custody can expire.
type AESReplayCipher struct {
	active string
	keys   map[string][]byte
}

func NewAESReplayCipher(active string, keys map[string][]byte) (*AESReplayCipher, error) {
	c := &AESReplayCipher{active: active, keys: map[string][]byte{}}
	if active == "" || len(active) > 128 {
		return nil, ErrInvalid
	}
	for id, key := range keys {
		if id == "" || len(id) > 128 || len(key) != 32 {
			return nil, ErrInvalid
		}
		c.keys[id] = append([]byte{}, key...)
	}
	if c.keys[active] == nil {
		return nil, ErrUnavailable
	}
	return c, nil
}
func aad(binding ClaimBinding) []byte {
	b, _ := json.Marshal(binding)
	return append([]byte("superso.functions.worker-claim/1\x00"), b...)
}
func (c *AESReplayCipher) Seal(ctx context.Context, b ClaimBinding, plain []byte) (string, []byte, error) {
	if ctx.Err() != nil {
		return "", nil, ctx.Err()
	}
	if len(plain) < 1 || len(plain) > 16<<10 {
		return "", nil, ErrInvalid
	}
	block, err := aes.NewCipher(c.keys[c.active])
	if err != nil {
		return "", nil, ErrUnavailable
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		return "", nil, ErrUnavailable
	}
	nonce := make([]byte, g.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", nil, err
	}
	blob := append([]byte{1}, nonce...)
	return c.active, g.Seal(blob, nonce, plain, aad(b)), nil
}
func (c *AESReplayCipher) Open(ctx context.Context, key string, b ClaimBinding, blob []byte) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	material := c.keys[key]
	if material == nil {
		return nil, ErrUnavailable
	}
	block, err := aes.NewCipher(material)
	if err != nil {
		return nil, ErrUnavailable
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrUnavailable
	}
	if len(blob) < 1+g.NonceSize()+g.Overhead() || len(blob) > 16384+1+g.NonceSize()+g.Overhead() || blob[0] != 1 {
		return nil, ErrStale
	}
	plain, err := g.Open(nil, blob[1:1+g.NonceSize()], blob[1+g.NonceSize():], aad(b))
	if err != nil {
		return nil, ErrStale
	}
	return plain, nil
}
func (c *AESReplayCipher) Fingerprint(ctx context.Context, keyID string, body []byte) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if len(body) > 320<<10 {
		return "", ErrInvalid
	}
	material := c.keys[keyID]
	if material == nil {
		return "", ErrUnavailable
	}
	derive := hmac.New(sha256.New, material)
	derive.Write([]byte("superso.functions.worker-request-key/1"))
	h := hmac.New(sha256.New, derive.Sum(nil))
	h.Write([]byte("superso.functions.worker-request/1\x00"))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil)), nil
}
