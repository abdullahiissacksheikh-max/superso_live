// Package launch signs per-lease guest input from native custody. The worker
// never receives signing material. Only a live mTLS-authorized job can issue.
package launch

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildpolicy"
	g "superso.io/core/internal/modules/functions/guestbridge"
	fn "superso.io/core/internal/modules/functions/runtime"
	s "superso.io/core/internal/modules/functions/supervisor"
	w "superso.io/core/internal/modules/functions/workerengine"
	"time"
)

type Packet struct {
	// Private launch channel only, never a guest request or an observation.
	// Omitted for secret-bearing configurations and for legacy packets.
	LogVariables map[string]string  `json:"log_variables,omitempty"`
	Seal         []byte             `json:"seal"`
	Request      s.Request          `json:"launch"`
	Signed       g.SignedAssignment `json:"assignment"`
	// LeaseExpiresAt is the lease expiry at issuance, covered by Seal (N1).
	// The launcher refuses a packet whose sealed lease expiry has passed, so
	// a packet cannot start a guest after the lease it was issued under
	// expired, whatever the database later says about that lease.
	LeaseExpiresAt time.Time `json:"lease_expires_at"`
}

// LeaseLive reports whether the sealed lease expiry is set and still ahead of
// now. Call it on a Verify-ed packet immediately before any launch step.
func (p Packet) LeaseLive(now time.Time) bool {
	return !p.LeaseExpiresAt.IsZero() && now.Before(p.LeaseExpiresAt)
}

type Issuer struct {
	BuildBootAuthority    ed25519.PublicKey
	BuildPolicySignatures map[string][]byte
	Engine                *w.Store
	KeyID                 string
	Key                   ed25519.PrivateKey
}

