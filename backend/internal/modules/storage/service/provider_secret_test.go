package storageservice

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storageerrors "superso.io/core/internal/modules/storage/errors"
	storagemodel "superso.io/core/internal/modules/storage/model"
	storagerepository "superso.io/core/internal/modules/storage/repository"
)

var storedS3 = map[string]interface{}{"region": "superso-vds", "bucket": "b", "endpoint": "https://s3.example.com",
	"access_key_id": "AK", "secret_access_key": "stored-secret", "use_path_style": true}

func with(base map[string]interface{}, kv ...interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range base {
		out[k] = v
	}
	for i := 0; i < len(kv); i += 2 {
		if kv[i+1] == nil {
			delete(out, kv[i].(string))
		} else {
			out[kv[i].(string)] = kv[i+1]
		}
	}
	return out
}

func TestKeepStoredSecrets(t *testing.T) {
	// Unchanged identity: a blank or absent secret keeps the stored one.
	for _, incoming := range []map[string]interface{}{
		with(storedS3, "secret_access_key", nil, "bucket", "b2", "region", "r2", "use_path_style", false),
		with(storedS3, "secret_access_key", ""),
	} {
		got, err := keepStoredSecrets(storedS3, incoming)
		if err != nil || got["secret_access_key"] != "stored-secret" {
			t.Fatalf("stored secret not kept: %v %v", got, err)
		}
		if got["bucket"] != incoming["bucket"] {
			t.Fatalf("non-secret fields must come from the request: %v", got)
		}
		if v, ok := incoming["secret_access_key"]; ok && v != "" {
			t.Fatal("request map was mutated")
		}
	}

	// Changed endpoint or key ID with a blank secret: refused.
	for name, incoming := range map[string]map[string]interface{}{
		"endpoint changed":   with(storedS3, "secret_access_key", "", "endpoint", "https://attacker.example"),
		"endpoint removed":   with(storedS3, "secret_access_key", nil, "endpoint", nil),
		"key id changed":     with(storedS3, "secret_access_key", nil, "access_key_id", "AK2"),
		"cloudinary account": {"cloud_name": "other", "api_key": "k"},
		"cloudinary key":     {"cloud_name": "c", "api_key": "k2"},
	} {
		stored := storedS3
		if name[:10] == "cloudinary" {
			stored = map[string]interface{}{"cloud_name": "c", "api_key": "k", "api_secret": "cloud-secret"}
		}
		if _, err := keepStoredSecrets(stored, incoming); !errors.Is(err, storageerrors.ErrProviderSecretRequired) {
			t.Fatalf("%s: want ErrProviderSecretRequired, got %v", name, err)
		}
	}

	// A new secret always replaces the stored one, identity changed or not.
	for _, incoming := range []map[string]interface{}{
		with(storedS3, "secret_access_key", "new"),
		with(storedS3, "secret_access_key", "new", "endpoint", "https://other.example", "access_key_id", "AK2"),
	} {
		if got, err := keepStoredSecrets(storedS3, incoming); err != nil || got["secret_access_key"] != "new" {
			t.Fatalf("rotation ignored: %v %v", got, err)
		}
	}

	// Nothing stored: nothing invented, nothing refused.
	if got, err := keepStoredSecrets(map[string]interface{}{}, map[string]interface{}{"bucket": "b"}); err != nil || len(got) != 1 {
		t.Fatalf("unexpected result: %v %v", got, err)
	}
	// The response never carries a secret.
	if resp := providerConfigToResponse(&storagemodel.ProviderConfig{Config: []byte(`{"bucket":"b","secret_access_key":"s","api_secret":"a"}`)}); len(resp.Config) != 1 {
		t.Fatalf("secret returned: %v", resp.Config)
	}
}

// providerRepo implements only the provider-config methods; any other call
// panics through the nil embedded interface.
type providerRepo struct {
	storagerepository.StorageRepository
	stored  *storagemodel.ProviderConfig
	getErr  error
	upserts []*storagemodel.ProviderConfig
}

func (r *providerRepo) GetProviderConfig(context.Context, uuid.UUID, string) (*storagemodel.ProviderConfig, error) {
	if r.getErr != nil {
		return &storagemodel.ProviderConfig{}, r.getErr
	}
	if r.stored == nil {
		return &storagemodel.ProviderConfig{}, sql.ErrNoRows
	}
	return r.stored, nil
}

func (r *providerRepo) UpsertProviderConfig(_ context.Context, pc *storagemodel.ProviderConfig) (*storagemodel.ProviderConfig, error) {
	r.upserts = append(r.upserts, pc)
	return pc, nil
}

func TestUpsertProviderConfigSecretHandling(t *testing.T) {
	ctx, project := context.Background(), uuid.New()
	raw, _ := json.Marshal(storedS3)
	saved := func(r *providerRepo) map[string]interface{} {
		var m map[string]interface{}
		if err := json.Unmarshal(r.upserts[len(r.upserts)-1].Config, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	req := func(cfg map[string]interface{}) storagedto.UpsertProviderConfigRequest {
		return storagedto.UpsertProviderConfigRequest{Provider: "s3", IsEnabled: true, Config: cfg}
	}

	// First save: no row yet, the request is stored as is.
	repo := &providerRepo{}
	svc := &StorageServices{repo: repo}
	if _, err := svc.UpsertProviderConfig(ctx, project, req(storedS3)); err != nil || saved(repo)["secret_access_key"] != "stored-secret" {
		t.Fatalf("first save: %v", err)
	}

	// Re-save of the scrubbed form keeps the secret; the response hides it.
	repo = &providerRepo{stored: &storagemodel.ProviderConfig{Provider: "s3", Config: raw}}
	svc = &StorageServices{repo: repo}
	resp, err := svc.UpsertProviderConfig(ctx, project, req(with(storedS3, "secret_access_key", nil)))
	if err != nil || saved(repo)["secret_access_key"] != "stored-secret" {
		t.Fatalf("re-save: %v", err)
	}
	if _, leaked := resp.Config["secret_access_key"]; leaked {
		t.Fatal("secret returned")
	}

	// Endpoint or key change with a blank secret: refused before any write.
	for _, cfg := range []map[string]interface{}{
		with(storedS3, "secret_access_key", nil, "endpoint", "https://attacker.example"),
		with(storedS3, "secret_access_key", "", "access_key_id", "AK2"),
	} {
		before := len(repo.upserts)
		if _, err := svc.UpsertProviderConfig(ctx, project, req(cfg)); !errors.Is(err, storageerrors.ErrProviderSecretRequired) {
			t.Fatalf("want ErrProviderSecretRequired, got %v", err)
		}
		if len(repo.upserts) != before {
			t.Fatal("refused request was written")
		}
	}

	// A transient lookup error aborts instead of writing the blank secret.
	repo = &providerRepo{getErr: errors.New("connection reset")}
	svc = &StorageServices{repo: repo}
	if _, err := svc.UpsertProviderConfig(ctx, project, req(with(storedS3, "secret_access_key", ""))); err == nil || len(repo.upserts) != 0 {
		t.Fatalf("lookup error must abort without writing: err=%v writes=%d", err, len(repo.upserts))
	}
}
