package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

// A key issued with the earlier sp_ prefix must keep working, and revocation
// must still apply to it.
func TestEarlierPrefixKeysStillAuthenticate(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	k := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}, "expires_in": "never"})
	if !strings.HasPrefix(k.Plain, "superso_") {
		t.Fatal("new key does not use the superso_ prefix")
	}
	legacy := "sp_test_" + strings.Repeat("a", 48)
	sum := sha256.Sum256([]byte(legacy))
	// Remove any stale row left by a previous run so the hash is free to use.
	exec(t, e, `DELETE FROM api_keys WHERE key_hash=$1 AND id != $2`, hex.EncodeToString(sum[:]), k.ID)
	exec(t, e, `UPDATE api_keys SET key_hash=$1, key_prefix='sp_test_', encrypted_secret=NULL WHERE id=$2`, hex.EncodeToString(sum[:]), k.ID)
	if status, code := probe(t, e, e.base, "read", legacy, nil); status != 200 {
		t.Fatalf("earlier key rejected: %d %s", status, code)
	}
	exec(t, e, `UPDATE api_keys SET is_active=FALSE WHERE id=$1`, k.ID)
	if status, _ := probe(t, e, e.base, "read", legacy, nil); status == 200 {
		t.Fatal("disabled earlier key still accepted")
	}
}
