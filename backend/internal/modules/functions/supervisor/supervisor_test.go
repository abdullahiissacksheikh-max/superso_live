package supervisor

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
)

type fixtureLeaseGuard struct{}

func (fixtureLeaseGuard) CheckCurrent(context.Context, LaunchBinding) error { return nil }

type fixture struct {
	s            *Supervisor
	q            Qualification
	r            Request
	receipt      SignedQualification
	key          ed25519.PrivateKey
	launches     int
	work, assets string
}

func setup(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{work: t.TempDir(), assets: t.TempDir()}
	for _, d := range []string{f.work, f.assets} {
		if e := os.Chmod(d, 0700); e != nil {
			t.Fatal(e)
		}
	}
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	f.key = key
	blobs := map[string]string{}
	for _, name := range []string{"firecracker", "jailer", "kernel", "rootfs", "adapter", "application"} {
		data := []byte("trusted synthetic " + name + " fixture; not executable")
		digest := artifact.Digest(data)
		blobs[name] = digest
		if e := os.WriteFile(filepath.Join(f.assets, digest), data, 0400); e != nil {
			t.Fatal(e)
		}
	}
	now := time.Now().UTC()
	f.q = Qualification{HostID: "fixture-host", OS: "linux", Arch: "arm64", Pool: "execution", RuntimeKey: "node-js-fixture-linux-arm64", KernelRelease: "fixture-kernel", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour), EvidenceSHA256: artifact.Digest([]byte("fixture evidence only")), FirecrackerSHA256: blobs["firecracker"], JailerSHA256: blobs["jailer"], GuestKernelSHA256: blobs["kernel"], RootFSSHA256: blobs["rootfs"], AdapterSHA256: blobs["adapter"], PassedGates: []string{"OP01", "OP02", "OP03", "OP04", "OP05", "OP06", "OP07", "OP08", "OP09"}}
	uid, gid := uint32(os.Getuid()), uint32(os.Getgid())
	if uid == 0 {
		uid = 1000
	}
	if gid == 0 {
		gid = 1000
	}
	f.s, e = New(Config{CurrentLeaseGuard: fixtureLeaseGuard{}, AssetRoot: f.assets, WorkRoot: f.work, UID: uid, GID: gid, QualificationKey: pub, ArtifactKeys: map[string]ed25519.PublicKey{"fixture-key": pub}})
	if e != nil {
		t.Fatal(e)
	}
	f.s.probe = func() (Host, error) {
		return Host{ID: "fixture-host", OS: "linux", Arch: "arm64", KernelRelease: "fixture-kernel", KVMUsable: true}, nil
	}
	f.s.launch = func(ctx context.Context, p Plan) (Observation, error) {
		f.launches++
		if len(p.Arguments) == 0 || p.Executable != filepath.Join(p.Directory, "jailer") {
			t.Fatal("unexpected command")
		}
		var config map[string]any
		if json.Unmarshal(p.Config, &config) != nil {
			t.Fatal("config")
		}
		if _, ok := config["network-interfaces"]; ok {
			t.Fatal("network device enabled")
		}
		return Observation{}, nil
	}
	f.r = Request{RequestSHA256: artifact.Digest([]byte("trusted private request fixture")), Generation: 1, SourceSHA256: artifact.Digest([]byte("source")), SourceManifestSHA256: artifact.Digest([]byte("manifest")), JobID: uuid.New(), LeaseID: uuid.New(), ProjectID: uuid.New(), FunctionID: uuid.New(), SourceID: uuid.New(), BuildID: uuid.New(), Environment: "development", RuntimeKey: f.q.RuntimeKey, Pool: "execution", Limits: Limits{MemoryMiB: 256, CPUMillis: 500, PIDs: 64, TmpMiB: 64, Deadline: now.Add(10 * time.Second)}}
	manifest, e := artifact.CanonicalManifest(artifact.Manifest{Protocol: "superso.functions/1", ProjectID: f.r.ProjectID.String(), FunctionID: f.r.FunctionID.String(), SourceID: f.r.SourceID.String(), BuildID: f.r.BuildID.String(), Environment: "development", RuntimeID: f.q.RuntimeKey, RuntimeImageDigest: f.q.RootFSSHA256, AdapterDigest: f.q.AdapterSHA256, OS: "linux", Arch: "arm64", EntryPoint: "runner", Files: []artifact.FileRecord{{Path: "runner", SHA256: artifact.Digest([]byte("fixture")), SizeBytes: 7}}, SBOMSHA256: artifact.Digest(nil), ProvenanceSHA256: artifact.Digest(nil)})
	if e != nil {
		t.Fatal(e)
	}
	signature, e := artifact.Sign(manifest, blobs["application"], "fixture-key", key)
	if e != nil {
		t.Fatal(e)
	}
	f.r.Application = Application{Digest: blobs["application"], KeyID: "fixture-key", Manifest: manifest, Signature: signature}
	f.sign(t)
	return f
}
func (f *fixture) sign(t *testing.T) {
	t.Helper()
	b, e := json.Marshal(f.q)
	if e != nil {
		t.Fatal(e)
	}
	f.receipt = SignedQualification{Payload: b, Signature: ed25519.Sign(f.key, append([]byte("superso.functions.host-qualification/1\x00"), b...))}
}

