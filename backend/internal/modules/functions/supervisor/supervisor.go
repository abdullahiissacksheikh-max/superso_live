package supervisor

import (
	"context"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"time"

	"superso.io/core/internal/modules/functions/artifact"
)

type Config struct {
	Stage               string // From the signed pool approval.
	LauncherUID         uint32 // approved worker peer, distinct from the VMM uid
	ApplicationRoot     string
	CurrentLeaseGuard   CurrentLeaseGuard
	AssetRoot, WorkRoot string
	UID, GID            uint32
	QualificationKey    ed25519.PublicKey
	ArtifactKeys        map[string]ed25519.PublicKey
}
type Supervisor struct {
	config Config
	probe  func() (Host, error)
	launch func(context.Context, Plan) (Observation, error)
	now    func() time.Time
}
type Observation struct {
	StartedAt, FinishedAt time.Time
	Logs                  []byte
	LogsTruncated         bool
}

func New(c Config) (*Supervisor, error) {
	if !hasLeaseGuard(c.CurrentLeaseGuard) || !filepath.IsAbs(c.AssetRoot) || !filepath.IsAbs(c.WorkRoot) || c.UID == 0 || c.GID == 0 || len(c.QualificationKey) != ed25519.PublicKeySize || len(c.ArtifactKeys) == 0 {
		return nil, ErrInvalid
	}
	// Do not retain mutable key maps/slices supplied by calling configuration code.
	c.QualificationKey = append(ed25519.PublicKey(nil), c.QualificationKey...)
	keys := map[string]ed25519.PublicKey{}
	for id, key := range c.ArtifactKeys {
		if id == "" || len(key) != ed25519.PublicKeySize {
			return nil, ErrInvalid
		}
		keys[id] = append(ed25519.PublicKey(nil), key...)
	}
	c.ArtifactKeys = keys
	for _, dir := range []string{c.AssetRoot, c.WorkRoot} {
		st, e := os.Lstat(dir)
		if e != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
			return nil, ErrInvalid
		}
	}
	return &Supervisor{config: c, probe: func() (Host, error) {
		if !hostLayout(c) {
			return Host{}, ErrUnqualified
		}
		return ProbeLocal()
	}, launch: launchNative, now: time.Now}, nil
}

// Run supervises one fresh microVM process; it does not claim an invocation
// result. The qualified guest control-agent must separately exchange and verify
// framed input/output, fence broker capabilities and persist trusted completion.
// No lease credentials or tenant secrets are copied into arguments/environment.
func (s *Supervisor) Run(ctx context.Context, receipt SignedQualification, r Request) (Observation, error) {
	var out Observation
	if s == nil || !hasLeaseGuard(s.config.CurrentLeaseGuard) {
		return out, ErrUnqualified
	}
	r = freezeRequest(r)
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	host, e := s.probe()
	if e != nil {
		return out, ErrUnqualified
	}
	q, e := verifyQualification(receipt, s.config.QualificationKey, host, s.now())
	if e != nil {
		return out, e
	}
	if e = validateRequest(r, q, s.now()); e != nil {
		return out, e
	}
	if r.Pool != "build" {
		key, ok := s.config.ArtifactKeys[r.Application.KeyID]
		if !ok {
			return out, ErrUnqualified
		}
		if e = artifact.Verify(r.Application.Manifest, r.Application.Digest, r.Application.KeyID, r.Application.Signature, key); e != nil {
			return out, ErrUnqualified
		}
		m, e := artifact.ParseManifest(r.Application.Manifest)
		if e != nil {
			return out, ErrUnqualified
		}
		if m.ProjectID != r.ProjectID.String() || m.FunctionID != r.FunctionID.String() || m.SourceID != r.SourceID.String() || m.BuildID != r.BuildID.String() || m.Environment != r.Environment || m.RuntimeID != q.RuntimeKey || m.OS != "linux" || m.Arch != q.Arch || m.RuntimeImageDigest != q.RootFSSHA256 || m.AdapterDigest != q.AdapterSHA256 {
			return out, ErrUnqualified
		}
	}
	if r.Limits.Deadline.After(q.ExpiresAt) {
		return out, ErrUnqualified
	}
	// A qualified host ticket does not authorize random job/source identifiers.
	runCtx, cancel := context.WithDeadline(ctx, r.Limits.Deadline)
	defer cancel()
	binding := launchBinding(r, q)
	if e = s.config.CurrentLeaseGuard.CheckCurrent(runCtx, binding); e != nil || runCtx.Err() != nil {
		return out, ErrUnqualified
	}
	p, e := prepare(s.config.AssetRoot, s.config.WorkRoot, r, q, s.config.UID, s.config.GID, s.config.ApplicationRoot)
	if e != nil {
		return out, e
	}
	retain := false
	p.retain = &retain
	defer func() {
		if !retain {
			_ = os.RemoveAll(p.Directory)
		}
	}()
	if !r.Limits.Deadline.After(s.now()) {
		return out, context.DeadlineExceeded
	}
	// Revalidate receipt expiry immediately before launching; expensive copy time
	// must not let an expired or stale ticket authorize a new guest.
	if _, e = verifyQualification(receipt, s.config.QualificationKey, host, s.now()); e != nil {
		return out, e
	}
	if e = s.config.CurrentLeaseGuard.CheckCurrent(runCtx, binding); e != nil || runCtx.Err() != nil {
		return out, ErrUnqualified
	}
	p.stage = s.config.Stage
	p.launcherUID, p.limits = s.config.LauncherUID, r.Limits
	out, e = s.launch(runCtx, p)
	if runCtx.Err() != nil {
		return out, runCtx.Err()
	}
	if e != nil {
		return out, errors.New("functions isolated supervisor process failed")
	}
	return out, nil
}
