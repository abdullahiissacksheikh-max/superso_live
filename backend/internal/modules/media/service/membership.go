package service

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

type memberIssuer struct{ key ed25519.PrivateKey }

func loadMemberIssuer(path string) (*memberIssuer, error) {
	if path == "" {
		return nil, nil
	}
	bad := errors.New("invalid media membership identity")
	info, err := os.Lstat(path)
	if !filepath.IsAbs(path) || err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 4096 {
		return nil, bad
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, bad
	}
	defer clear(raw)
	block, rest := pem.Decode(raw)
	if block == nil || block.Type != "PRIVATE KEY" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, bad
	}
	defer clear(block.Bytes)
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	key, ok := k.(ed25519.PrivateKey)
	if err != nil || !ok || bytes.Equal(key.Seed(), make([]byte, ed25519.SeedSize)) {
		return nil, bad
	}
	return &memberIssuer{key}, nil
}

type membership struct {
	Project     uuid.UUID `json:"project"`
	Session     uuid.UUID `json:"session"`
	Participant uuid.UUID `json:"participant"`
	ID          uuid.UUID `json:"id"`
	Epoch       int       `json:"epoch"`
	Algorithm   string    `json:"algorithm"`
	PublicKey   string    `json:"public_key"`
	Issued      int64     `json:"issued"`
	Expires     int64     `json:"expires"`
}

// Proofs are short-lived attestations of current authenticated participant
// membership, not bearer credentials, device identity or proof of possession.
func (s *MediaServices) MemberProofs(ctx context.Context, project, session uuid.UUID, keys []*model.E2EEKey) (map[uuid.UUID]string, error) {
	if s.issuer == nil {
		return nil, nil
	}
	issued := s.now().Unix()
	active, err := s.store.ActiveAnnouncements(ctx, project, session)
	if err != nil {
		return nil, internal(err, "read active membership")
	}
	proofs := map[uuid.UUID]string{}
	for _, key := range keys {
		cur, ok := active[key.ID]
		if !ok || key.SessionID != session || key.ParticipantID != cur.ParticipantID || key.PublicKey != cur.PublicKey || key.Algorithm != cur.Algorithm || key.Epoch != cur.Epoch || !memberPublicKey(key) {
			continue
		}
		raw, err := json.Marshal(membership{project, session, key.ParticipantID, key.ID, key.Epoch, key.Algorithm, key.PublicKey, issued, issued + 30})
		if err != nil {
			return nil, internal(err, "encode membership")
		}
		body := "superso-media-member-v1." + base64.RawURLEncoding.EncodeToString(raw)
		proofs[key.ID] = body + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(s.issuer.key, []byte(body)))
	}
	return proofs, nil
}
func memberPublicKey(key *model.E2EEKey) bool {
	if key.Epoch < 0 || len(key.PublicKey) > 256 {
		return false
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(key.PublicKey)
	if err != nil || base64.RawURLEncoding.EncodeToString(raw) != key.PublicKey {
		return false
	}
	pub, err := x509.ParsePKIXPublicKey(raw)
	if err != nil {
		return false
	}
	if key.Algorithm == "x25519" {
		x, ok := pub.(*ecdh.PublicKey)
		return ok && x.Curve() == ecdh.X25519() && !bytes.Equal(x.Bytes(), make([]byte, 32))
	}
	p, ok := pub.(interface {
		ECDH() (*ecdh.PublicKey, error)
	})
	if !ok || key.Algorithm != "p-256" {
		return false
	}
	x, err := p.ECDH()
	return err == nil && x.Curve() == ecdh.P256()
}
