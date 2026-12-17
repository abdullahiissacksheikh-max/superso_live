//go:build linux || darwin

package workerconfig

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestControlMaterialRejectsUntrustedPinBeforeComposition(t *testing.T) {
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(dir, "control.json"), []byte("{}"), 0400); e != nil {
		t.Fatal(e)
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	calls := 0
	composer := func(ControlConfig, []byte, []byte, []byte, []byte) error { calls++; return nil }
	for _, raw := range []string{"different", "{}"} {
		h := sha256.Sum256([]byte(raw))
		err := UseControlMaterial(context.Background(), root, uint32(os.Geteuid()), "control.json", "development", hex.EncodeToString(h[:]), composer)
		if err != ErrControlConfig || calls != 0 {
			t.Fatal("invalid pin or malformed pinned config reached composer")
		}
	}
}
func TestControlMaterialRejectsUnauthorizedStageAndCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	composer := func(ControlConfig, []byte, []byte, []byte, []byte) error {
		t.Fatal("unexpected composer call")
		return nil
	}
	if UseControlMaterial(ctx, nil, 0, "control.json", "development", "", composer) != ErrControlConfig ||
		UseControlMaterial(context.Background(), nil, 0, "control.json", "production", "", composer) != ErrControlConfig {
		t.Fatal("expected refusal")
	}
}

func TestControlMaterialBorrowsAndClearsExactRoleFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	raw := controlConfigFixture()
	cfg, err := DecodeControlConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	data := map[string][]byte{
		"control.json":                             raw,
		cfg.TLS.ServerCertificateFile:              []byte("synthetic leaf"),
		cfg.TLS.ServerPrivateKeyFile:               []byte("synthetic signer"),
		cfg.TLS.WorkerClientCAFile:                 []byte("synthetic roots"),
		cfg.LeaseReplay.DedicatedKeyCredentialFile: []byte("01234567890123456789012345678901"),
	}
	for name, body := range data {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0400); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	h := sha256.Sum256(raw)
	var observed [][]byte
	err = UseControlMaterial(context.Background(), root, uint32(os.Geteuid()), "control.json", cfg.DeploymentStage, hex.EncodeToString(h[:]),
		func(plan ControlConfig, cert, key, ca, replay []byte) error {
			if plan.DeploymentStage != cfg.DeploymentStage ||
				string(cert) != "synthetic leaf" || string(key) != "synthetic signer" || string(ca) != "synthetic roots" || len(replay) != 32 {
				t.Fatal("wrong protected material")
			}
			observed = [][]byte{cert, key, ca, replay}
			return nil
		})
	if err != nil || len(observed) != 4 {
		t.Fatal("expected one successful borrow", err)
	}
	for _, buffer := range observed {
		for _, b := range buffer {
			if b != 0 {
				t.Fatal("borrowed material not cleared")
			}
		}
	}
}