func (i *Issuer) Issue(ctx context.Context, p w.Peer, id uuid.UUID, proof w.Proof) (Packet, error) {
	if i == nil || i.Engine == nil || i.KeyID == "" || len(i.Key) != ed25519.PrivateKeySize {
		return Packet{}, w.ErrUnavailable
	}
	a, e := i.Engine.Assignment(ctx, p, id, proof)
	if e != nil {
		return Packet{}, e
	}
	defer clear(a.Input)
	var out Packet
	e = i.Engine.WithAuthority(ctx, p, id, proof, func(ctx context.Context, tx *sql.Tx, j w.Job, l w.Lease) error {
		if j.Kind != p.Pool || j.ID != id || j.SourceID == nil || j.BuildID == nil || a.JobID != j.ID || a.Kind != j.Kind || a.Runtime.ID != j.RuntimeKey || j.ProjectID != a.Context.ProjectID || j.FunctionID != a.Context.FunctionID || j.Environment != a.Context.Environment || l.LeaseID != proof.LeaseID || l.Generation != proof.Generation {
			return w.ErrStale
		}
		var source []byte
		r := s.Request{JobID: id, LeaseID: l.LeaseID, Generation: l.Generation, PolicyEpoch: j.PolicyEpoch, SourceID: *j.SourceID, BuildID: *j.BuildID, ProjectID: j.ProjectID, FunctionID: j.FunctionID, RuntimeKey: j.RuntimeKey, Environment: j.Environment, Pool: j.Kind}
		physical, err := w.PhysicalDigest(p, j, l)
		if err != nil {
			return err
		}
		r.PhysicalSHA256 = physical
		r.MaxDurationMS = 300000
		if tx.QueryRowContext(ctx, `SELECT o.sha256,o.size_bytes,s.manifest FROM functions_sources s JOIN functions_objects o ON s.object_id=o.id AND (s.project_id,s.environment)=(o.project_id,o.environment) WHERE s.id=$1 AND s.project_id=$2 AND s.environment=$3 AND s.function_id=$4 AND s.state='validated' AND o.kind='source' FOR SHARE OF s,o`, r.SourceID, j.ProjectID, j.Environment, j.FunctionID).Scan(&r.SourceSHA256, &r.SourceSizeBytes, &source) != nil {
			return w.ErrUnavailable
		}
		m, err := fn.ValidateManifest(source, j.Runtime.Language, j.RuntimeKey)
		if err != nil {
			return w.ErrUnavailable
		}
		manifest, _ := json.Marshal(m)
		r.SourceManifestSHA256 = artifact.Digest(manifest)
		b := g.Binding{JobID: id, LeaseID: l.LeaseID, SourceID: r.SourceID, BuildID: r.BuildID, Generation: l.Generation, Kind: j.Kind, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, RuntimeKey: j.RuntimeKey, ImageSHA256: j.Runtime.ImageDigest, AdapterSHA256: j.Runtime.AdapterDigest, Deadline: l.DeadlineAt, DeploymentID: j.DeploymentID, ExecutionID: j.ExecutionID, ExecutionAttemptID: l.ExecutionAttemptID}
		var request any
		var detached *buildpolicy.Policy
		var variables map[string]string
		if j.Kind == "build" {
			if j.BuildProfile == nil || a.ManifestSHA256 != r.SourceManifestSHA256 {
				return w.ErrUnavailable
			}
			policy := j.BuildProfile.Policy.Offline
			detached = &policy
			b.BuilderSHA256 = policy.BuilderSHA256
			b.ImageSHA256 = policy.BuildRootSHA256
			r.BuildProfileSHA256 = j.BuildProfileDigest
			r.Limits = s.Limits{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128, TmpMiB: 64, ScratchMiB: 1024, Deadline: b.Deadline}
			request = fn.BuildRequest{Protocol: fn.Protocol, JobID: id, LeaseID: l.LeaseID, SourceID: r.SourceID, BuildID: r.BuildID, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, RuntimeID: j.RuntimeKey, Language: j.Runtime.Language, SourceSHA256: r.SourceSHA256, SourceManifestSHA256: r.SourceManifestSHA256, BuildProfileSHA256: j.BuildProfile.Policy.Runtime.ProfileSHA256, ImageSHA256: j.Runtime.ImageDigest, AdapterSHA256: b.AdapterSHA256, DeadlineAt: b.Deadline, SourceSizeBytes: r.SourceSizeBytes, Manifest: manifest, BudgetSchema: policy.BudgetSchema, Resources: fn.BuildResources{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128, TmpMiB: 64, ScratchMiB: 1024, DeadlineSeconds: 300, ArtifactBytes: 100 << 20, LogBytes: 1 << 20, StorageBytes: 101 << 20}}
		} else {
			if a.Configuration == nil || j.DeploymentID == nil || j.VersionID == nil || j.ArtifactID == nil {
				return w.ErrUnavailable
			}
			app := &r.Application
			if tx.QueryRowContext(ctx, `SELECT v.signed_manifest,v.manifest_signature,v.manifest_key_id,o.sha256 FROM functions_versions v JOIN functions_objects o ON v.object_id=o.id AND (v.project_id,v.environment)=(o.project_id,o.environment) WHERE v.id=$1 AND v.project_id=$2 AND v.environment=$3 AND v.function_id=$4 AND o.id=$5 AND o.kind='artifact' AND o.state='verified' FOR SHARE OF v,o`, j.VersionID, j.ProjectID, j.Environment, j.FunctionID, j.ArtifactID).Scan(&app.Manifest, &app.Signature, &app.KeyID, &app.Digest) != nil || artifact.Digest(app.Manifest) != a.ManifestSHA256 {
				return w.ErrUnavailable
			}
			b.ApplicationSHA256 = app.Digest
			lim := a.Configuration.Limits
			r.MaxDurationMS = int64(lim.DeadlineSeconds) * 1000
			r.Limits = s.Limits{MemoryMiB: lim.MemoryMiB, CPUMillis: lim.CPUMillis, PIDs: 64, TmpMiB: lim.TmpMiB, Deadline: b.Deadline}
			if j.Kind == "readiness" {
				request = fn.ReadinessRequest{Protocol: fn.Protocol, JobID: id, LeaseID: l.LeaseID, DeadlineAt: b.Deadline, Input: json.RawMessage("null"), Context: fn.ReadinessContext{ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, DeploymentID: *j.DeploymentID}}
			} else {
				settings := Settings(a)
				b.SettingsSHA256, err = settings.Digest()
				if len(settings.Versions) == 0 && len(settings.Variables) > 0 {
					variables = settings.Variables
				}
				if err != nil {
					return w.ErrUnavailable
				}
				if j.ExecutionID == nil || l.ExecutionAttemptID == nil {
					return w.ErrUnavailable
				}
				var number int
				if tx.QueryRowContext(ctx, `SELECT number FROM functions_attempts WHERE id=$1 AND execution_id=$2 AND worker_id=$3 AND lease_generation=$4 AND project_id=$5 AND environment=$6`, l.ExecutionAttemptID, j.ExecutionID, p.ID, l.Generation, j.ProjectID, j.Environment).Scan(&number) != nil {
					return w.ErrStale
				}
				c := g.RequestContext{ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, DeploymentID: *j.DeploymentID}
				if j.SubjectID != nil {
					u, e := uuid.Parse(*j.SubjectID)
					if e != nil {
						return w.ErrDenied
					}
					c.SubjectID = &u
				}
				request = g.AdapterRequest{Protocol: fn.Protocol, ExecutionID: *j.ExecutionID, ExecutionAttemptID: *l.ExecutionAttemptID, LeaseID: l.LeaseID, Attempt: number, Deadline: b.Deadline, Input: a.Input, Context: c}
			}
		}
		// N1: seal the lease expiry current at issuance (heartbeats extend the
		// lease after claim), capped by the job deadline. WithAuthority has
		// just proved the lease live inside this transaction.
		var leaseExpires time.Time
		if tx.QueryRowContext(ctx, `SELECT least(l.lease_expires_at,j.lease_expires_at,j.deadline_at) FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id AND j.lease_id=l.id WHERE l.id=$1 AND j.id=$2 AND l.generation=$3`, l.LeaseID, id, l.Generation).Scan(&leaseExpires) != nil {
			return w.ErrStale
		}
		out, err = i.signEnvelope(b, r, request, variables, detached, leaseExpires)
		return err
	})
	if e != nil {
		return Packet{}, e
	}
	return out, nil
}

