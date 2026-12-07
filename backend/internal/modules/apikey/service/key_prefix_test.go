package service

import (
	"strings"
	"testing"

	projectModel "superso.io/core/internal/modules/project/model"
)

func TestNewKeysUseSupersoPrefix(t *testing.T) {
	for env, want := range map[projectModel.ProjectEnvironment]string{
		projectModel.EnvironmentDevelopment: "superso_dev_",
		projectModel.EnvironmentProduction:  "superso_live_",
	} {
		prefix := keyPrefix(env)
		plain, hash, err := generateKey(prefix)
		if err != nil || prefix != want || !strings.HasPrefix(plain, want) || len(plain) != len(want)+48 || hash != hashKey(plain) || len(prefix) > 20 {
			t.Fatalf("%s: unexpected key shape (prefix %q, err %v)", env, prefix, err)
		}
		if strings.Contains(prefix, "test") {
			t.Fatal("prefix must not contain test")
		}
	}
	// Authentication is by hash, so an earlier key is unaffected by the rename.
	if hashKey("sp_test_example") == hashKey("superso_dev_example") {
		t.Fatal("hash must cover the whole key")
	}
}
