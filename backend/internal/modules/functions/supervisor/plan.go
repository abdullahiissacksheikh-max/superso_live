package supervisor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
)

var runtimeKey = regexp.MustCompile(`^[a-z][a-z0-9.-]{2,79}$`)

func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}

// Assets are addressed by digest under a private trusted root, never guest paths.
// Application is a signed sealed disk bundle generated inside a qualified build.
type Application struct {
	Digest, KeyID       string
	Manifest, Signature []byte
}
type Limits struct {
	MemoryMiB, CPUMillis, PIDs, TmpMiB, ScratchMiB int
	Deadline                                       time.Time
}
type Request struct {
	PhysicalSHA256                                           string `json:",omitempty"`
	MaxDurationMS                                            int64  `json:",omitempty"`
	RequestSHA256                                            string
	Generation, PolicyEpoch                                  int64
	SourceSHA256, SourceManifestSHA256, BuildProfileSHA256   string
	SourceSizeBytes                                          int64
	JobID, LeaseID, ProjectID, FunctionID, SourceID, BuildID uuid.UUID
	Environment, RuntimeKey, Pool                            string
	Application                                              Application
	Limits                                                   Limits
}
type Plan struct {
	ID, Directory, Executable string
	Arguments                 []string
	Deadline                  time.Time
	Config                    []byte
}

func validateRequest(r Request, q Qualification, now time.Time) error {
	if !validDigest(r.RequestSHA256) || r.Generation < 1 || r.PolicyEpoch < 0 || !validDigest(r.SourceSHA256) || !validDigest(r.SourceManifestSHA256) || r.JobID == uuid.Nil || r.LeaseID == uuid.Nil || r.ProjectID == uuid.Nil || r.FunctionID == uuid.Nil || r.SourceID == uuid.Nil || r.BuildID == uuid.Nil || (r.Environment != "development" && r.Environment != "production") || r.RuntimeKey != q.RuntimeKey || r.Pool != q.Pool || r.Limits.Deadline.IsZero() || !r.Limits.Deadline.After(now) {
		return ErrInvalid
	}
	duration := r.Limits.Deadline.Sub(now)
	if r.Pool == "build" {
		if r.Application.Digest != "" || r.Application.KeyID != "" || len(r.Application.Manifest) != 0 || len(r.Application.Signature) != 0 || !validDigest(r.SourceSHA256) || !validDigest(r.SourceManifestSHA256) || !validDigest(r.BuildProfileSHA256) || r.SourceSizeBytes <= 0 || r.SourceSizeBytes > 10<<20 {
			return ErrInvalid
		}
		if duration > 5*time.Minute || r.Limits.MemoryMiB != 1024 || r.Limits.CPUMillis != 1000 || r.Limits.PIDs != 128 || r.Limits.TmpMiB != 64 || r.Limits.ScratchMiB != 1024 {
			return ErrInvalid
		}
	} else if !validDigest(r.Application.Digest) || duration > 60*time.Second || r.Limits.MemoryMiB < 128 || r.Limits.MemoryMiB > 512 || r.Limits.CPUMillis < 100 || r.Limits.CPUMillis > 1000 || r.Limits.PIDs != 64 || r.Limits.TmpMiB < 1 || r.Limits.TmpMiB > 64 || r.Limits.ScratchMiB != 0 {
		return ErrInvalid
	}
	return nil
}

func copyPinned(root *os.Root, digest, destination string, mode os.FileMode) error {
	if !validDigest(digest) {
		return ErrInvalid
	}
	st, e := root.Lstat(digest)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 || st.Size() > 2<<30 {
		return ErrUnqualified
	}
	src, e := root.Open(digest)
	if e != nil {
		return e
	}
	defer src.Close()
	// #nosec G304 -- destination is a fixed name inside the private jail
	dst, e := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if e != nil {
		return e
	}
	defer dst.Close()
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(dst, h), io.LimitReader(src, 2<<30+1))
	if e != nil || n > 2<<30 || hex.EncodeToString(h.Sum(nil)) != digest {
		return ErrUnqualified
	}
	return dst.Sync()
}

