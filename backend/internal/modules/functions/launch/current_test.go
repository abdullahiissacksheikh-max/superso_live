package launch

import (
	"crypto/ed25519"
	"crypto/rand"
	"github.com/google/uuid"
	"testing"
)

func TestConfirmationBoundToWorkerLeaseAndFreshChallenge(t *testing.T) {
	pub, k, _ := ed25519.GenerateKey(nil)
	keys := map[string]ed25519.PublicKey{"k": pub}
	j, l := uuid.New(), uuid.New()
	nonce := make([]byte, 32)
	rand.Read(nonce)
	c := Confirmation{"k", ed25519.Sign(k, confirmation(j, l, 1, 3, "cert", nonce))}
	if !c.Valid(keys, j, l, 1, 3, "cert", nonce) || c.Valid(keys, j, l, 1, 4, "cert", nonce) || c.Valid(keys, j, l, 1, 3, "other", nonce) || c.Valid(keys, j, uuid.New(), 1, 3, "cert", nonce) || c.Valid(keys, j, l, 2, 3, "cert", nonce) {
		t.Fatal("confirmation scope")
	}
	nonce[0] ^= 1
	if c.Valid(keys, j, l, 1, 3, "cert", nonce) {
		t.Fatal("reused challenge")
	}
}