func TestQualifiedPlanStagesAndCleansWithoutExecutingGuest(t *testing.T) {
	f := setup(t)
	if _, e := f.s.Run(context.Background(), f.receipt, f.r); e != nil {
		t.Fatal(e)
	}
	if f.launches != 1 {
		t.Fatal("expected fake launch")
	}
	entries, _ := os.ReadDir(f.work)
	if len(entries) != 0 {
		t.Fatal("private staging tree retained")
	}
}
func TestQualificationAndArtifactFailClosed(t *testing.T) {
	for _, name := range []string{"unsigned", "expired", "wrong host", "missing gate", "wrong runtime", "cross project", "bad artifact signature", "changed pinned file", "oversized memory", "past deadline"} {
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			switch name {
			case "unsigned":
				f.receipt.Signature = nil
			case "expired":
				f.q.ExpiresAt = time.Now().Add(-time.Second)
				f.sign(t)
			case "wrong host":
				f.q.HostID = "other"
				f.sign(t)
			case "missing gate":
				f.q.PassedGates = f.q.PassedGates[:8]
				f.sign(t)
			case "wrong runtime":
				f.r.RuntimeKey = "node-other"
			case "cross project":
				f.r.ProjectID = uuid.New()
			case "bad artifact signature":
				f.r.Application.Signature[0] ^= 1
			case "changed pinned file":
				p := filepath.Join(f.assets, f.q.FirecrackerSHA256)
				os.Chmod(p, 0600)
				os.WriteFile(p, []byte("tampered"), 0400)
			case "oversized memory":
				f.r.Limits.MemoryMiB = 4096
			case "past deadline":
				f.r.Limits.Deadline = time.Now().Add(-time.Second)
			}
			if _, e := f.s.Run(context.Background(), f.receipt, f.r); e == nil || f.launches != 0 {
				t.Fatal("unqualified request launched")
			}
			entries, _ := os.ReadDir(f.work)
			if len(entries) != 0 {
				t.Fatal("failed staging retained")
			}
		})
	}
}
func TestCancellationTearsDownFakeProcessAndPrivateTree(t *testing.T) {
	f := setup(t)
	started := make(chan struct{})
	f.s.launch = func(ctx context.Context, p Plan) (Observation, error) {
		close(started)
		<-ctx.Done()
		return Observation{}, ctx.Err()
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, e := f.s.Run(ctx, f.receipt, f.r); done <- e }()
	<-started
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not terminate fake")
	}
	entries, _ := os.ReadDir(f.work)
	if len(entries) != 0 {
		t.Fatal("staging retained after cancel")
	}
}
func TestDeadlineAndNoMacHostFallback(t *testing.T) {
	f := setup(t)
	f.r.Limits.Deadline = time.Now().Add(100 * time.Millisecond)
	f.s.launch = func(ctx context.Context, p Plan) (Observation, error) { <-ctx.Done(); return Observation{}, ctx.Err() }
	if _, e := f.s.Run(context.Background(), f.receipt, f.r); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal(e)
	}
	if runtime.GOOS != "linux" {
		f.s.probe = ProbeLocal
		if _, e := f.s.Run(context.Background(), f.receipt, f.r); !errors.Is(e, ErrUnqualified) {
			t.Fatal("host fallback")
		}
	}
}
func TestBoundedGuestLogs(t *testing.T) {
	var b boundedLog
	n, e := b.Write(bytes.Repeat([]byte("x"), 2<<20))
	if e != nil || n != 2<<20 || len(b.data) != 1<<20 || !b.truncated {
		t.Fatal("unbounded logs")
	}
}

