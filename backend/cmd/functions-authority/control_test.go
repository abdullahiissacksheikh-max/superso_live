package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func syntheticControl() ControlInput {
	now := time.Now().Unix()
	return ControlInput{Deployment: uuid.New(), Subject: sp.ControlScope{Stage: "staging", Database: "superso_staging", Role: "superso_stage_local", Server: "127.0.0.1", Port: 5432, ConfigSHA256: strings.Repeat("ab", 32)}, Issued: now, Expires: now + 120}
}

func TestStageControlScope(t *testing.T) {
	for _, change := range []func(*ControlInput){
		func(c *ControlInput) { c.Subject.Stage = "production" },
		func(c *ControlInput) { c.Subject.Database = "superso_production" },
		func(c *ControlInput) { c.Subject.Role = "superso_staging_ddl" },
		func(c *ControlInput) { c.Subject.Role = "superso_live" },
		func(c *ControlInput) { c.Subject.Server = "localhost" },
		func(c *ControlInput) { c.Subject.Port = 6432 },
		func(c *ControlInput) { c.Deployment = uuid.Nil },
		func(c *ControlInput) { c.Issued += 60 },
		func(c *ControlInput) { c.Expires = c.Issued },
		func(c *ControlInput) { c.Expires = c.Issued + 301 },
		func(c *ControlInput) { c.Subject.ConfigSHA256 = strings.Repeat("AB", 32) },
		func(c *ControlInput) { c.Subject.ConfigSHA256 = strings.Repeat("0", 64) },
	} {
		in := syntheticControl()
		change(&in)
		raw, _ := json.Marshal(in)
		if _, e := prepare(bytes.NewReader(raw), "control"); e == nil {
			t.Fatal("accepted scope outside reviewed stage")
		}
	}
}

// Ephemeral keys and synthetic public metadata only. No database connection,
// registered issuer, VM, approved host or installation is used in this test.
func TestStageControlCLI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	dir, e := os.MkdirTemp("/tmp", "sfnctl-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "authority")
	build := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-o", bin, ".")
	build.Env = []string{"HOME=" + os.Getenv("HOME"), "PATH=" + os.Getenv("PATH"), "GOPROXY=off", "GOENV=off", "TMPDIR=/tmp"}
	if build.Run() != nil {
		t.Fatal("build")
	}
	encode := func(v any) []byte {
		out, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	hash := func(v []byte) string { d := sha256.Sum256(v); return hex.EncodeToString(d[:]) }
	cli := func(accept bool, raw []byte, args ...string) []byte {
		t.Helper()
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Env = []string{}
		cmd.Stdin = bytes.NewReader(raw)
		out, e := cmd.Output()
		if accept && (e != nil || len(out) == 0) || !accept && (e == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 78 || len(out) != 0) {
			t.Fatal("CLI decision", args[0], e)
		}
		return out
	}
	in := syntheticControl()
	msg := cli(true, encode(in), "prepare", "control")
	cli(false, append(encode(in), 'x'), "prepare", "control")
	want := sp.Statement{Deployment: in.Deployment.String(), Binding: hash(encode(in.Subject)), Purpose: "control", Issued: in.Issued, Expires: in.Expires, Result: json.RawMessage("true")}
	if !bytes.Equal(msg, append([]byte(sp.Domain), encode(want)...)) {
		t.Fatal("changed signing payload")
	}
	observer, signer, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	defer clear(signer)
	online, issuer, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	defer clear(issuer)
	approval := controlApproval{Input: in, Observer: observer, Signature: ed25519.Sign(signer, msg)}
	cli(false, encode(approval), "assemble-control", hash(online))
	bad := approval
	bad.Input.Deployment = uuid.New()
	cli(false, encode(bad), "assemble-control", hash(observer))
	bad = approval
	bad.Signature = ed25519.Sign(issuer, msg)
	cli(false, encode(bad), "assemble-control", hash(observer))
	raw := cli(true, encode(approval), "assemble-control", hash(observer))
	if !bytes.Equal(raw, encode(sp.Envelope{Statement: want, Signature: approval.Signature})) {
		t.Fatal("wrong envelope")
	}
	records := filepath.Join(dir, "records")
	if os.Mkdir(records, 0700) != nil {
		t.Fatal("records")
	}
	cfg := config{Stage: "staging", Role: "policy", Deployment: in.Deployment, Directory: records, Socket: filepath.Join(dir, "control"), Observer: observer, Seed: issuer.Seed()}
	defer clear(cfg.Seed)
	profile := encode(cfg)
	defer clear(profile)
	path := filepath.Join(dir, "test.profile")
	if os.WriteFile(path, profile, 0600) != nil {
		t.Fatal("profile")
	}
	server := exec.CommandContext(ctx, bin, "run", path, hash(profile))
	server.Env = []string{}
	if e := server.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		server.Process.Signal(os.Interrupt)
		if server.Wait() != nil {
			t.Error("shutdown")
		}
	}()
	for until := time.Now().Add(5 * time.Second); ; {
		if _, e := os.Lstat(cfg.Socket); e == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("socket")
		}
		time.Sleep(15 * time.Millisecond)
	}
	check := func(scope sp.ControlScope, ok bool) {
		t.Helper()
		c, e := net.DialTimeout("unix", cfg.Socket, time.Second)
		if e != nil {
			t.Fatal(e)
		}
		defer c.Close()
		if e = c.SetDeadline(time.Now().Add(3 * time.Second)); e != nil {
			t.Fatal(e)
		}
		body := encode(scope)
		req := sp.Request{Deployment: want.Deployment, Binding: hash(body), Purpose: "control", Subject: body, Challenge: uuid.NewString()}
		if e = json.NewEncoder(c).Encode(req); e != nil {
			t.Fatal(e)
		}
		var response sp.Envelope
		e = json.NewDecoder(c).Decode(&response)
		if !ok {
			if e != io.EOF {
				t.Fatal("unexpected authorization response", e)
			}
			return
		}
		expected := want
		expected.Challenge = req.Challenge
		if e != nil || !bytes.Equal(encode(response.Statement), encode(expected)) || !ed25519.Verify(online, append([]byte(sp.Domain), encode(expected)...), response.Signature) {
			t.Fatal("challenge refused")
		}
	}
	check(in.Subject, false)
	record := filepath.Join(records, "control-"+want.Binding+".json")
	if os.WriteFile(record, raw, 0600) != nil {
		t.Fatal("record")
	}
	check(in.Subject, true)
	other := in.Subject
	other.ConfigSHA256 = strings.Repeat("c", 64)
	check(other, false)
	if os.Remove(record) != nil {
		t.Fatal("revoke")
	}
	check(in.Subject, false)
}
