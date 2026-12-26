package supervisorproof

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/broker"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/persistence"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// Policy verifies independent, time-limited decisions. It cannot mint scanner,
// artifact, readiness, gateway or build signatures. Those signatures are
// separately checked by the native services using their own key sets.
type Policy struct {
	ReviewTransport     *ReviewTransport
	ReviewSocket        string // empty = ReviewSocket (staging default)
	BrokerEvidence      *Authority
	ArtifactReviews     bool
	ReadinessEvidence   *Authority
	DocumentEvents      bool
	Proof               *Authority
	DB                  *sql.DB
	Stage               string
	ConfigurationDigest string
	Wrapping            map[string][]byte
}

func (p *Policy) Database() *sql.DB { return p.DB }

// Server and Port describe PostgreSQL as observed by SQL, even through a pooler.
// The API validates its configured staging destination before opening the pool.
type ControlScope struct {
	Stage, ConfigSHA256, Database, Role, Server string
	Port                                        int
}

func (p *Policy) CheckWorkerControl(ctx context.Context, db *sql.DB) error {
	if db == nil || p.DB != db || p.Stage != "development" && p.Stage != "staging" && p.Stage != "production" {
		return w.ErrUnavailable
	}
	s := ControlScope{Stage: p.Stage, ConfigSHA256: p.ConfigurationDigest}
	if db.QueryRowContext(ctx, "SELECT current_database(),current_user,coalesce(host(inet_server_addr()),'local'),coalesce(inet_server_port(),0)").Scan(&s.Database, &s.Role, &s.Server, &s.Port) != nil {
		return w.ErrUnavailable
	}
	return p.Proof.allow(ctx, "control", s)
}
func (p *Policy) Qualify(ctx context.Context, tx *sql.Tx, principal execution.Principal, d execution.DeploymentAuthority) error {
	var until time.Time
	deadline := d.DeadlineAt
	d.DeadlineAt = time.Time{}
	if tx == nil || deadline.IsZero() || p.Proof.read(ctx, "invocation", []any{principal, d}, &until) != nil || until.Before(deadline) || !until.After(time.Now()) {
		return w.ErrUnavailable
	}
	return nil
}
func (p *Policy) AllowAssignmentArtifact(ctx context.Context, tx *sql.Tx, peer w.Peer, j w.Job, l w.Lease, id string) error {
	b, err := physical(peer, j, l)
	if err != nil || tx == nil {
		return w.ErrUnavailable
	}
	return p.Proof.allow(ctx, "assignment", []any{b, id})
}
func (p *Policy) Activate(ctx context.Context, tx *sql.Tx, s persistence.Scope, function, deployment uuid.UUID) (bool, error) {
	var decision struct{ Approved, RevokeExisting bool }
	if tx == nil || p.Proof.read(ctx, "activate", []any{s, function, deployment}, &decision) != nil || !decision.Approved {
		return false, w.ErrUnavailable
	}
	return decision.RevokeExisting, nil
}
func (p *Policy) Grants(ctx context.Context, tx *sql.Tx, principal management.Principal, env string, grants []management.Grant) error {
	if tx == nil {
		return w.ErrUnavailable
	}
	return p.Proof.allow(ctx, "grants", []any{principal, env, grants})
}
func (p *Policy) Validate(ctx context.Context, tx *sql.Tx, c deployments.Candidate) (out deployments.Signed, err error) {
	if tx == nil {
		return out, w.ErrUnavailable
	}
	err = p.Proof.read(ctx, "readiness-profile", c, &out)
	return
}
func (p *Policy) Commit(ctx context.Context, tx *sql.Tx, peer w.Peer, j w.Job, l w.Lease, f w.Finish) (w.SuccessAccounting, error) {
	b, e := physical(peer, j, l)
	if e != nil || tx == nil || j.Kind != "readiness" || f.Outcome != "succeeded" || f.ProtocolValid == nil || !*f.ProtocolValid || j.ReadinessProfile == nil {
		return w.SuccessAccounting{}, w.ErrUnavailable
	}
	if p.ReadinessEvidence != nil {
		if p.ReadinessEvidence.allow(ctx, "launcher-readiness", b) != nil {
			return w.SuccessAccounting{}, w.ErrUnavailable
		}
		return w.SuccessAccounting{}, p.Proof.allow(ctx, "readiness-release", b)
	}
	return w.SuccessAccounting{}, p.Proof.allow(ctx, "readiness-complete", b)
}
func (p *Policy) Attest(ctx context.Context, r bp.Runtime) (out bp.Signed, err error) {
	err = p.Proof.read(ctx, "build", r, &out)
	return
}
func (p *Policy) Scan(ctx context.Context, tx *sql.Tx, s ac.Scope, obj accounting.Object, i ac.Inspection) (out bp.Signed, err error) {
	if tx == nil || ac.CheckCurrent(ctx, tx, s) != nil {
		return out, w.ErrUnavailable
	}
	s.Lease.LeaseToken = ""
	if p.ArtifactReviews {
		err = p.review(ctx, s, obj, i, nil, nil, &out)
		return
	}
	err = p.Proof.read(ctx, "artifact-scan", []any{s, obj, i}, &out)
	return
}
func (p *Policy) Seal(ctx context.Context, tx *sql.Tx, s ac.Scope, obj accounting.Object, i ac.Inspection, a, b bp.Signed) (out bp.ArtifactCandidate, err error) {
	if tx == nil || ac.CheckCurrent(ctx, tx, s) != nil {
		return out, w.ErrUnavailable
	}
	s.Lease.LeaseToken = ""
	if p.ArtifactReviews {
		var seal ArtifactSeal
		if err = p.review(ctx, s, obj, i, &a, &b, &seal); err != nil {
			return
		}
		// The issuer never sees the manifest or encrypted custody receipt.
		// W05 verifies all three original signatures against these exact bytes.
		out = bp.ArtifactCandidate{Verification: seal.Verification, Manifest: bytes.Clone(i.Manifest), ManifestKeyID: seal.ManifestKeyID, ManifestSignature: seal.ManifestSignature, ObjectReceipt: b}
		return
	}
	err = p.Proof.read(ctx, "artifact-seal", []any{s, obj, i, a, b}, &out)
	return
}
func (p *Policy) AllowInputMAC(ctx context.Context, tx *sql.Tx, s execution.InputScope, id string) error {
	if tx == nil {
		return w.ErrUnavailable
	}
	return p.Proof.allow(ctx, "input-mac", []any{s, id})
}
func (p *Policy) Retained(ctx context.Context, id string) ([]byte, error) {
	if len(p.Wrapping[id]) != 32 || p.Proof.allow(ctx, "wrapping", id) != nil {
		return nil, w.ErrUnavailable
	}
	return bytes.Clone(p.Wrapping[id]), nil
}