func TestResourceProfilesFailClosed(t *testing.T) {
	f := setup(t)
	now := time.Now()
	for _, tmp := range []int{1, 32, 64} {
		r := f.r
		r.Limits.TmpMiB = tmp
		if e := validateRequest(r, f.q, now); e != nil {
			t.Fatalf("valid tmp %d: %v", tmp, e)
		}
	}
	for _, change := range []func(*Request){
		func(r *Request) { r.Limits.TmpMiB = 0 }, func(r *Request) { r.Limits.TmpMiB = 65 },
		func(r *Request) { r.Limits.PIDs = 1 }, func(r *Request) { r.Limits.ScratchMiB = 1024 },
	} {
		r := f.r
		change(&r)
		if validateRequest(r, f.q, now) == nil {
			t.Fatal("accepted invalid execution profile")
		}
	}
	q := f.q
	q.Pool = "build"
	q.ScratchFSSHA256 = artifact.Digest([]byte("synthetic empty filesystem"))
	r := f.r
	r.Pool = "build"
	r.Application = Application{}
	r.SourceSHA256 = artifact.Digest([]byte("source"))
	r.SourceManifestSHA256 = artifact.Digest([]byte("manifest"))
	r.BuildProfileSHA256 = artifact.Digest([]byte("profile"))
	r.SourceSizeBytes = 1
	r.Limits = Limits{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128, TmpMiB: 64, ScratchMiB: 1024, Deadline: now.Add(time.Minute)}
	if e := validateRequest(r, q, now); e != nil {
		t.Fatal(e)
	}
	for _, change := range []func(*Request){func(r *Request) { r.Limits.ScratchMiB = 0 }, func(r *Request) { r.Limits.PIDs = 64 }, func(r *Request) { r.Limits.TmpMiB = 32 }} {
		invalid := r
		change(&invalid)
		if validateRequest(invalid, q, now) == nil {
			t.Fatal("accepted invalid build profile")
		}
	}
	// A tiny fixture must never be mistaken for the qualified 1GiB disk.
	if _, e := prepare(f.assets, f.work, r, q, 1000, 1000); e == nil {
		t.Fatal("missing build scratch accepted")
	}
	f.q = q
	f.sign(t)
	if _, e := verifyQualification(f.receipt, f.key.Public().(ed25519.PublicKey), Host{ID: q.HostID, OS: q.OS, Arch: q.Arch, KernelRelease: q.KernelRelease, KVMUsable: true}, now); e != nil {
		t.Fatal(e)
	}
	f.q.ScratchFSSHA256 = ""
	f.sign(t)
	if _, e := verifyQualification(f.receipt, f.key.Public().(ed25519.PublicKey), Host{ID: q.HostID, OS: q.OS, Arch: q.Arch, KernelRelease: q.KernelRelease, KVMUsable: true}, now); e == nil {
		t.Fatal("build receipt without scratch digest accepted")
	}
}

