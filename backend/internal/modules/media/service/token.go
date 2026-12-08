package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/pkg/tokenkeys"
)

// ParticipantTokenTTL is the lifetime of a participant token.
const ParticipantTokenTTL = 24 * time.Hour

// tokenPrefix marks the current (ARCH-14) format: HKDF-derived key and
// explicit typ/aud. legacyTokenPrefix is the pre-ARCH-14 format, accepted
// only under tokenkeys.AcceptLegacy.
const (
	tokenPrefix       = "mpt2."
	legacyTokenPrefix = "mpt1."
)

// ParticipantClaims is the payload of a participant token.
type ParticipantClaims struct {
	ParticipantID uuid.UUID `json:"pid"`
	SessionID     uuid.UUID `json:"sid"`
	ProjectID     uuid.UUID `json:"prj"`
	IssuedAt      int64     `json:"iat"`
	ExpiresAt     int64     `json:"exp"`
	// Type is "media-participant"; Audience is "superso:project:<prj>:media".
	// Both are empty only on legacy mpt1 tokens.
	Type     string `json:"typ,omitempty"`
	Audience string `json:"aud,omitempty"`
}

// TokenSigner signs and verifies participant tokens (HMAC-SHA256). The key is
// derived from the platform secret with HKDF and a Media-specific purpose so a
// participant token can never be confused with (or forged from) any other
// platform token.
type TokenSigner struct {
	key       []byte
	legacyKey []byte
	now       func() time.Time
}

// NewTokenSigner derives the Media participant-token keys from secret.
func NewTokenSigner(secret string) *TokenSigner {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("superso-media-participant-token-v1"))
	return &TokenSigner{key: tokenkeys.MediaParticipantKey(secret), legacyKey: m.Sum(nil), now: time.Now}
}

// Issue creates a token for a participant.
func (t *TokenSigner) Issue(participantID, sessionID, projectID uuid.UUID) (string, time.Time) {
	now := t.now().UTC()
	exp := now.Add(ParticipantTokenTTL)
	body, _ := json.Marshal(ParticipantClaims{
		ParticipantID: participantID, SessionID: sessionID, ProjectID: projectID,
		IssuedAt: now.Unix(), ExpiresAt: exp.Unix(),
		Type: tokenkeys.TypeMediaParticipant, Audience: tokenkeys.MediaAudience(projectID.String()),
	})
	payload := base64.RawURLEncoding.EncodeToString(body)
	return tokenPrefix + payload + "." + sign(t.key, payload), exp
}

// ErrInvalidToken is returned for malformed, forged or expired tokens.
var ErrInvalidToken = errors.New("invalid participant token")

// Verify validates a token and returns its claims.
func (t *TokenSigner) Verify(token string) (*ParticipantClaims, error) {
	var key []byte
	legacy := false
	switch {
	case strings.HasPrefix(token, tokenPrefix):
		key, token = t.key, strings.TrimPrefix(token, tokenPrefix)
	case strings.HasPrefix(token, legacyTokenPrefix) && t.legacyKey != nil:
		key, token, legacy = t.legacyKey, strings.TrimPrefix(token, legacyTokenPrefix), true
	default:
		return nil, ErrInvalidToken
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, ErrInvalidToken
	}
	if !hmac.Equal([]byte(parts[1]), []byte(sign(key, parts[0]))) {
		return nil, ErrInvalidToken
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var c ParticipantClaims
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, ErrInvalidToken
	}
	if c.ParticipantID == uuid.Nil || c.SessionID == uuid.Nil || c.ProjectID == uuid.Nil {
		return nil, ErrInvalidToken
	}
	if legacy {
		if c.Type != "" || c.Audience != "" || c.IssuedAt <= 0 ||
			tokenkeys.AcceptLegacy(time.Unix(c.IssuedAt, 0)) != nil {
			return nil, ErrInvalidToken
		}
	} else if c.Type != tokenkeys.TypeMediaParticipant || c.Audience != tokenkeys.MediaAudience(c.ProjectID.String()) {
		return nil, ErrInvalidToken
	}
	if t.now().UTC().Unix() >= c.ExpiresAt {
		return nil, ErrInvalidToken
	}
	return &c, nil
}

func sign(key []byte, payload string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