type LeasePolicy struct {
	Proof   *Authority
	Purpose string
}

func (p LeasePolicy) Validate(ctx context.Context, tx *sql.Tx, s workerlogs.Scope) (string, error) {
	var identity string
	s.Lease.LeaseToken = ""
	if tx == nil || p.Proof.read(ctx, p.Purpose, s, &identity) != nil {
		return "", w.ErrUnavailable
	}
	raw, err := hex.DecodeString(identity)
	if err != nil || len(raw) != 32 || hex.EncodeToString(raw) != identity {
		return "", w.ErrUnavailable
	}
	return identity, nil
}

type CapabilityKeys struct{ Proof *Authority }

func (p CapabilityKeys) Allow(ctx context.Context, id, purpose string) error {
	return p.Proof.allow(ctx, "capability-key", []string{id, purpose})
}
func (p *Policy) Allow(ctx context.Context, tx *sql.Tx, s broker.Scope, id string) error {
	if tx == nil {
		return w.ErrUnavailable
	}
	s.Lease.LeaseToken = ""
	if p.BrokerEvidence != nil {
		b, e := p.brokerBinding(ctx, tx, s, s.Claims.ConfigurationSHA256, id, "broker-fingerprint")
		if e != nil {
			return e
		}
		return p.Proof.allow(ctx, "broker-fingerprint", b)
	}
	return p.Proof.allow(ctx, "operation-key", []any{s, id})
}
func (p *Policy) Snapshot(ctx context.Context, tx *sql.Tx, s broker.Scope, c management.ConfigurationCreate) (out broker.PolicySnapshot, err error) {
	if tx == nil {
		return out, w.ErrUnavailable
	}
	s.Lease.LeaseToken = ""
	if p.BrokerEvidence != nil {
		h, e := digest(c)
		if e != nil {
			return out, e
		}
		b, e := p.brokerBinding(ctx, tx, s, h, "", "broker-profile")
		if e != nil {
			return out, e
		}
		err = p.Proof.read(ctx, "broker-profile", b, &out)
		return
	}
	err = p.Proof.read(ctx, "broker", []any{s, c}, &out)
	return
}