func TestExecutionPlanCarriesExactResourceArguments(t *testing.T) {
	f := setup(t)
	f.r.Limits.TmpMiB = 7
	f.s.launch = func(_ context.Context, p Plan) (Observation, error) {
		sep := slices.Index(p.Arguments, "--")
		if sep < 2 || !slices.Equal(p.Arguments[sep-2:sep], []string{"--resource-limit", "no-file=256"}) {
			t.Fatal("missing qualified Jailer descriptor limit")
		}
		if !slices.Equal(p.Arguments[sep+1:], []string{"--no-api", "--config-file", "/vm-config.json"}) {
			t.Fatal("unexpected Firecracker management interface")
		}
		var cfg struct {
			Vsock struct {
				CID    int    `json:"guest_cid"`
				Socket string `json:"uds_path"`
			} `json:"vsock"`
			Boot struct {
				Args string `json:"boot_args"`
			} `json:"boot-source"`
			Drives []map[string]any `json:"drives"`
		}
		if e := json.Unmarshal(p.Config, &cfg); e != nil {
			t.Fatal(e)
		}
		if cfg.Vsock.CID != 3 || cfg.Vsock.Socket != "/control.vsock" {
			t.Fatal("guest channel missing")
		}
		if !bytes.Contains([]byte(cfg.Boot.Args), []byte("superso.pool=execution superso.tmp_mib=7 superso.pids=64 superso.scratch_mib=0")) {
			t.Fatal(cfg.Boot.Args)
		}
		for _, d := range cfg.Drives {
			if d["is_read_only"] != true {
				t.Fatal("execution writable disk")
			}
		}
		return Observation{}, nil
	}
	if _, e := f.s.Run(context.Background(), f.receipt, f.r); e != nil {
		t.Fatal(e)
	}
}
func TestBuildUsesFreshScratchWithoutPreexistingExecutableArtifact(t *testing.T) {
	f := setup(t)
	q := f.q
	q.Pool = "build"
	r := f.r
	r.Pool = "build"
	r.Application = Application{}
	r.SourceSizeBytes = 10 << 20
	r.SourceSHA256 = artifact.Digest([]byte("source"))
	r.SourceManifestSHA256 = artifact.Digest([]byte("manifest"))
	r.BuildProfileSHA256 = artifact.Digest([]byte("profile"))
	r.Limits = Limits{1024, 1000, 128, 64, 1024, time.Now().Add(time.Minute)}
	if e := validateRequest(r, q, time.Now()); e != nil {
		t.Fatal(e)
	}
	drives := driveConfiguration("build")
	if len(drives) != 2 || drives[0]["drive_id"] != "rootfs" || drives[0]["is_read_only"] != true || drives[1]["drive_id"] != "scratch" || drives[1]["is_read_only"] != false {
		t.Fatal("unsafe build disks", drives)
	}
	r.Application = f.r.Application
	if validateRequest(r, q, time.Now()) == nil {
		t.Fatal("source accepted as compiled artifact")
	}
	r.Application = Application{}
	r.SourceSizeBytes++
	if validateRequest(r, q, time.Now()) == nil {
		t.Fatal("unbounded source")
	}
	r.SourceSizeBytes = 1
	r.JobID = uuid.Nil
	if validateRequest(r, q, time.Now()) == nil {
		t.Fatal("missing physical job")
	}
	for _, pool := range []string{"execution", "readiness"} {
		d := driveConfiguration(pool)
		if len(d) != 2 || d[1]["drive_id"] != "application" || d[1]["is_read_only"] != true {
			t.Fatal("executable artifact disk changed", d)
		}
	}
}

type leaseGuardFunc func(context.Context, LaunchBinding) error

func (f leaseGuardFunc) CheckCurrent(ctx context.Context, b LaunchBinding) error { return f(ctx, b) }
func TestCurrentLeaseAuthorityRecheckedAfterStagingAndCannotMutateBinding(t *testing.T) {
	f := setup(t)
	calls := 0
	originalManifest := artifact.Digest(f.r.Application.Manifest)
	f.s.config.CurrentLeaseGuard = leaseGuardFunc(func(ctx context.Context, b LaunchBinding) error {
		calls++
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("unbounded guard")
		}
		if b.JobID != f.r.JobID || b.LeaseID != f.r.LeaseID || b.RequestSHA256 != f.r.RequestSHA256 || b.ApplicationManifestSHA256 != originalManifest || b.Generation != 1 {
			t.Fatal("binding changed", b)
		}
		entries, e := os.ReadDir(f.work)
		if e != nil {
			t.Fatal(e)
		}
		if calls == 1 {
			if len(entries) != 0 {
				t.Fatal("staged before authority")
			}
			b.JobID = uuid.New()
			b.Limits.MemoryMiB = 1024
			// The callback's accidental mutation of caller-owned bytes must not retag
			// the request being staged or its second authority binding.
			f.r.Application.Manifest[0] = '!'
			return nil
		}
		if len(entries) != 1 {
			t.Fatal("second guard did not run after staging")
		}
		return errors.New("lease revoked during asset copy")
	})
	if _, e := f.s.Run(context.Background(), f.receipt, f.r); !errors.Is(e, ErrUnqualified) {
		t.Fatal(e)
	}
	if calls != 2 || f.launches != 0 {
		t.Fatal("revoked launch", calls, f.launches)
	}
	entries, _ := os.ReadDir(f.work)
	if len(entries) != 0 {
		t.Fatal("staging not cleaned")
	}
}
func TestSupervisorRequiresRealGuardBeforeAnyStaging(t *testing.T) {
	f := setup(t)
	c := f.s.config
	c.CurrentLeaseGuard = nil
	if _, e := New(c); e == nil {
		t.Fatal("missing guard accepted")
	}
	var typedNil leaseGuardFunc
	c.CurrentLeaseGuard = typedNil
	if _, e := New(c); e == nil {
		t.Fatal("typed nil guard accepted")
	}
	calls := 0
	f.s.config.CurrentLeaseGuard = leaseGuardFunc(func(context.Context, LaunchBinding) error { calls++; return errors.New("original job unknown") })
	if _, e := f.s.Run(context.Background(), f.receipt, f.r); !errors.Is(e, ErrUnqualified) {
		t.Fatal(e)
	}
	entries, _ := os.ReadDir(f.work)
	if len(entries) != 0 || calls != 1 || f.launches != 0 {
		t.Fatal("unauthorized staging/launch", len(entries), calls, f.launches)
	}
}

