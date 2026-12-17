// Package httpingress verifies the approved H01 signed raw-body boundary.
// This primitive neither obtains secrets nor admits an event or execution.
package httpingress

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

var ErrInvalid = errors.New("invalid signed event")
var ErrUnauthenticated = errors.New("signed event authentication failed")

const MaxBodyBytes = MaxEventEnvelopeBytes

// Verified is detached authentication metadata only. Durable ingestion must
// recheck current trigger/secret policy and bind event identity AND body digest
// in its own transaction; event identity alone is never replay authority.
type Verified struct {
	TriggerID, EventID uuid.UUID
	SignedAt           time.Time
	BodySHA256         string
}

// Verify requires the CURRENT trigger-bound secret supplied by trusted Core
// custody, plus an authoritative server time. Engineering credentials are never
// an input source. Signature checking precedes JSON/template/event processing.
// Callers must bound HTTP reads before allocating body and reject compression.
func Verify(trigger uuid.UUID, headers http.Header, body, secret []byte, now time.Time) (Verified, error) {
	var out Verified
	if trigger == uuid.Nil || len(body) < 1 || len(body) > MaxBodyBytes || now.IsZero() {
		return out, ErrInvalid
	}
	values := make([]string, 3)
	for i, name := range []string{"X-Superso-Timestamp", "X-Superso-Event-Id", "X-Superso-Signature"} {
		// Header maps from arbitrary trusted adapters may contain differently cased
		// duplicate keys. net/http canonicalization alone is not a uniqueness check.
		count := 0
		for key, vs := range headers {
			if http.CanonicalHeaderKey(key) == name {
				count += len(vs)
				if len(vs) == 1 {
					values[i] = vs[0]
				}
			}
		}
		if count != 1 {
			return out, ErrInvalid
		}
	}
	timestamp, event, signature := values[0], values[1], values[2]
	if len(timestamp) < 1 || len(timestamp) > 19 {
		return out, ErrInvalid
	}
	for _, c := range timestamp {
		if c < '0' || c > '9' {
			return out, ErrInvalid
		}
	}
	seconds, e := strconv.ParseInt(timestamp, 10, 64)
	if e != nil || seconds < 0 {
		return out, ErrInvalid
	}
	id, e := uuid.Parse(event)
	if e != nil || id == uuid.Nil || len(event) != 36 {
		return out, ErrInvalid
	}
	if len(signature) != 64 {
		return out, ErrInvalid
	}
	for _, c := range signature {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return out, ErrInvalid
		}
	}
	supplied, e := hex.DecodeString(signature)
	if e != nil {
		return out, ErrInvalid
	}
	signedAt := time.Unix(seconds, 0).UTC()
	// Compare instants, not truncated Unix seconds:300s+1ns is outside the window.
	if signedAt.Before(now.Add(-300*time.Second)) || signedAt.After(now.Add(300*time.Second)) {
		return out, ErrUnauthenticated
	}
	if len(secret) < 32 || len(secret) > 16<<10 {
		return out, ErrUnauthenticated
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(timestamp))
	mac.Write([]byte{'.'})
	mac.Write([]byte(event))
	mac.Write([]byte{'.'})
	mac.Write(body)
	expected := mac.Sum(nil)
	defer clear(expected)
	if !hmac.Equal(expected, supplied) {
		return out, ErrUnauthenticated
	}
	sum := sha256.Sum256(body)
	return Verified{TriggerID: trigger, EventID: id, SignedAt: signedAt, BodySHA256: hex.EncodeToString(sum[:])}, nil
}
