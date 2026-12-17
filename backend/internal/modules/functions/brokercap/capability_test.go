package brokercap

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type keyPolicy struct {
	deny        bool
	calls       int
	revokeAfter int
}

func (p *keyPolicy) Allow(context.Context, string, string) error {
	p.calls++
	if p.deny || p.revokeAfter > 0 && p.calls >= p.revokeAfter {
		return ErrUnavailable
	}
	return nil
}
func fixtureClaims(now time.Time) Claims {
	return Claims{Version: Version, KeyID: "fixture", Issuer: "fixture-issuer", Audience: Audience, TokenID: uuid.New(), IssuedAt: now, ExpiresAt: now.Add(30 * time.Second), WorkerID: uuid.New(), Pool: "execution", CertificateFingerprint: strings.Repeat("a", 64), ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), DeploymentID: uuid.New(), ConfigurationID: uuid.New(), ConfigurationRevision: 1, ExecutionID: uuid.New(), AttemptID: uuid.New(), JobID: uuid.New(), LeaseID: uuid.New(), Generation: 1, RuntimeID: uuid.New(), VersionID: uuid.New(), ArtifactID: uuid.New(), ActorType: "owner", ConfigurationSHA256: strings.Repeat("b", 64), GrantsSHA256: strings.Repeat("c", 64), PolicySHA256: strings.Repeat("d", 64), MaxCalls: 100, MaxOutstanding: 8, MaxRequestBytes: 64 << 10, MaxResponseBytes: 256 << 10}
}
func codec(t *testing.T) (*Ed25519, *keyPolicy, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	policy := &keyPolicy{}
	c, err := NewEd25519(Options{ActiveKeyID: "fixture", Issuer: "fixture-issuer", AllowedIssuers: []string{"fixture-issuer"}, PrivateKeys: map[string]ed25519.PrivateKey{"fixture": priv}, PublicKeys: map[string]ed25519.PublicKey{"fixture": pub}, Policy: policy})
	if err != nil {
		t.Fatal(err)
	}
	return c, policy, priv
}
func TestDedicatedCapabilityExactClaimsAndCurrentKeyPolicy(t *testing.T) {
	s, policy, _ := codec(t)
	now := time.Now().UTC()
	claims := fixtureClaims(now)
	raw, err := s.Issue(context.Background(), claims, now)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := s.Verify(context.Background(), raw, now)
	if err != nil || actual != claims {
		t.Fatal("strict capability roundtrip")
	}
	if strings.HasPrefix(raw, "eyJ") || strings.Contains(raw, "lease_token") {
		t.Fatal("JWT/raw proof capability")
	}
	policy.deny = true
	if _, err = s.Verify(context.Background(), raw, now); err == nil {
		t.Fatal("revoked current key verified")
	}
}
func TestCapabilityRejectsInvalidBoundsIdentityAndCanonicalTokens(t *testing.T) {
	for _, mode := range []string{"expired", "long-ttl", "future", "build", "zero-id", "wrong-audience", "bad-mode-subject", "calls", "outstanding", "size", "unknown-field", "duplicate", "tampered", "jwt"} {
		t.Run(mode, func(t *testing.T) {
			s, _, priv := codec(t)
			now := time.Now().UTC()
			c := fixtureClaims(now)
			raw, err := s.Issue(context.Background(), c, now)
			if err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "expired":
				c.ExpiresAt = now
			case "long-ttl":
				c.ExpiresAt = now.Add(61 * time.Second)
			case "future":
				c.IssuedAt = now.Add(time.Second)
			case "build":
				c.Pool = "build"
			case "zero-id":
				c.LeaseID = uuid.Nil
			case "wrong-audience":
				c.Audience = "ordinary-jwt"
			case "bad-mode-subject":
				c.SubjectID = uuid.NewString()
			case "calls":
				c.MaxCalls = 101
			case "outstanding":
				c.MaxOutstanding = 9
			case "size":
				c.MaxResponseBytes = (256 << 10) + 1
			case "jwt":
				raw = "eyJhbGciOiJub25lIn0.e30."
			}
			if mode != "tampered" && mode != "jwt" {
				b, _ := json.Marshal(c)
				if mode == "unknown-field" {
					b = append(b[:len(b)-1], []byte(`,"extra":true}`)...)
				}
				if mode == "duplicate" {
					b = append(b[:len(b)-1], []byte(`,"generation":1}`)...)
				}
				sig := ed25519.Sign(priv, domain(b))
				raw = "sfc1." + base64.RawURLEncoding.EncodeToString(b) + "." + base64.RawURLEncoding.EncodeToString(sig)
			} else if mode == "tampered" {
				// A fixed replacement suffix can already be present in the signature.
				if got, verifyErr := s.Verify(context.Background(), raw, now); verifyErr != nil || got != c {
					t.Fatal("original signed fixture did not verify")
				}
				start := strings.LastIndexByte(raw, '.') + 1
				sig, decodeErr := base64.RawURLEncoding.Strict().DecodeString(raw[start:])
				if start == 0 || decodeErr != nil || len(sig) != ed25519.SignatureSize {
					t.Fatal("malformed fixture signature")
				}
				sig[len(sig)-1] ^= 1
				changed := raw[:start] + base64.RawURLEncoding.EncodeToString(sig)
				if changed == raw {
					t.Fatal("signature mutation had no effect")
				}
				raw = changed
			}
			if _, err = s.Verify(context.Background(), raw, now); err == nil {
				t.Fatal("invalid capability accepted", mode)
			}
		})
	}
}
