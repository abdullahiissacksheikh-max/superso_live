package main

import (
	"context"
	"github.com/google/uuid"
	"os"
	"superso.io/core/internal/config"
	"testing"
)

func TestStorageGate(t *testing.T) {
	const k = "SUPERSO_STORAGE_ENABLED"
	t.Setenv(k, "")
	if err := os.Unsetenv(k); err != nil {
		t.Fatal(err)
	}
	for _, stage := range []string{"production", "staging", "development", "test", "unknown"} {
		v, e := config.StorageEnabled(stage)
		if e != nil || v != (stage == "development" || stage == "staging" || stage == "test") {
			t.Fatal(stage)
		}
		for _, value := range []string{"true", "false", "1", "TRUE", " true", ""} {
			t.Setenv(k, value)
			v, e = config.StorageEnabled(stage)
			if v != (value == "true") || (e == nil) != (value == "true" || value == "false") {
				t.Fatal(stage, value)
			}
		}
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
	if requireEmptyStorage(context.Background(), nil, uuid.New()) == nil {
		t.Fatal("cleanup allowed without DB")
	}
}
