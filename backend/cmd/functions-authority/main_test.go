package main

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

func TestAuthorityProcess(t *testing.T) {
	if os.Getenv("SUPERSO_AUTHORITY_TEST_CHILD") == "run" {
		os.Args = []string{"functions-authority", "run", os.Getenv("TEST_PROFILE"), os.Getenv("TEST_PIN")}
		main()
		return
	}
	dir, e := os.MkdirTemp("/tmp", "proof-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	pub, key, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	online, private, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	cfg := config{Stage: "development", Role: "physical", Socket: filepath.Join(dir, "sock"), Directory: filepath.Join(dir, "obs"), Deployment: uuid.New(), Observer: pub, Seed: private.Seed()}
	if os.Mkdir(cfg.Directory, 0700) != nil {
		t.Fatal("directory")
	}
	path := filepath.Join(dir, "profile")
	marshal := func(v any) []byte {
		data, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		return data
	}
	hash := func(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
	put := func(c config) string {
		b := marshal(c)
		if os.WriteFile(path, b, 0600) != nil {
			t.Fatal("profile")
		}
		return hash(b)
	}
	bad := cfg
	bad.Stage = "prod"
	if _, e := load(path, put(bad)); e == nil {
		t.Fatal("unknown stage")
	}
	prod := cfg
	prod.Stage = "production"
	if _, e := load(path, put(prod)); e != nil {
		t.Fatal("production stage refused")
	}
	bad = cfg
	bad.Observer = online
	if _, e := load(path, put(bad)); e == nil {
		t.Fatal("same issuer")
	}
	pin := put(cfg)
	if _, e := load(path, hash(nil)); e == nil {
		t.Fatal("bad pin")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	bin := os.Args[0]
	args := []string{"-test.run=^TestAuthorityProcess$"}
	if supplied := os.Getenv("SUPERSO_QUALIFIED_AUTHORITY_BINARY"); supplied != "" {
		bin = supplied
		args = []string{"run", path, pin}
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	endpoint := filepath.Join(dir, "notify")
	notify, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: endpoint, Net: "unixgram"})
	if err != nil {
		t.Fatal(err)
	}
	defer notify.Close()
	cmd.Env = []string{"NOTIFY_SOCKET=" + endpoint, "SUPERSO_AUTHORITY_TEST_CHILD=run", "TEST_PROFILE=" + path, "TEST_PIN=" + pin}
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		_ = cmd.Process.Signal(os.Interrupt)
		if e := cmd.Wait(); e != nil {
			t.Errorf("shutdown %v", e)
		}
	}()
	notify.SetReadDeadline(time.Now().Add(5 * time.Second))
	buf := make([]byte, 64)
	n, e := notify.Read(buf)
	if e != nil || string(buf[:n]) != "READY=1" {
		t.Fatal("startup notification")
	}
	var a *sp.Authority
	for until := time.Now().Add(5 * time.Second); time.Now().Before(until); {
		a, e = sp.Connect(dir, cfg.Socket, cfg.Deployment, online)
		if e == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	sign := func(p string, scope, res any, age int64) string {
		issued := time.Now().Unix() - age
		s := sp.Statement{Deployment: cfg.Deployment.String(), Purpose: p, Binding: hash(marshal(scope)), Issued: issued, Expires: issued + 120, Result: marshal(res)}
		data := marshal(sp.Envelope{Statement: s, Signature: ed25519.Sign(key, append([]byte(sp.Domain), marshal(s)...))})
		file := filepath.Join(cfg.Directory, p+"-"+s.Binding+".json")
		if os.WriteFile(file, data, 0600) != nil {
			t.Fatal("write")
		}
		return file
	}
	peer := w.Peer{ID: uuid.New(), Pool: "execution"}
	job := w.Job{ID: uuid.New(), ProjectID: uuid.New(), Kind: peer.Pool, Environment: "development", PolicyEpoch: 1}
	lease := w.Lease{LeaseID: uuid.New(), Generation: 1, JobID: job.ID, ProjectID: job.ProjectID, Kind: job.Kind, Environment: job.Environment}
	b := sp.Physical{Peer: peer, Job: job, Lease: lease}
	meter := sp.Measurements{Allocation: w.Allocation{MemoryMiB: 128, CPUMillis: 1000, MaxDurationMS: 500}, DurationMS: 40, CPUMS: 20, PeakMemoryBytes: 1024}
	sign("meter", b, meter, 0)
	sign("recover", b, true, 0)
	sign("stopped", b, true, 180)
	if _, e = a.Observe(ctx, peer, job, lease); e == nil {
		t.Fatal("stale")
	}
	stop := sign("stopped", b, true, 0)
	recovered, e := a.Observe(ctx, peer, job, lease)
	if e != nil || recovered.Outcome != "uncertain" {
		t.Fatal("recovery")
	}
	recovered.Generation = lease.Generation
	recovered.LeaseID = lease.LeaseID
	tx := new(sql.Tx) // Authority methods check presence only. No SQL assertion here.
	if alloc, e := a.Verify(ctx, tx, peer, job, lease, recovered); e != nil || alloc != meter.Allocation {
		t.Fatal("meter")
	}
	recovered.DurationMS++
	if _, e := a.Verify(ctx, tx, peer, job, lease, recovered); e == nil {
		t.Fatal("wrong meter")
	}
	scope := workerlogs.FlushBinding{JobID: job.ID, LeaseID: lease.LeaseID, WorkerID: peer.ID, ProjectID: job.ProjectID, Environment: job.Environment, Kind: job.Kind, Generation: lease.Generation, PolicyEpoch: job.PolicyEpoch}
	chunk := workerlogs.FlushChunk{SHA256: hash([]byte("redacted")), Bytes: 8}
	sign("drained-eof", scope, []workerlogs.FlushChunk{chunk}, 0)
	proof, found, e := a.VerifiedFlush(ctx, tx, scope)
	if e != nil || !found || len(proof.Chunks) != 1 || proof.Chunks[0] != chunk {
		t.Fatal("drain")
	}
	scope.Generation++
	if _, ok, _ := a.VerifiedFlush(ctx, tx, scope); ok {
		t.Fatal("different lease")
	}
	sign("wrapping", "k", true, 0)
	policy := sp.Policy{Proof: a, Wrapping: map[string][]byte{"k": make([]byte, 32)}}
	if _, e = policy.Retained(ctx, "k"); e == nil {
		t.Fatal("cross-role response")
	}
	if os.Remove(stop) != nil || a.Stop(ctx, peer, job, lease) == nil {
		t.Fatal("revocation")
	}
}
