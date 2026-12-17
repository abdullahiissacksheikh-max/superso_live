package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Exercise URL delivery using both clients against the same live local fixture.
// Keep all process output private, including error diagnostics containing URLs.
func (q *storageQual) protocolClients(a *qualTenant, lease string) {
	dir := os.Getenv("SUPERSO_PROTOCOL_CONSUMERS")
	if dir == "" || q.provider != "local" {
		return
	}
	t := q.t
	bucket := q.bucket(a, "parity", 0)
	status, file := q.upload(a, bucket, "/", "parity.txt", []byte("parity-fixture"))
	if status != http.StatusCreated {
		t.Fatal("protocol fixture upload", status)
	}
	raw, err := json.Marshal(map[string]string{"storage": q.base, "media": q.e.base, "key": a.serverKey, "file": file.String(), "lease": lease})
	if err != nil {
		t.Fatal("protocol fixture encoding")
	}
	defer clear(raw)
	for _, lang := range []string{"js", "flutter"} {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
		var cmd *exec.Cmd
		if lang == "js" {
			cmd = exec.CommandContext(ctx, "node", "protocol_client.mjs")
			cmd.Stdin = bytes.NewReader(raw)
		} else {
			cmd = exec.CommandContext(ctx, "flutter", "test", "--no-pub", "-r", "expanded", "protocol_client.dart")
		}
		cmd.Dir = dir
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "TMPDIR=" + os.TempDir(), "CI=true"}
		if lang == "flutter" {
			cmd.Env = append(cmd.Env, "PROTOCOL_INPUT="+string(raw))
		}
		output, err := cmd.CombinedOutput()
		cancel()
		marker := "PASS protocol-client " + lang
		valid := strings.Contains(string(output), marker)
		clear(output)
		if err != nil || !valid {
			t.Fatalf("protocol consumer %s failed", lang)
		}
		t.Log(marker)
	}
}
