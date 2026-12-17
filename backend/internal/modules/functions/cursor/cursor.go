// Package cursor signs opaque metadata pagination state. It grants no authority;
// every page still revalidates current native owner/project/resource ancestry.
package cursor

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"golang.org/x/crypto/hkdf"
	"io"
	"strings"
)

var ErrInvalid = errors.New("invalid functions cursor")
var ErrUnavailable = errors.New("functions cursor signing unavailable")

const domain = "superso.functions.metadata-cursor/1"

type Signer struct{ key [32]byte }

// New derives a purpose-separated control-plane key. No tenant secret, artifact
// or runtime capability is encrypted/signed with it; root material is not kept.
func New(root []byte) (*Signer, error) {
	if len(root) < 32 {
		return nil, ErrUnavailable
	}
	s := &Signer{}
	if _, e := io.ReadFull(hkdf.New(sha256.New, root, nil, []byte(domain)), s.key[:]); e != nil {
		return nil, ErrUnavailable
	}
	return s, nil
}
func (s *Signer) Seal(body []byte) (string, error) {
	if s == nil {
		return "", ErrUnavailable
	}
	if len(body) == 0 || len(body) > 1400 {
		return "", ErrInvalid
	}
	payload := base64.RawURLEncoding.EncodeToString(body)
	h := hmac.New(sha256.New, s.key[:])
	h.Write([]byte(domain + "\x00" + payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(h.Sum(nil)), nil
}
func (s *Signer) Open(token string) ([]byte, error) {
	if s == nil {
		return nil, ErrUnavailable
	}
	if len(token) > 2048 {
		return nil, ErrInvalid
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, ErrInvalid
	}
	signature, e := base64.RawURLEncoding.DecodeString(parts[1])
	if e != nil || len(signature) != 32 {
		return nil, ErrInvalid
	}
	h := hmac.New(sha256.New, s.key[:])
	h.Write([]byte(domain + "\x00" + parts[0]))
	if !hmac.Equal(signature, h.Sum(nil)) {
		return nil, ErrInvalid
	}
	body, e := base64.RawURLEncoding.DecodeString(parts[0])
	if e != nil || len(body) == 0 || len(body) > 1400 {
		return nil, ErrInvalid
	}
	return body, nil
}
