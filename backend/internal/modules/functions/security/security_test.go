package security

import (
	"bytes"
	"errors"
	"github.com/google/uuid"
	"testing"
)

func TestGrantIntersection(t *testing.T) {
	g := Grant{"database", []string{"database.document.get"}, []string{"database/collections/orders"}, "caller", 2}
	r := "database/collections/orders/documents/one"
	if e := Authorize("database.document.get", r, "user", "caller", 0, []Grant{g}, []Grant{g}); e != nil {
		t.Fatal(e)
	}
	if e := Authorize("database.document.get", r, "", "caller", 0, []Grant{g}); !errors.Is(e, ErrActorRequired) {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		action, resource string
		calls            int
		layers           [][]Grant
	}{{"database.document.get", r, 2, [][]Grant{{g}}}, {"database.document.get", r, 0, [][]Grant{{g}, {}}}, {"database.document.get", "database/collections/orders-foreign/documents/one", 0, [][]Grant{{g}}}, {"storage.file.metadata", r, 0, [][]Grant{{g}}}, {"payment.charge", r, 0, [][]Grant{{g}}}} {
		if e := Authorize(tc.action, tc.resource, "user", "caller", tc.calls, tc.layers...); e == nil {
			t.Fatalf("accepted %+v", tc)
		}
	}
}
func TestResourceAmbiguity(t *testing.T) {
	for _, r := range []string{"database/collections/../documents/x", "database/collections/a/documents/%2fetc", "database/collections/a/documents/%252fetc", "database/collections/a/documents/*", "database/collections/a/documents/a?sql=x", "/database/collections/a/documents/x", "database/collections/a/documents/x\x00"} {
		if _, e := NormalizeResource(r); e == nil {
			t.Fatalf("accepted %q", r)
		}
	}
	for _, r := range []string{"realtime/channels/database:events", "realtime/channels/media.events"} {
		if _, e := ParseAction("realtime.channel.publish", r); e == nil {
			t.Fatal(r)
		}
	}
}
func TestScopes(t *testing.T) {
	for _, p := range [][]string{{"delete"}, {"users:admin", "write"}, {"functions:invoke"}, {"functions:read-execution", "write"}} {
		if ApplicationScope(p, true) {
			t.Fatalf("scope inherited %v", p)
		}
	}
	if !ApplicationScope([]string{"functions:invoke", "write"}, true) || !ApplicationScope([]string{"functions:read-execution", "read"}, false) {
		t.Fatal("explicit scopes denied")
	}
}
func TestVaultBindingAndTamper(t *testing.T) {
	key := make([]byte, 32)
	b := SecretBinding{uuid.New(), "development", uuid.New(), 1, "dedicated-fixture"}
	plain := []byte("synthetic secret only")
	blob, e := SealSecret(key, plain, b)
	if e != nil {
		t.Fatal(e)
	}
	second, e := SealSecret(key, plain, b)
	if e != nil || bytes.Equal(blob, second) {
		t.Fatal("nonce reuse")
	}
	got, e := OpenSecret(key, blob, b)
	if e != nil || !bytes.Equal(got, plain) {
		t.Fatal(e)
	}
	for i := 0; i < 5; i++ {
		wrong := b
		switch i {
		case 0:
			wrong.ProjectID = uuid.New()
		case 1:
			wrong.Environment = "production"
		case 2:
			wrong.SecretID = uuid.New()
		case 3:
			wrong.Version++
		case 4:
			wrong.KeyID = "other"
		}
		if _, e := OpenSecret(key, blob, wrong); e == nil {
			t.Fatal("cross-binding decryption")
		}
	}
	blob[len(blob)-1] ^= 1
	if _, e := OpenSecret(key, blob, b); e == nil {
		t.Fatal("tamper accepted")
	}
	if _, e := SealSecret(key[:16], plain, b); e == nil {
		t.Fatal("short key")
	}
}

func TestSecretValueLimit(t *testing.T) {
	key := make([]byte, 32)
	b := SecretBinding{uuid.New(), "development", uuid.New(), 1, "fixture"}
	if _, e := SealSecret(key, make([]byte, 16<<10), b); e != nil {
		t.Fatal(e)
	}
	if _, e := SealSecret(key, make([]byte, (16<<10)+1), b); e == nil {
		t.Fatal("oversize individual secret accepted")
	}
}
