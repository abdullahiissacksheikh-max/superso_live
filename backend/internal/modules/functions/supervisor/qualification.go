// Package supervisor implements a qualified-only microVM launch boundary.
// No receipt is shipped, no host execution fallback exists, and local tests use
// synthetic signed receipts and injected process/host fakes only.
package supervisor

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	goruntime "runtime"
	"time"
)

var ErrUnqualified = errors.New("functions microVM host/runtime is not qualified")

// ErrNotStarted reports that Start failed before any jailer or VM process was
// created (for example a host check or launch-plan failure). It also matches
// ErrUnqualified. Only this error lets a launcher record a NotStarted stop.
var ErrNotStarted error = notStarted{}

type notStarted struct{}

func (notStarted) Error() string        { return "functions microVM was never launched" }
func (notStarted) Is(target error) bool { return target == ErrUnqualified }

var ErrInvalid = errors.New("invalid functions sandbox configuration")

// Qualification is issued externally by independent operations/security review.
// Its signing key never resides on the worker. Flags in worker configuration
// cannot qualify a host; signature, host identity and exact digests must agree.
type Qualification struct {
	HostID            string    `json:"host_id"`
	OS                string    `json:"os"`
	Arch              string    `json:"arch"`
	Pool              string    `json:"pool"`
	RuntimeKey        string    `json:"runtime_key"`
	KernelRelease     string    `json:"kernel_release"`
	IssuedAt          time.Time `json:"issued_at"`
	ExpiresAt         time.Time `json:"expires_at"`
	EvidenceSHA256    string    `json:"evidence_sha256"`
	FirecrackerSHA256 string    `json:"firecracker_sha256"`
	JailerSHA256      string    `json:"jailer_sha256"`
	GuestKernelSHA256 string    `json:"guest_kernel_sha256"`
	RootFSSHA256      string    `json:"rootfs_sha256"`
	AdapterSHA256     string    `json:"adapter_sha256"`
	ScratchFSSHA256   string    `json:"scratch_fs_sha256,omitempty"`
	PassedGates       []string  `json:"passed_gates"`
}
type SignedQualification struct {
	Payload   []byte
	Signature []byte
}
type Host struct {
	ID, OS, Arch, KernelRelease string
	KVMUsable                   bool
}

func verifyQualification(s SignedQualification, key ed25519.PublicKey, h Host, now time.Time) (Qualification, error) {
	var q Qualification
	if len(s.Payload) == 0 || len(s.Payload) > 16<<10 || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, append([]byte("superso.functions.host-qualification/1\x00"), s.Payload...), s.Signature) {
		return q, ErrUnqualified
	}
	d := json.NewDecoder(bytes.NewReader(s.Payload))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil {
		return q, ErrUnqualified
	}
	canonical, e := json.Marshal(q)
	if e != nil || !bytes.Equal(canonical, s.Payload) {
		return q, ErrUnqualified
	}
	if h.OS != "linux" || !h.KVMUsable || q.HostID == "" || q.HostID != h.ID || q.OS != h.OS || q.Arch != h.Arch || q.KernelRelease == "" || q.KernelRelease != h.KernelRelease || q.IssuedAt.After(now) || !q.ExpiresAt.After(now) || q.ExpiresAt.Sub(q.IssuedAt) > 24*time.Hour || q.IssuedAt.IsZero() {
		return q, ErrUnqualified
	}
	if q.Pool != "build" && q.Pool != "execution" && q.Pool != "readiness" {
		return q, ErrUnqualified
	}
	if q.Arch != "amd64" && q.Arch != "arm64" {
		return q, ErrUnqualified
	}
	if !runtimeKey.MatchString(q.RuntimeKey) {
		return q, ErrUnqualified
	}
	for _, digest := range []string{q.EvidenceSHA256, q.FirecrackerSHA256, q.JailerSHA256, q.GuestKernelSHA256, q.RootFSSHA256, q.AdapterSHA256} {
		if !validDigest(digest) {
			return q, ErrUnqualified
		}
	}
	if (q.Pool == "build" && !validDigest(q.ScratchFSSHA256)) || (q.Pool != "build" && q.ScratchFSSHA256 != "") {
		return q, ErrUnqualified
	}
	for _, gate := range []string{"OP01", "OP02", "OP03", "OP04", "OP05", "OP06", "OP07", "OP08", "OP09"} {
		found := false
		for _, g := range q.PassedGates {
			if g == gate {
				found = true
			}
		}
		if !found {
			return q, ErrUnqualified
		}
	}
	return q, nil
}

// ProbeLocal reads only the explicit worker host identity and kernel release;
// no credentials, network targets or production configuration are discovered.
func ProbeLocal() (Host, error) {
	h := Host{OS: goruntime.GOOS, Arch: goruntime.GOARCH}
	if h.OS != "linux" {
		return h, ErrUnqualified
	}
	id, e := os.ReadFile("/etc/machine-id")
	if e != nil {
		return h, ErrUnqualified
	}
	fingerprint := sha256.Sum256(bytes.TrimSpace(id))
	h.ID = hex.EncodeToString(fingerprint[:])
	release, e := os.ReadFile("/proc/sys/kernel/osrelease")
	if e != nil {
		return h, ErrUnqualified
	}
	h.KernelRelease = string(bytes.TrimSpace(release))
	f, e := os.OpenFile("/dev/kvm", os.O_RDWR, 0)
	if e != nil {
		return h, ErrUnqualified
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Mode()&os.ModeDevice == 0 {
		return h, ErrUnqualified
	}
	h.KVMUsable = true // Access prerequisite only; signed OP01 corpus proves usability.
	return h, nil
}
