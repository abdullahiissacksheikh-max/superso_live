package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func TestScopedObservation(t *testing.T) {
	gen := func() ed25519.PrivateKey {
		_, k, e := ed25519.GenerateKey(nil)
		if e != nil {
			t.Fatal(e)
		}
		return k
	}
	pub := func(k ed25519.PrivateKey) ed25519.PublicKey { return k.Public().(ed25519.PublicKey) }
	general, review := gen(), gen()
	c := config{Stage: "staging", Deployment: uuid.New(), Role: "policy", Seed: gen().Seed(), Observer: pub(general), ArtifactObserver: pub(review), Artifacts: &ArtifactPins{"scan", "verify", "manifest", strings.Repeat("a", 64), pub(gen()), pub(gen())}}
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	now := time.Now().Unix()
	check := func(purpose string, key ed25519.PrivateKey, want bool) {
		t.Helper()
		q := sp.Request{Purpose: purpose, Deployment: c.Deployment.String(), Binding: strings.Repeat("b", 64)}
		s := sp.Statement{Purpose: purpose, Deployment: q.Deployment, Binding: q.Binding, Issued: now, Expires: now + 15, Result: json.RawMessage("true")}
		raw, _ := json.Marshal(s)
		env, _ := json.Marshal(sp.Envelope{Statement: s, Signature: ed25519.Sign(key, append([]byte(sp.Domain), raw...))})
		if err := root.WriteFile(purpose+"-"+q.Binding+".json", env, 0400); err != nil {
			t.Fatal(err)
		}
		_, err := c.approved(root, q)
		if (err == nil) != want {
			t.Fatalf("purpose %s expected %t", purpose, want)
		}
		if err := root.Remove(purpose + "-" + q.Binding + ".json"); err != nil {
			t.Fatal(err)
		}
	}
	check("artifact-review", review, true)
	check("artifact-review", general, false)
	check("gateway", review, false)
	check("gateway", general, true)
	for _, other := range []ed25519.PublicKey{pub(general), c.Artifacts.Scanner, c.Artifacts.Verifier, pub(ed25519.NewKeyFromSeed(c.Seed)), bytes.Repeat([]byte{0}, 32)} {
		c.ArtifactObserver = other
		if c.validObserver() {
			t.Fatal("overlap")
		}
	}
	c.ArtifactObserver = nil
	check("artifact-review", general, true)
}
