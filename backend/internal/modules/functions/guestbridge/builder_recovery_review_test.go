package guestbridge

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"
)

func TestBuilderRecoveryTrustAndOriginalBytesAreIndependent(t *testing.T) {
	for _, mode := range []string{"valid-outer-whitespace", "rewritten-payload", "future-boot", "expired-boot", "foreign-key-same-id"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := buildFixture(t)
			signed := f.s
			boot := f.profile
			now := time.Now()
			switch mode {
			case "future-boot":
				boot.NotBefore = now.Add(time.Second)
			case "expired-boot":
				boot.ExpiresAt = now
			case "foreign-key-same-id":
				boot.AssignmentKeys = map[string][]byte{signed.KeyID: ed25519.NewKeyFromSeed(bytes.Repeat([]byte{91}, 32)).Public().(ed25519.PublicKey)}
			}
			raw, e := json.Marshal(signed)
			if e != nil {
				t.Fatal(e)
			}
			// Mutate inside the actual transmitted payload object after Marshal;
			// Marshal compacts RawMessage whitespace and would undo a fixture change.
			if mode == "rewritten-payload" {
				raw = bytes.Replace(raw, []byte(`"payload":{`), []byte("\"payload\":{\n "), 1)
			}
			if mode == "valid-outer-whitespace" {
				raw = append(append([]byte(" \n"), raw...), '\n')
			}
			original, request := bytes.Clone(raw), bytes.Clone(f.a.Request)
			_, e = VerifyBuilderAssignment(raw, f.a.Request, boot, now)
			if (mode == "valid-outer-whitespace") != (e == nil) {
				t.Fatal("unexpected signed assignment trust result", e)
			}
			if !bytes.Equal(raw, original) || !bytes.Equal(f.a.Request, request) {
				t.Fatal("verification mutated original signed/request bytes")
			}
		})
	}
}
