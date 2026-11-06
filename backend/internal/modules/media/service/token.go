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
)

// ParticipantTokenTTL is the lifetime of a participant token.
const ParticipantTokenTTL = 24 * time.Hour

const tokenPrefix = "mpt1."

// ParticipantClaims is the payload of a participant token.
type ParticipantClaims struct {
	ParticipantID uuid.UUID `json:"pid"`
	SessionID     uuid.UUID `json:"sid"`
	ProjectID     uuid.UUID `json:"prj"`
	IssuedAt      int64     `json:"iat"`
	ExpiresAt     int64     `json:"exp"`
}

// TokenSigner signs and verifies participant tokens (HMAC-SHA256). The key is
// derived from the platform secret with a Media-specific label so a participant
// token can never be confused with (or forged from) any other platform JWT.
type TokenSigner struct {
	key []byte
	now func() time.Time
}

// NewTokenSigner derives the Media participant-token key from secret.
func NewTokenSigner(secret string) *TokenSigner {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("superso-media-participant-token-v1"))
	return &TokenSigner{key: m.Sum(nil), now: time.Now}
}

// Issue creates a token for a participant.
func (t *TokenSigner) Issue(participantID, sessionID, projectID uuid.UUID) (string, time.Time) {
	now := t.now().UTC()
	exp := now.Add(ParticipantTokenTTL)
	body, _ := json.Marshal(ParticipantClaims{
		ParticipantID: participantID, SessionID: sessionID, ProjectID: projectID,
		IssuedAt: now.Unix(), ExpiresAt: exp.Unix(),
	})
	payload := base64.RawURLEncoding.EncodeToString(body)
	return tokenPrefix + payload + "." + t.sign(payload), exp
}

// ErrInvalidToken is returned for malformed, forged or expired tokens.
var ErrInvalidToken = errors.New("invalid participant token")

// Verify validates a token and returns its claims.
func (t *TokenSigner) Verify(token string) (*ParticipantClaims, error) {
	if !strings.HasPrefix(token, tokenPrefix) {
		return nil, ErrInvalidToken
	}
	parts := strings.Split(strings.TrimPrefix(token, tokenPrefix), ".")
	if len(parts) != 2 {
		return nil, ErrInvalidToken
	}
	if !hmac.Equal([]byte(parts[1]), []byte(t.sign(parts[0]))) {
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
	if t.now().UTC().Unix() >= c.ExpiresAt {
		return nil, ErrInvalidToken
	}
	return &c, nil
}

func (t *TokenSigner) sign(payload string) string {
	m := hmac.New(sha256.New, t.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
