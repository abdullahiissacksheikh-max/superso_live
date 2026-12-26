// Package artifactchain is the host supervisor and receipt publisher for the
// artifact review chain (intake → workload → scan → verify → manifest →
// observe → publish). It treats every pending directory as hostile, holds no
// signing seed (systemd LoadCredential reads them in PID 1), runs one chain
// at a time and removes everything afterwards.
package artifactchain

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"time"

	"superso.io/core/internal/modules/functions/artifact"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

var ErrRefused = errors.New("artifact chain refused")

// Roles in order, with the EXACT staging unit names the binaries read under
// /run/credentials/<unit>/ and the credential files each one requires.
// Other stages use StageRoles.
type Role struct {
	Name, Unit string
	Inputs     []string // chain outputs passed as credentials
	Static     []string // operator files passed as credentials (config, seed, ...)
	Output     string   // file the stdout becomes ("" = the observer envelope)
}

var Roles = []Role{
	{"workload", "superso-artifact-workload.service", []string{"request.json"}, []string{"config.json", "reviewer.seed"}, "workload.json"},
	{"scan", "superso-artifact-scan.service", []string{"workload.json"}, []string{"config.json", "scanner.seed"}, "scan.json"},
	{"verify", "superso-artifact-verify.service", []string{"workload.json", "scan.json", "object.json"}, []string{"config.json", "verifier.seed"}, "verification.json"},
	{"manifest", "superso-artifact-manifest.service", []string{"workload.json", "scan.json", "object.json", "verification.json"}, []string{"config.json", "manifest.seed"}, "review.json"},
	{"observe", "superso-artifact-observe.service", []string{"workload.json", "scan.json", "object.json", "verification.json", "review.json"}, []string{"config.json", "observer.json", "observer.seed"}, ""},
}

// UnitName returns the transient unit name of a fixed role for a supervisor
// Stage. Absent ("") is the previous staging deployment and keeps the
// unscoped superso-artifact-<role>.service. A set Stage (staging,
// development or production) always gets
// superso-artifact-<role>-<stage>.service, the stage-scoped name the
// binaries bind to their signed config Stage. Anything else is refused.
func UnitName(role, stage string) (string, bool) {
	switch role {
	case "workload", "scan", "verify", "manifest", "observe":
	default:
		return "", false
	}
	switch stage {
	case "":
		return "superso-artifact-" + role + ".service", true
	case "staging", "development", "production":
		return "superso-artifact-" + role + "-" + stage + ".service", true
	}
	return "", false
}

// EffectiveStage is the deployment stage a supervisor Stage serves.
func EffectiveStage(stage string) string {
	if stage == "" {
		return "staging"
	}
	return stage
}

// StageRoles returns Roles with stage's unit names. Same fixed role set,
// inputs and credentials; only the unit names differ.
func StageRoles(stage string) ([]Role, error) {
	out := make([]Role, len(Roles))
	for i, r := range Roles {
		u, ok := UnitName(r.Name, stage)
		if !ok {
			return nil, ErrRefused
		}
		r.Unit = u
		out[i] = r
	}
	return out, nil
}

// Runner runs one role as its own transient unit with exactly these
// credentials (name → absolute path) and stdin; it returns stdout.
type Runner interface {
	Run(ctx context.Context, r Role, credentials map[string]string, stdin io.Reader) ([]byte, error)
	// Reset stops the exact transient unit and waits until it is gone (S3).
	Reset(ctx context.Context, unit string) error
}

// IsPending: only intake-completed pending-<64 hex> directories are ours.
// Everything else (e.g. the intake's live .incoming-*) is ignored and NEVER
// deleted (S1).
func IsPending(name string) bool { return pendingName.MatchString(name) }

type Config struct {
	Deployment string
	Stage      string // "" = unscoped staging names; set = stage-scoped names (StageRoles)
	// StaticFiles[role][name] = absolute operator path (config.json, seeds, observer.json).
	StaticFiles map[string]map[string]string
	Observer    ed25519.PublicKey // artifact observer public key (== intake.json Observer)
	MaxEntries  int               // per archive; refused EARLY with a clear error (P1)
	// MaxScanBytes bounds what clamd will scan: both archives plus their REAL
	// unpacked bytes (declared ZIP sizes are untrusted). Measured ~4.5 MiB/s
	// for incompressible data on the VM; provisional 60 MiB, final value after
	// measuring on the VDS.
	MaxScanBytes int64
	ChainBudget  time.Duration // whole chain, < intake's 38 s window
	// RecordsGID is the policy authority's group (S13). The records copy is
	// fchown'ed to it and checked; the supervisor is root, so without this the
	// copy would be root:root 0640 and unreadable by the authority.
	RecordsGID uint32
}

