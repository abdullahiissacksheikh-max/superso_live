package httpingress

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/google/uuid"
	"net/http"
	"strings"
	"testing"
	"time"
)

func vector() (uuid.UUID, http.Header, []byte, []byte, time.Time) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	return uuid.MustParse("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"), http.Header{"X-Superso-Timestamp": {"1800000000"}, "X-Superso-Event-Id": {"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"}, "X-Superso-Signature": {"c25c72e1cc19f7971414a74859af57b0395884802b2cfc8e2d84d83ef1a846d9"}}, []byte(`{"event_type":"database.document.created","data":{"hello":"Ada"}}`), key, time.Unix(1800000000, 0).UTC()
}
func TestH01IndependentKnownVectorAndClockBoundary(t *testing.T) {
	// Expected HMAC/digest generated independently with Python stdlib, not Verify.
	for _, delta := range []time.Duration{0, -300 * time.Second, 300 * time.Second, -300*time.Second - time.Nanosecond, 300*time.Second + time.Nanosecond} {
		t.Run(delta.String(), func(t *testing.T) {
			id, h, b, key, now := vector()
			v, e := Verify(id, h, b, key, now.Add(delta))
			valid := delta >= -300*time.Second && delta <= 300*time.Second
			if valid {
				if e != nil || v.TriggerID != id || v.BodySHA256 != "3570d2d233d21a15ec46c3bea4a68144451a8307782b81821916e074b87c153e" || v.EventID.String() != h.Get("X-Superso-Event-Id") {
					t.Fatalf("known vector: %+v %v", v, e)
				}
			} else if !errors.Is(e, ErrUnauthenticated) || v != (Verified{}) {
				t.Fatal("outside clock window accepted")
			}
		})
	}
}
func TestH01InvalidHeadersAndExactBody(t *testing.T) {
	cases := []struct {
		name   string
		change func(*uuid.UUID, http.Header, *[]byte, *[]byte, *time.Time)
		want   error
	}{
		{"wrong-key", func(_ *uuid.UUID, _ http.Header, _ *[]byte, k *[]byte, _ *time.Time) { (*k)[0] ^= 1 }, ErrUnauthenticated},
		{"short-key", func(_ *uuid.UUID, _ http.Header, _ *[]byte, k *[]byte, _ *time.Time) { *k = (*k)[:31] }, ErrUnauthenticated},
		{"body-newline", func(_ *uuid.UUID, _ http.Header, b *[]byte, _ *[]byte, _ *time.Time) { *b = append(*b, '\n') }, ErrUnauthenticated},
		{"body-space", func(_ *uuid.UUID, _ http.Header, b *[]byte, _ *[]byte, _ *time.Time) {
			*b = bytes.ReplaceAll(*b, []byte(`"Ada"`), []byte(` "Ada"`))
		}, ErrUnauthenticated},
		{"event-changed", func(_ *uuid.UUID, h http.Header, _ *[]byte, _ *[]byte, _ *time.Time) {
			h.Set("X-Superso-Event-Id", uuid.NewString())
		}, ErrUnauthenticated},
		{"duplicate", func(_ *uuid.UUID, h http.Header, _ *[]byte, _ *[]byte, _ *time.Time) {
			h.Add("X-Superso-Timestamp", h.Get("X-Superso-Timestamp"))
		}, ErrInvalid},
		{"mixed-case-duplicate", func(_ *uuid.UUID, h http.Header, _ *[]byte, _ *[]byte, _ *time.Time) {
			h["x-superso-signature"] = h["X-Superso-Signature"]
		}, ErrInvalid},
		{"timestamp-whitespace", func(_ *uuid.UUID, h http.Header, _ *[]byte, _ *[]byte, _ *time.Time) {
			h.Set("X-Superso-Timestamp", " 1800000000")
		}, ErrInvalid},
		{"timestamp-negative", func(_ *uuid.UUID, h http.Header, _ *[]byte, _ *[]byte, _ *time.Time) {
			h.Set("X-Superso-Timestamp", "-1")
		}, ErrInvalid},
		{"timestamp-overflow", func(_ *uuid.UUID, h http.Header, _ *[]byte, _ *[]byte, _ *time.Time) {
			h.Set("X-Superso-Timestamp", "9999999999999999999")
		}, ErrInvalid},
		{"signature-upper", func(_ *uuid.UUID, h http.Header, _ *[]byte, _ *[]byte, _ *time.Time) {
			h.Set("X-Superso-Signature", strings.ToUpper(h.Get("X-Superso-Signature")))
		}, ErrInvalid},
		{"signature-short", func(_ *uuid.UUID, h http.Header, _ *[]byte, _ *[]byte, _ *time.Time) {
			h.Set("X-Superso-Signature", strings.Repeat("0", 63))
		}, ErrInvalid},
		{"signature-wrong", func(_ *uuid.UUID, h http.Header, _ *[]byte, _ *[]byte, _ *time.Time) {
			h.Set("X-Superso-Signature", strings.Repeat("0", 64))
		}, ErrUnauthenticated},
		{"nil-trigger", func(id *uuid.UUID, _ http.Header, _ *[]byte, _ *[]byte, _ *time.Time) { *id = uuid.Nil }, ErrInvalid},
		{"zero-time", func(_ *uuid.UUID, _ http.Header, _ *[]byte, _ *[]byte, now *time.Time) { *now = time.Time{} }, ErrInvalid},
		{"body-too-large", func(_ *uuid.UUID, _ http.Header, b *[]byte, _ *[]byte, _ *time.Time) {
			*b = make([]byte, MaxBodyBytes+1)
		}, ErrInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			id, h, b, key, now := vector()
			c.change(&id, h, &b, &key, &now)
			v, e := Verify(id, h, b, key, now)
			if !errors.Is(e, c.want) || v != (Verified{}) {
				t.Fatalf("accepted invalid input: %v", e)
			}
		})
	}
}
func TestH01LargestBodyAndDetachedMetadata(t *testing.T) {
	id, h, _, key, now := vector()
	b := bytes.Repeat([]byte(" "), MaxBodyBytes)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(h.Get("X-Superso-Timestamp") + "." + h.Get("X-Superso-Event-Id") + "."))
	mac.Write(b)
	h.Set("X-Superso-Signature", hex.EncodeToString(mac.Sum(nil)))
	v, e := Verify(id, h, b, key, now)
	if e != nil {
		t.Fatal(e)
	}
	old := v
	clear(b)
	clear(key)
	h.Set("X-Superso-Event-Id", uuid.NewString())
	if v != old {
		t.Fatal("metadata aliases caller memory")
	}
	// Authentication intentionally does not validate SignedEvent JSON. The public
	// ingestion boundary must reject malformed/schema-invalid payloads separately.
}
