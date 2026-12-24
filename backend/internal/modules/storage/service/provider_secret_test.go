package storageservice

import (
	"testing"

	storagemodel "superso.io/core/internal/modules/storage/model"
)

func TestKeepStoredSecrets(t *testing.T) {
	stored := map[string]interface{}{"bucket": "old", "access_key_id": "AK", "secret_access_key": "stored-secret", "api_secret": "cloud-secret"}

	// A form re-saved after loading omits or blanks the scrubbed secrets.
	for _, incoming := range []map[string]interface{}{
		{"bucket": "b", "access_key_id": "AK2"},
		{"bucket": "b", "access_key_id": "AK2", "secret_access_key": "", "api_secret": ""},
	} {
		got := keepStoredSecrets(stored, incoming)
		if got["secret_access_key"] != "stored-secret" || got["api_secret"] != "cloud-secret" {
			t.Fatalf("stored secret dropped: %v", got)
		}
		if got["bucket"] != "b" || got["access_key_id"] != "AK2" {
			t.Fatalf("non-secret fields must come from the request: %v", got)
		}
		if _, ok := incoming["secret_access_key"]; ok && incoming["secret_access_key"] != "" {
			t.Fatal("request map was mutated")
		}
	}

	// Rotation: a non-empty incoming secret replaces the stored one.
	if got := keepStoredSecrets(stored, map[string]interface{}{"secret_access_key": "new"}); got["secret_access_key"] != "new" {
		t.Fatalf("rotation ignored: %v", got)
	}
	// Nothing stored: nothing invented.
	if got := keepStoredSecrets(map[string]interface{}{}, map[string]interface{}{"bucket": "b"}); len(got) != 1 {
		t.Fatalf("unexpected fields added: %v", got)
	}
	// The response never carries a secret.
	if resp := providerConfigToResponse(&storagemodel.ProviderConfig{Config: []byte(`{"bucket":"b","secret_access_key":"s","api_secret":"a"}`)}); len(resp.Config) != 1 {
		t.Fatalf("secret returned: %v", resp.Config)
	}
}