type Pending struct {
	ID       string
	Request  sp.ReviewRequest
	Binding  string // sha256(json(Identity)): the artifact-review binding
	Source   int64
	Artifact int64
}

var pendingName = regexp.MustCompile(`^pending-[0-9a-f]{64}$`)

func digest(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Inspect validates one pending directory as hostile input: exact name, a
// real directory, exactly {input, object.json, request.json} as regular files
// (no symlinks), bounded sizes, input length == declared source + artifact,
// live identity deadline, and archive entry counts within MaxEntries.
func Inspect(spool *os.Root, name string, c Config, now time.Time) (Pending, error) {
	var p Pending
	if !pendingName.MatchString(name) {
		return p, ErrRefused
	}
	st, e := spool.Lstat(name)
	if e != nil || !st.IsDir() || st.Mode()&fs.ModeSymlink != 0 {
		return p, ErrRefused
	}
	dir, e := spool.Open(name)
	if e != nil {
		return p, ErrRefused
	}
	entries, e := dir.ReadDir(8)
	dir.Close()
	if e != nil || len(entries) != 3 {
		return p, ErrRefused
	}
	limits := map[string]int64{"input": artifact.MaxSourceBytes + artifact.MaxArtifactBytes, "object.json": 1 << 20, "request.json": 256 << 10}
	for _, ent := range entries {
		max, ok := limits[ent.Name()]
		if !ok {
			return p, ErrRefused
		}
		fi, e := spool.Lstat(name + "/" + ent.Name())
		if e != nil || !fi.Mode().IsRegular() || fi.Size() < 1 || fi.Size() > max {
			return p, ErrRefused
		}
	}
	raw, e := spool.ReadFile(name + "/request.json")
	if e != nil {
		return p, ErrRefused
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&p.Request) != nil || p.Request.Deployment.String() != c.Deployment {
		return p, ErrRefused
	}
	i := p.Request.Identity
	p.Source, p.Artifact = p.Request.SourceBytes, i.SizeBytes
	in, _ := spool.Lstat(name + "/input")
	if p.Source < 1 || p.Source > artifact.MaxSourceBytes || p.Artifact < 1 || p.Artifact > artifact.MaxArtifactBytes ||
		in.Size() != p.Source+p.Artifact || !i.Deadline.After(now) {
		return p, ErrRefused
	}
	f, e := spool.Open(name + "/input")
	if e != nil {
		return p, ErrRefused
	}
	defer f.Close()
	if c.MaxScanBytes <= 0 {
		return p, ErrRefused
	}
	total := p.Source + p.Artifact // clamd scans each archive whole...
	for _, seg := range [][2]int64{{0, p.Source}, {p.Source, p.Artifact}} {
		z, e := zip.NewReader(io.NewSectionReader(f, seg[0], seg[1]), seg[1])
		if e != nil {
			return p, ErrRefused
		}
		if c.MaxEntries > 0 && len(z.File) > c.MaxEntries {
			return p, fmt.Errorf("%w: archive has %d entries, limit %d", ErrRefused, len(z.File), c.MaxEntries)
		}
		for _, zf := range z.File { // ...and then every file: count REAL unpacked bytes
			if total > c.MaxScanBytes {
				break
			}
			r, e := zf.Open()
			if e != nil {
				return p, ErrRefused
			}
			n, e := io.Copy(io.Discard, io.LimitReader(r, c.MaxScanBytes-total+1))
			r.Close()
			total += n
			if e != nil && total <= c.MaxScanBytes {
				return p, ErrRefused
			}
		}
		if total > c.MaxScanBytes {
			return p, fmt.Errorf("%w: scan volume exceeds %d bytes (archives plus unpacked files)", ErrRefused, c.MaxScanBytes)
		}
	}
	p.ID, p.Binding = strings.TrimPrefix(name, "pending-"), digest(i)
	return p, nil
}

// Run executes the chain for one inspected pending directory. work is a
// fresh root-only directory that is removed afterwards by the caller.
func Run(ctx context.Context, run Runner, c Config, spool *os.Root, p Pending, work *os.Root, workPath, spoolPath string) ([]byte, error) {
	if c.ChainBudget <= 0 || c.ChainBudget > 30*time.Second {
		return nil, ErrRefused
	}
	ctx, cancel := context.WithTimeout(ctx, c.ChainBudget)
	defer cancel()
	for _, n := range []string{"request.json", "object.json"} {
		b, e := spool.ReadFile("pending-" + p.ID + "/" + n)
		if e != nil || work.WriteFile(n, b, 0o400) != nil {
			return nil, ErrRefused
		}
	}
	roles, e := StageRoles(c.Stage)
	if e != nil {
		return nil, ErrRefused
	}
	var envelope []byte
	for _, r := range roles {
		creds := map[string]string{}
		for _, n := range r.Inputs {
			creds[n] = workPath + "/" + n
		}
		for _, n := range r.Static {
			path, ok := c.StaticFiles[r.Name][n]
			if !ok || !strings.HasPrefix(path, "/") {
				return nil, ErrRefused
			}
			creds[n] = path
		}
		in, e := spool.Open("pending-" + p.ID + "/input")
		if e != nil {
			return nil, ErrRefused
		}
		out, e := run.Run(ctx, r, creds, io.LimitReader(in, p.Source+p.Artifact))
		in.Close()
		if e != nil || len(out) == 0 || len(out) > 1<<20 || ctx.Err() != nil {
			return nil, ErrRefused // any error, timeout or empty output denies
		}
		if r.Output == "" {
			envelope = out
		} else if work.WriteFile(r.Output, out, 0o400) != nil {
			return nil, ErrRefused
		}
	}
	return envelope, nil
}

// Verify checks the observer envelope BEFORE anything is published (P4).
func Verify(c Config, p Pending, envelope []byte, now time.Time) (string, error) {
	var env sp.Envelope
	d := json.NewDecoder(bytes.NewReader(envelope))
	d.DisallowUnknownFields()
	if len(envelope) > 32<<10 || d.Decode(&env) != nil || len(c.Observer) != ed25519.PublicKeySize {
		return "", ErrRefused
	}
	s := env.Statement
	body, e := json.Marshal(s)
	canonical, e2 := json.Marshal(env)
	t := now.Unix()
	if e != nil || e2 != nil || !bytes.Equal(canonical, envelope) || s.Purpose != "artifact-review" || s.Deployment != c.Deployment ||
		s.Binding != p.Binding || s.Challenge != "" || s.Issued <= 0 || s.Issued > t || s.Expires <= t || s.Expires-s.Issued > 60 ||
		s.Expires > p.Request.Identity.Deadline.Unix() || // the intake's own rule (S6): never publish what it would refuse
		!ed25519.Verify(c.Observer, append([]byte(sp.Domain), body...), env.Signature) {
		return "", ErrRefused
	}
	return "artifact-review-" + s.Binding + ".json", nil
}

// Publish installs the verified envelope in BOTH the authority store and the
// intake's read-only proofs view. If either write fails, neither copy stays.
func Publish(records, proofs *os.Root, name string, envelope []byte, recordsGID uint32) error {
	if recordsGID == 0 {
		return ErrRefused // never root:root: the authority could not read it (S13)
	}
	if err := install(records, name, envelope, 0o640, int(recordsGID)); err != nil {
		return ErrRefused
	}
	// The intake (its own UID) must read the proofs copy; it holds only a
	// public signed statement and is never writable by others.
	if err := install(proofs, name, envelope, 0o644, -1); err != nil {
		_ = records.Remove(name)
		return ErrRefused
	}
	return nil
}

// install writes b as name (temp + fsync + rename). gid >= 0 sets and checks
// the file's group before it becomes visible under its final name.
func install(root *os.Root, name string, b []byte, mode os.FileMode, gid int) error {
	nonce := make([]byte, 8)
	if _, e := rand.Read(nonce); e != nil {
		return e
	}
	tmp := ".publish-" + hex.EncodeToString(nonce)
	f, e := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if e != nil {
		return e
	}
	defer root.Remove(tmp)
	_, we := f.Write(b)
	he := f.Chmod(mode) // independent of the process umask
	var ge error
	if gid >= 0 {
		if ge = f.Chown(-1, gid); ge == nil {
			ge = checkOwner(f, mode, uint32(gid))
		}
	}
	se := f.Sync()
	ce := f.Close()
	if we != nil || he != nil || ge != nil || se != nil || ce != nil {
		return errors.New("write")
	}
	if e := root.Rename(tmp, name); e != nil {
		return e
	}
	if dir, e := root.Open("."); e == nil {
		_ = dir.Sync()
		dir.Close()
	}
	return nil
}