// sign is reached only from this package's tests (it is unexported and has
// no production caller; Issue uses signEnvelope with the sealed lease expiry
// read from the database). It seals a synthetic lease expiry of
// min(deadline, now+15 s).
func (i *Issuer) sign(b g.Binding, r s.Request, request any, variables map[string]string) (Packet, error) {
	expires := time.Now().Add(15 * time.Second)
	if b.Deadline.Before(expires) {
		expires = b.Deadline
	}
	return i.signEnvelope(b, r, request, variables, nil, expires)
}
func (i *Issuer) signEnvelope(b g.Binding, r s.Request, request any, variables map[string]string, admitted *buildpolicy.Policy, leaseExpires time.Time) (Packet, error) {
	if leaseExpires.IsZero() {
		return Packet{}, w.ErrUnavailable
	}
	var policy json.RawMessage
	if admitted != nil {
		p := *admitted
		envelope, e := buildpolicy.Resolve(p, i.BuildBootAuthority, i.BuildPolicySignatures)
		if e != nil || p.BuildRootSHA256 != b.ImageSHA256 || p.BuilderSHA256 != b.BuilderSHA256 || p.RuntimeID != b.RuntimeKey || p.TargetAdapterSHA256 != b.AdapterSHA256 || !p.ExpiresAt.After(b.Deadline) || time.Now().Before(p.NotBefore) {
			return Packet{}, w.ErrUnavailable
		}
		policy, e = json.Marshal(envelope)
		if e != nil {
			return Packet{}, w.ErrUnavailable
		}
	}
	if (b.Kind == "build") != (admitted != nil) {
		return Packet{}, w.ErrUnavailable
	}
	raw, e := json.Marshal(request)
	if e != nil {
		return Packet{}, e
	}
	nonce := make([]byte, 32)
	if _, e = rand.Read(nonce); e != nil {
		return Packet{}, e
	}
	b.Nonce = hex.EncodeToString(nonce)
	b.RequestSHA256 = artifact.Digest(raw)
	r.RequestSHA256 = b.RequestSHA256
	payload, e := json.Marshal(g.BuilderEnvelope{Assignment: g.Assignment{Binding: b, Request: raw}, Policy: policy})
	if e != nil {
		return Packet{}, e
	}
	msg, e := g.AssignmentSigningMessage(payload)
	if e != nil {
		return Packet{}, e
	}
	packet := Packet{LogVariables: variables, Request: r, Signed: g.SignedAssignment{KeyID: i.KeyID, Payload: payload, Signature: ed25519.Sign(i.Key, msg)}, LeaseExpiresAt: leaseExpires.UTC()}
	if b.Kind == "build" {
		wire, e := json.Marshal(packet.Signed)
		if e != nil || len(wire) > g.MaxBuilderAssignmentBytes {
			return Packet{}, w.ErrUnavailable
		}
	}
	packet.Seal = ed25519.Sign(i.Key, packet.message())
	if _, e = packet.Verify(map[string]ed25519.PublicKey{i.KeyID: i.Key.Public().(ed25519.PublicKey)}); e != nil {
		return Packet{}, e
	}
	return packet, nil
}
func (p Packet) message() []byte {
	p.Seal = nil
	raw, _ := json.Marshal(p)
	return append([]byte("superso.functions.launch/1\x00"), raw...)
}
func (p Packet) Matches(l w.Lease, b g.Binding) bool {
	if l.SourceID == nil || *l.SourceID != b.SourceID || l.ResourceID == uuid.Nil {
		return false
	}
	switch b.Kind {
	case "build":
		return l.ResourceID == b.BuildID && l.ExecutionAttemptID == nil
	case "readiness":
		return b.DeploymentID != nil && l.ResourceID == *b.DeploymentID && l.ExecutionAttemptID == nil
	case "execution":
		return b.ExecutionID != nil && *b.ExecutionID == l.ResourceID && b.ExecutionAttemptID != nil && l.ExecutionAttemptID != nil && *b.ExecutionAttemptID == *l.ExecutionAttemptID
	}
	return false
}
func (p Packet) Verify(keys map[string]ed25519.PublicKey) (g.Binding, error) {
	b, e := g.VerifiedBinding(p.Signed, keys)
	r := p.Request
	if e != nil || (b.Kind == "execution" && b.SettingsSHA256 == "") || !ed25519.Verify(keys[p.Signed.KeyID], p.message(), p.Seal) || r.JobID != b.JobID || r.LeaseID != b.LeaseID || r.Generation != b.Generation || r.ProjectID != b.ProjectID || r.Environment != b.Environment || r.FunctionID != b.FunctionID || r.SourceID != b.SourceID || r.BuildID != b.BuildID || r.Pool != b.Kind || r.RuntimeKey != b.RuntimeKey || r.Application.Digest != b.ApplicationSHA256 || !r.Limits.Deadline.Equal(b.Deadline) || !b.Deadline.After(time.Now()) || r.RequestSHA256 != b.RequestSHA256 {
		return g.Binding{}, w.ErrDenied
	}
	if p.LogVariables != nil {
		pinned, err := (g.Settings{Variables: p.LogVariables, Versions: map[string]uuid.UUID{}}).Digest()
		if b.Kind != "execution" || len(p.LogVariables) == 0 || err != nil || pinned != b.SettingsSHA256 {
			return g.Binding{}, w.ErrDenied
		}
	}
	return b, nil
}

// Settings derives only the version references and variables signed by the issuer.
func Settings(a w.Assignment) g.Settings {
	if a.Configuration == nil || a.Kind != "execution" {
		return g.Settings{}
	}
	s := g.Settings{Variables: a.Configuration.EnvironmentVariables, Versions: map[string]uuid.UUID{}}
	for _, ref := range a.Configuration.Secrets {
		if _, dup := s.Versions[ref.Name]; dup {
			return g.Settings{}
		}
		s.Versions[ref.Name] = ref.VersionID
	}
	return s
}
