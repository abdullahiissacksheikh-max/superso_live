package service

import (
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // SHA-1 required by TURN REST API
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestExpiringTURNCredentials(t *testing.T) {
	secret := "test-hmac-secret"
	identifier := "participant-abc"
	ttl := time.Hour

	user, cred := expiringTURNCredentials(secret, identifier, ttl)

	// Username is "{expiry_unix}:{identifier}"
	parts := strings.SplitN(user, ":", 2)
	if len(parts) != 2 {
		t.Fatalf("username format invalid, expected '<epoch>:<id>', got %q", user)
	}
	expiry, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		t.Fatalf("username epoch not parseable: %v", err)
	}
	if parts[1] != identifier {
		t.Errorf("username identifier mismatch: got %q, want %q", parts[1], identifier)
	}
	now := time.Now().Unix()
	if expiry < now+int64(ttl.Seconds())-5 || expiry > now+int64(ttl.Seconds())+5 {
		t.Errorf("expiry %d outside expected window [%d, %d]", expiry, now+int64(ttl.Seconds())-5, now+int64(ttl.Seconds())+5)
	}

	// Credential is Base64(HMAC-SHA1(secret, username))
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(user))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if cred != expected {
		t.Errorf("credential mismatch: got %q, want %q", cred, expected)
	}

	// Two calls produce different usernames (different timestamps).
	user2, _ := expiringTURNCredentials(secret, identifier, ttl)
	// They may match if called in the same second, so only check format.
	if !strings.Contains(user2, ":") {
		t.Errorf("second call username format invalid: %q", user2)
	}

	// Credentials are non-empty.
	if cred == "" {
		t.Error("credential is empty")
	}
	_ = fmt.Sprintf("user=%s cred=%s", user, cred) // suppress unused var
}

func TestExpiringTURNCredentialsDifferentSecrets(t *testing.T) {
	user, c1 := expiringTURNCredentials("secret-a", "id", time.Hour)
	_, c2 := expiringTURNCredentials("secret-b", "id", time.Hour)
	if c1 == c2 {
		t.Errorf("different secrets produced same credential for username %q", user)
	}
}
