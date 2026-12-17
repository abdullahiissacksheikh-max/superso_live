package logpolicy

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/security"
)

type fixtureKeys struct {
	key    []byte
	calls  int
	revoke bool
}

func (k *fixtureKeys) Retained(context.Context, string) ([]byte, error) {
	k.calls++
	if k.revoke && k.calls > 1 {
		return nil, errors.New("synthetic revoked key")
	}
	return bytes.Clone(k.key), nil
}
func TestCompatibleManagementSecretUnwrapAndRevocation(t *testing.T) {
	for _, mode := range []string{"valid", "wrong-version", "wrong-project", "ciphertext", "wrapped-key", "key-revocation", "missing-key"} {
		t.Run(mode, func(t *testing.T) {
			key := bytes.Repeat([]byte{17}, 32)
			custody, e := management.NewDedicatedKeys("fixture-retained", key, bytes.Repeat([]byte{18}, 32))
			if e != nil {
				t.Fatal(e)
			}
			b := security.SecretBinding{ProjectID: uuid.New(), Environment: "development", SecretID: uuid.New(), Version: 3, KeyID: "fixture-retained"}
			cipher, wrapped, nonce, e := custody.Seal(context.Background(), b, []byte("synthetic secret value"))
			if e != nil {
				t.Fatal(e)
			}
			keys := &fixtureKeys{key: key}
			s := &Store{Keys: keys}
			switch mode {
			case "wrong-version":
				b.Version++
			case "wrong-project":
				b.ProjectID = uuid.New()
			case "ciphertext":
				cipher[0] ^= 1
			case "wrapped-key":
				wrapped[len(wrapped)-1] ^= 1
			case "key-revocation":
				keys.revoke = true
			case "missing-key":
				keys.key = nil
			}
			plain, e := s.open(context.Background(), b, cipher, wrapped, nonce)
			defer clear(plain)
			if mode == "valid" {
				if e != nil || string(plain) != "synthetic secret value" || keys.calls != 2 {
					t.Fatal("compatible unwrap failed", e)
				}
			} else if e == nil || len(plain) != 0 {
				t.Fatal("unavailable/tampered secret accepted")
			}
		})
	}
}
func TestLiteralBoundaryValidationAndRemoval(t *testing.T) {
	m, e := newMatcher([][]byte{[]byte("PASSWORD"), []byte("秘密")})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Destroy()
	for _, raw := range []string{"safe PASSWORD value", "prefix PASS", "WORD suffix", "秘", "密"} {
		if m.Validate([]byte(raw)) == nil {
			t.Fatal("raw or boundary literal accepted")
		}
	}
	raw := []byte("safe PASSWORD and 秘密 data\n")
	out, n, e := m.Prefix(raw, true)
	defer clear(out)
	if e != nil || n != len(raw) || string(out) != "safe  and  data\n" || m.Validate(out) != nil {
		t.Fatal("literal removal/rescan failed", e)
	}
	m.Destroy()
	if m.Validate([]byte("safe")) == nil {
		t.Fatal("destroyed patterns accepted")
	}
}
func TestLiteralLimitsInvalidUTF8AndBoundedLookahead(t *testing.T) {
	for _, patterns := range [][][]byte{{{}}, {[]byte{255}}, {[]byte(strings.Repeat("a", 16385))}, make([][]byte, 71)} {
		if m, e := newMatcher(patterns); e == nil {
			m.Destroy()
			t.Fatal("invalid pattern limits accepted")
		}
	}
	m, e := newMatcher([][]byte{[]byte("secret")})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Destroy()
	if _, _, e = m.Prefix([]byte{255}, true); e == nil {
		t.Fatal("invalid UTF8 accepted")
	}
	out, n, e := m.Prefix([]byte("ok🙂"), false)
	defer clear(out)
	if e != nil || n != 1 {
		t.Fatal("lookahead not bounded/conservative", n, e)
	}
}
