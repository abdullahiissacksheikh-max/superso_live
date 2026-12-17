package httpingress

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// Expected HMAC/digest calculated independently with Python's stdlib. Raw event
// text is signed even when UUID parsing yields the same normalized identity.
func TestH01RecoveryRawUUIDTextAndBinaryBodyAreSignedExactly(t *testing.T) {
	id, h, _, key, now := vector()
	body := []byte{0, 255, '.', 'x', '\n'}
	before := bytes.Clone(body)
	originalKey := bytes.Clone(key)
	h.Set("X-Superso-Event-Id", strings.ToUpper(h.Get("X-Superso-Event-Id")))
	h.Set("X-Superso-Signature", "9cecacec10a39274c15cfc6a28bfe8cf88f17034f1d178dbef9e6c684da1c563")
	out, e := Verify(id, h, body, key, now)
	if e != nil || out.BodySHA256 != "1dbd772f4182e4a62c12b8f16d8e80cbe4e06fecc579b59a6524fd648f01ad49" {
		t.Fatal("raw binary vector failed", e)
	}
	if !bytes.Equal(body, before) || !bytes.Equal(key, originalKey) {
		t.Fatal("verification mutated caller buffers")
	}
	h.Set("X-Superso-Event-Id", strings.ToLower(h.Get("X-Superso-Event-Id")))
	if out, e = Verify(id, h, body, key, now); !errors.Is(e, ErrUnauthenticated) || out != (Verified{}) {
		t.Fatal("normalized UUID text bypassed raw signature binding", e)
	}
}

func TestH01RecoveryEmptyAndOversizedKeyFailWithoutMetadata(t *testing.T) {
	id, h, body, _, now := vector()
	for _, key := range [][]byte{nil, bytes.Repeat([]byte{1}, (16<<10)+1)} {
		if out, e := Verify(id, h, body, key, now); !errors.Is(e, ErrUnauthenticated) || out != (Verified{}) {
			t.Fatal("invalid key returned authentication metadata", e)
		}
	}
}
