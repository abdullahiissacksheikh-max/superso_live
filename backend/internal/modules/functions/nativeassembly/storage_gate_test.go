package nativeassembly

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"testing"
)

func TestDisabledMetadata(t *testing.T) {
	t.Setenv("SUPERSO_STORAGE_ENABLED", "false")
	db := new(sql.DB)
	c := Config{DB: db}
	if applyStorageGate(&c) != nil || c.Storage.MetadataDatabase() != db {
		t.Fatal("missing deny binding")
	}
	ctx := context.Background()
	if v, e := c.Storage.GetFileMetadata(ctx, uuid.New(), uuid.New(), 1); v != nil || e == nil {
		t.Fatal("read")
	}
	if c.Storage.CheckFileMetadataAccess(ctx, nil, uuid.New(), uuid.New(), 1) == nil {
		t.Fatal("check")
	}
	t.Setenv("SUPERSO_STORAGE_ENABLED", "maybe")
	if applyStorageGate(&c) == nil {
		t.Fatal("invalid toggle")
	}
}
