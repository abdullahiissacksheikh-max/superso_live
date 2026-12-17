package custody_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"superso.io/core/internal/modules/functions/custody"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// Synthetic independent observer and launcher. Real CLI processes, socket,
// disposable SQL claim, encrypted log custody and fenced settlement.
// No enrolled observer, physical stop or microVM is represented here.
func TestDetachedRedactedExecution(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	base, e := os.MkdirTemp("/tmp", "drain-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(base)
	bin := filepath.Join(base, "authority")
	build := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-o", bin, "../../../../cmd/functions-authority")
	build.Env = []string{"HOME=" + os.Getenv("HOME"), "PATH=" + os.Getenv("PATH"), "GOPROXY=off", "GOENV=off", "TMPDIR=/tmp"}
	if e := build.Run(); e != nil {
		t.Fatal("build", e)
	}
	encode := func(x any) []byte {
		b, e := json.Marshal(x)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	cli := func(in any, args ...string) []byte {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Env = []string{}
		cmd.Stdin = bytes.NewReader(encode(in))
		out, e := cmd.Output()
		if e != nil {
			t.Fatal("authority", args, e)
		}
		return out
	}
	observer, signer, _ := ed25519.GenerateKey(nil)
	defer clear(signer)
	launcher, seal, _ := ed25519.GenerateKey(nil)
	defer clear(seal)
	online, key, _ := ed25519.GenerateKey(nil)
	defer clear(key)
	deployment := uuid.New()
	socket := filepath.Join(base, "s")
	dir := filepath.Join(base, "receipts")
	if os.Mkdir(dir, 0700) != nil {
		t.Fatal("directory")
	}
	profile := encode(struct {
		Stage, Role, Socket, Directory string
		Deployment                     uuid.UUID
		Observer                       ed25519.PublicKey
		Seed                           []byte
	}{"staging", "physical", socket, dir, deployment, observer, key.Seed()})
	defer clear(profile)
	file := filepath.Join(base, "profile")
	if os.WriteFile(file, profile, 0600) != nil {
		t.Fatal("profile")
	}
	start := func() *exec.Cmd {
		server := exec.CommandContext(ctx, bin, "run", file, artifact.Digest(profile))
		server.Env = []string{}
		if e := server.Start(); e != nil {
			t.Fatal("start", e)
		}
		for i := 0; i < 200; i++ {
			if st, e := os.Lstat(socket); e == nil && st.Mode()&os.ModeSocket != 0 && st.Mode().Perm() == 0660 {
				return server
			}
			time.Sleep(20 * time.Millisecond)
		}
		server.Process.Kill()
		server.Wait()
		t.Fatal("socket not ready")
		return nil
	}
	server := start()
	stopAuthority := func() {
		if server == nil {
			return
		}
		server.Process.Signal(os.Interrupt)
		err := server.Wait()
		server = nil
		if err != nil {
			t.Fatal("authority shutdown")
		}
	}
	defer stopAuthority()
	var authority *sp.Authority
	for n := 0; n < 200; n++ {
		authority, e = sp.Connect(dir, socket, deployment, online)
		if e == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if e != nil {
		t.Fatal("socket", e)
	}
	defer authority.Close()
	custody.ExerciseDetachedDrain(t, ctx, authority, func(phys w.Physical, marker, expected []byte) func() {
		j, l := phys.Job, phys.Lease
		now := time.Now().Unix()
		finger := phys.Peer.CertificateFingerprint
		stop := obs.Stop{NeedsRedaction: true, VMID: uuid.NewString(), ImageSHA256: finger, ApplicationSHA256: finger, SourceID: *j.SourceID, Stage: "staging", Certificate: finger, Pool: "execution", Runtime: j.RuntimeKey, Binding: artifact.Digest(encode(phys)), Deployment: deployment, ProjectID: j.ProjectID, FunctionID: j.FunctionID, JobID: j.ID, LeaseID: l.LeaseID, BuildID: *j.BuildID, ApplicationDeployment: j.DeploymentID, ExecutionID: j.ExecutionID, AttemptID: l.ExecutionAttemptID, Generation: l.Generation, Issued: now, Expires: now + 120, Measurements: w.Measurements{Allocation: w.Allocation{MemoryMiB: 256, CPUMillis: 500, MaxDurationMS: 30000}, DurationMS: 800, ColdStartMS: 200, PeakMemoryBytes: 8000, CPUMS: 100}}
		witness := obs.Envelope{Stop: stop, Signature: ed25519.Sign(seal, append([]byte(obs.Domain), encode(stop)...))}
		input := struct {
			Stage      string
			Deployment uuid.UUID
			Pin        obs.Pin
			Physical   w.Physical
			Evidence   obs.Envelope
			Chunks     []workerlogs.FlushChunk
		}{"staging", deployment, obs.Pin{Pool: "execution", Runtime: j.RuntimeKey, Key: launcher}, phys, witness, []workerlogs.FlushChunk{{SHA256: artifact.Digest(expected), Bytes: int64(len(expected))}}}
		msg := cli(input, "prepare", "drained-eof")
		b := workerlogs.FlushBinding{JobID: l.JobID, LeaseID: l.LeaseID, WorkerID: phys.Peer.ID, ProjectID: j.ProjectID, Environment: j.Environment, Kind: j.Kind, Generation: l.Generation, PolicyEpoch: j.PolicyEpoch}
		scope := artifact.Digest(encode(b))
		want := sp.Statement{Deployment: deployment.String(), Purpose: "drained-eof", Binding: scope, Issued: now, Expires: now + 120, Result: encode(input.Chunks)}
		if !bytes.Equal(msg, append([]byte(sp.Domain), encode(want)...)) {
			t.Fatal("independent observer mismatch")
		}
		sealed := cli(struct {
			Message, Signature []byte
			Observer           ed25519.PublicKey
		}{msg, ed25519.Sign(signer, msg), observer}, "assemble")
		if bytes.Contains(sealed, marker) || bytes.Contains(sealed, expected) {
			t.Fatal("content in receipt")
		}
		if os.WriteFile(filepath.Join(dir, "drained-eof-"+scope+".json"), sealed, 0600) != nil {
			t.Fatal("receipt")
		}
		// Cycle the real authority after publishing the receipt. The original
		// consumer must be able to check it against a fresh socket challenge.
		stopAuthority()
		if _, err := os.Lstat(socket); !os.IsNotExist(err) {
			t.Fatal("stale socket")
		}
		return func() { server = start() }
	})
}