// Only actual file staging is exercised. The sparse zero bytes are NOT an ext4
// image or OP qualification; the fake launch callback never starts a process.
func TestBuildStagesExactOneGiBScratchWithoutApplicationFile(t *testing.T) {
	f := setup(t)
	scratch := filepath.Join(f.assets, "scratch-fixture")
	file, e := os.OpenFile(scratch, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0400)
	if e != nil {
		t.Fatal(e)
	}
	if e = file.Truncate(1 << 30); e != nil {
		file.Close()
		t.Fatal(e)
	}
	h := sha256.New()
	if _, e = io.Copy(h, file); e != nil {
		file.Close()
		t.Fatal(e)
	}
	file.Close()
	sha := hex.EncodeToString(h.Sum(nil))
	if e = os.Rename(scratch, filepath.Join(f.assets, sha)); e != nil {
		t.Fatal(e)
	}
	f.q.Pool = "build"
	f.q.ScratchFSSHA256 = sha
	f.sign(t)
	f.r.Pool = "build"
	f.r.Application = Application{}
	f.r.SourceSizeBytes = 1
	f.r.BuildProfileSHA256 = artifact.Digest([]byte("profile"))
	f.r.Limits = Limits{1024, 1000, 128, 64, 1024, time.Now().Add(time.Minute)}
	f.s.launch = func(_ context.Context, p Plan) (Observation, error) {
		f.launches++
		jail := filepath.Join(p.Directory, "jails", "firecracker", p.ID, "root")
		if _, e := os.Stat(filepath.Join(jail, "application.ext4")); !errors.Is(e, os.ErrNotExist) {
			t.Fatal("build application file present", e)
		}
		st, e := os.Stat(filepath.Join(jail, "scratch.ext4"))
		if e != nil || st.Size() != 1<<30 {
			t.Fatal(st, e)
		}
		var config struct {
			Drives []struct {
				ID       string `json:"drive_id"`
				Readonly bool   `json:"is_read_only"`
			} `json:"drives"`
		}
		if json.Unmarshal(p.Config, &config) != nil || len(config.Drives) != 2 || config.Drives[0].ID != "rootfs" || config.Drives[1].ID != "scratch" || config.Drives[1].Readonly {
			t.Fatal("unsafe build drives", config)
		}
		return Observation{}, nil
	}
	if _, e = f.s.Run(context.Background(), f.receipt, f.r); e != nil || f.launches != 1 {
		t.Fatal("file staging failed", e, f.launches)
	}
	entries, e := os.ReadDir(f.work)
	if e != nil || len(entries) != 0 {
		t.Fatal("staged directory leaked", e)
	}
}

func TestGuestInitOwnsDeviceMount(t *testing.T) {
	for _, pool := range []string{"build", "readiness", "execution"} {
		r := Request{Pool: pool}
		r.Limits.PIDs = 64
		pids := "64"
		r.Limits.TmpMiB = 64
		scratch := "0"
		if pool == "build" {
			r.Limits.PIDs = 128
			pids = "128"
			r.Limits.ScratchMiB = 1024
			scratch = "1024"
		}
		want := "reboot=k panic=1 pci=off root=/dev/vda ro devtmpfs.mount=0 init=/superso/init console=ttyS0 superso.pool=" + pool + " superso.tmp_mib=64 superso.pids=" + pids + " superso.scratch_mib=" + scratch
		if got := kernelArguments(r); got != want {
			t.Errorf("%s boot arguments %q, want %q", pool, got, want)
		}
	}
}
