package guestbridge

import (
	"crypto/ed25519"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPoolProfileSharedImage(t *testing.T) {
	pub, priv, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	sign := func(role string) []byte {
		p := BootProfile{Kind: role, Schema: "superso.functions.guest-boot-profile/1", KeyID: "boot", RuntimeKey: "node", AdapterSHA256: strings.Repeat("a", 64), AssignmentKeys: map[string][]byte{"assignment": pub}, NotBefore: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)}
		if role == "build" {
			p.BuilderSHA256 = strings.Repeat("b", 64)
		}
		b, e := json.Marshal(p)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := json.Marshal(SignedBootProfile{Payload: b, Signature: ed25519.Sign(priv, append([]byte(bootDomain), b...))})
		if e != nil {
			t.Fatal(e)
		}
		return raw
	}
	const normal = "/superso/boot-profile.json"
	const ready = "/superso/boot-profile.readiness.json"
	files := map[string][]byte{normal: sign("execution"), ready: sign("readiness")}
	check := func(line, want string) {
		t.Helper()
		p, err := poolProfile([]byte(line), pub, now, func(path string, max int64) ([]byte, error) {
			if max != 24<<10 {
				t.Fatal("invalid bound")
			}
			b, ok := files[path]
			if !ok {
				return nil, ErrUnavailable
			}
			return b, nil
		})
		if (err == nil) != (want != "") || p.Kind != want {
			t.Fatalf("%q: %q %v", line, p.Kind, err)
		}
	}
	check("ro superso.pool=execution console=ttyS0", "execution")
	check("superso.pool=readiness\n", "readiness")
	for _, line := range []string{"", "superso.pool=build", "superso.pool=other", "superso.pool=execution superso.pool=execution", "superso.pool= superso.pool=execution", "superso.pool=readiness superso.pool=execution", "superso.pool=../execution"} {
		check(line, "")
	}
	files[ready] = files[normal]
	check("superso.pool=readiness", "")
	delete(files, ready)
	check("superso.pool=readiness", "")
	files[normal] = sign("build")
	check("superso.pool=build", "build")
	check("superso.pool=execution", "")
	files[normal][len(files[normal])/2] ^= 1
	check("superso.pool=build", "")
}