// prepare is private: only a signature/host-verified Supervisor can stage plans.
// Nothing is executed here, and failed staging removes only its fresh directory.
func prepare(assetRoot, workRoot string, r Request, q Qualification, uid, gid uint32, applicationRoot ...string) (p Plan, err error) {
	if uid == 0 || gid == 0 || !filepath.IsAbs(assetRoot) || !filepath.IsAbs(workRoot) {
		return p, ErrInvalid
	}
	root, err := os.OpenRoot(assetRoot)
	if err != nil {
		return p, err
	}
	defer root.Close()
	apps := root
	if r.Pool != "build" && len(applicationRoot) == 1 && applicationRoot[0] != "" {
		apps, err = os.OpenRoot(applicationRoot[0])
		if err != nil {
			return p, err
		}
		defer apps.Close()
	}
	if r.Pool != "build" {
		applicationInfo, e := apps.Lstat(r.Application.Digest)
		if e != nil || !applicationInfo.Mode().IsRegular() || applicationInfo.Size() > artifact.MaxArtifactBytes {
			return p, ErrUnqualified
		}
	}
	dir, err := os.MkdirTemp(workRoot, "sfn-microvm-")
	if err != nil {
		return p, err
	}
	p.Directory = dir
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	p.ID = uuid.NewString()
	p.Deadline = r.Limits.Deadline
	jail := filepath.Join(dir, "jails", "firecracker", p.ID, "root")
	if err = os.MkdirAll(jail, 0700); err != nil {
		return p, err
	}
	for _, a := range []struct {
		digest, name string
		mode         os.FileMode
	}{{q.FirecrackerSHA256, filepath.Join(dir, "firecracker"), 0500}, {q.JailerSHA256, filepath.Join(dir, "jailer"), 0500}, {q.GuestKernelSHA256, filepath.Join(jail, "kernel"), 0400}, {q.RootFSSHA256, filepath.Join(jail, "rootfs.ext4"), 0400}} {
		if err = copyPinned(root, a.digest, a.name, a.mode); err != nil {
			return p, err
		}
	}
	if r.Pool != "build" {
		disk := filepath.Join(jail, "application.drive")
		if err = copyPinned(apps, r.Application.Digest, disk, 0600); err != nil {
			return p, err
		}
		if err = artifact.SealDrive(disk, r.Application.Manifest, r.Application.Digest); err != nil {
			return p, err
		}
		if err = os.Chmod(disk, 0400); err != nil {
			return p, err
		}
	}
	// Build scratch is a fresh copy of an independently qualified empty ext4
	// image, never a reused workspace or tenant-selected host device.
	if r.Pool == "build" {
		st, e := root.Lstat(q.ScratchFSSHA256)
		if e != nil || !st.Mode().IsRegular() || st.Size() != int64(r.Limits.ScratchMiB)<<20 {
			return p, ErrUnqualified
		}
		if err = copyPinned(root, q.ScratchFSSHA256, filepath.Join(jail, "scratch.ext4"), 0600); err != nil {
			return p, err
		}
		if err = os.Chown(filepath.Join(jail, "scratch.ext4"), int(uid), int(gid)); err != nil {
			return p, err
		}
	}
	drives := driveConfiguration(r.Pool)
	bootArgs := kernelArguments(r)
	config := map[string]any{
		"boot-source":    map[string]any{"kernel_image_path": "/kernel", "boot_args": bootArgs},
		"drives":         drives,
		"machine-config": map[string]any{"vcpu_count": 1, "mem_size_mib": r.Limits.MemoryMiB, "smt": false},
		"vsock":          map[string]any{"guest_cid": 3, "uds_path": "/control.vsock"},
	}
	p.Config, err = json.Marshal(config)
	if err != nil {
		return p, err
	}
	configPath := filepath.Join(jail, "vm-config.json")
	if err = os.WriteFile(configPath, p.Config, 0400); err != nil {
		return p, err
	}
	// The jailer drops to this per-worker nonroot identity after setting its jail.
	// No network interfaces, host mounts or inherited environment exist. The
	// build-only writable drive is a fresh digest-verified private image copy.
	ownedFiles := []string{"kernel", "rootfs.ext4", "vm-config.json"}
	if r.Pool != "build" {
		ownedFiles = append(ownedFiles, "application.drive")
	}
	for _, name := range ownedFiles {
		if err = os.Chown(filepath.Join(jail, name), int(uid), int(gid)); err != nil {
			return p, err
		}
	}
	p.Executable = filepath.Join(dir, "jailer")
	// The VMM uses an immutable boot configuration. Guest messages use
	// control.vsock and teardown uses the supervised foreground process.
	p.Arguments = []string{"--id", p.ID, "--exec-file", filepath.Join(dir, "firecracker"), "--uid", strconv.FormatUint(uint64(uid), 10), "--gid", strconv.FormatUint(uint64(gid), 10), "--chroot-base-dir", filepath.Join(dir, "jails"), "--cgroup-version", "2", "--cgroup", "cpu.max=" + strconv.Itoa(r.Limits.CPUMillis*100) + " 100000", "--cgroup", "memory.max=" + strconv.Itoa(r.Limits.MemoryMiB<<20), "--cgroup", "pids.max=" + strconv.Itoa(r.Limits.PIDs), "--resource-limit", "no-file=256", "--", "--no-api", "--config-file", "/vm-config.json"}
	return p, nil
}

// Build source is streamed into guest scratch after authenticated admission; it
// is never represented as an executable application artifact or host mount.
// Guest init mounts devtmpfs itself. Automatic mounting by the kernel
// would make that mandatory mount fail with EBUSY before the agent starts.
func kernelArguments(r Request) string {
	return "reboot=k panic=1 pci=off root=/dev/vda ro devtmpfs.mount=0 init=/superso/init console=ttyS0 superso.pool=" + r.Pool + " superso.tmp_mib=" + strconv.Itoa(r.Limits.TmpMiB) + " superso.pids=" + strconv.Itoa(r.Limits.PIDs) + " superso.scratch_mib=" + strconv.Itoa(r.Limits.ScratchMiB)
}

func driveConfiguration(pool string) []map[string]any {
	drives := []map[string]any{{"drive_id": "rootfs", "path_on_host": "/rootfs.ext4", "is_root_device": true, "is_read_only": true}}
	if pool == "build" {
		return append(drives, map[string]any{"drive_id": "scratch", "path_on_host": "/scratch.ext4", "is_root_device": false, "is_read_only": false})
	}
	return append(drives, map[string]any{"drive_id": "application", "path_on_host": "/application.drive", "is_root_device": false, "is_read_only": true})
}
