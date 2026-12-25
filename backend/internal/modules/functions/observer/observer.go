// Package observer signs independent decision records for functions-authority.
// It is fail-closed: anything it cannot verify from sources independent of the
// requester is refused, and a refusal only means the authority keeps denying.
// Transport (where offers come from, where records go) is an interface so the
// same verifier can run on the authority host or on a separate machine.
package observer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"time"

	"github.com/google/uuid"
	d "superso.io/core/internal/modules/functions/deployments"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

var ErrRefused = errors.New("observer refused")

// Offer is the authority spool entry (cmd/functions-authority/spool.go).
type Offer struct {
	Deployment, Purpose, Binding string
	Subject                      json.RawMessage `json:",omitempty"`
	Requested                    int64
}

// Manifest is the owner-approved, pinned set of facts that the API role
// cannot change. Workers are the enrolled leaf fingerprints, not DB rows.
type Manifest struct {
	Stage      string
	Deployment uuid.UUID
	Role       string
	Runtime    string
	Workers    []Worker
	Purposes   []string
	// MaxPerMinute bounds signatures per purpose (G-c); 1..600.
	MaxPerMinute int
	NotAfter     int64 // never sign past the pool activation / host receipt expiry
	// Owner-only mode (owner decision 24 Dec): every project-scoped decision
	// requires the project to be in Projects AND owned by OwnerID in the DB.
	// The API role can write projects.developer_id, so the pinned Projects
	// allowlist is the control it cannot change; adding a project is an owner action.
	OwnerID  uuid.UUID
	Projects []uuid.UUID
	// Launchers pins each worker leaf to its measured launcher key (the same
	// pins as the physical authority profile). ApplicationKeys are the
	// owner-issued API keys allowed as execution actors (the API role can
	// create api_keys rows, so the DB alone is not enough).
	Launchers map[string]obs.Pin `json:",omitempty"`
	// ApplicationKeys binds each pinned key ID to exactly one project.
	// Empty (the default for the first activation) refuses every
	// application-actor decision.
	ApplicationKeys map[uuid.UUID]uuid.UUID `json:",omitempty"`
	// ArtifactKeyIDs are the artifact signing key IDs allowed in assignments.
	ArtifactKeyIDs []string `json:",omitempty"`
	// ReadinessKeys are the policy authority's readiness profile public keys.
	ReadinessKeys map[string]ed25519.PublicKey `json:",omitempty"`
	// BuildKeys verify offline build receipts; BuildProfiles are the pinned
	// offline policy profile digests (policy-v3: 78b76e90…).
	BuildKeys     map[string]ed25519.PublicKey `json:",omitempty"`
	BuildProfiles []string                     `json:",omitempty"`
	// Readiness issuer settings pinned for admit/finish (policy profile).
	ReadinessMaxProjectPending, ReadinessMaxGlobalPending int    `json:",omitempty"`
	ReadinessEvidenceSHA256                               string `json:",omitempty"`
	// GatewayProfile is the canonical JSON of the owner-pinned gateway profile
	// (as in the policy authority profile); CustodyKinds the allowed object kinds.
	GatewayProfile json.RawMessage `json:",omitempty"`
	CustodyKinds   []string        `json:",omitempty"`
	// Standing records (policy role): signed only from these pinned values.
	Control        *sp.ControlScope    `json:",omitempty"`
	WrappingKeyIDs []string            `json:",omitempty"`
	CapabilityKeys map[string][]string `json:",omitempty"`
	InputKeyIDs    []string            `json:",omitempty"`
	BuildReceipt   json.RawMessage     `json:",omitempty"` // buildplane.Signed offline receipt
}
type Worker struct {
	ID                      uuid.UUID
	Pool, CertificateSHA256 string
}

// Facts are read-only observations from sources the requester cannot forge
// alone (the database read-only role, systemd/proc). Implementations must
// return an error on any doubt.
type Facts interface {
	WorkerActive(ctx context.Context, id uuid.UUID, pool, fingerprint string) (bool, error)
	RuntimeQualified(ctx context.Context, key string) (bool, error)
	ProjectOwner(ctx context.Context, project uuid.UUID) (uuid.UUID, error)
	// ActiveExecution returns the DB truth for an enabled function's ACTIVE
	// deployment (lock-free, read-only). Error on any doubt.
	ActiveExecution(ctx context.Context, project uuid.UUID, environment string, function, deployment uuid.UUID) (ExecutionTruth, error)
	WorkerCapabilities(ctx context.Context, worker uuid.UUID) (json.RawMessage, error)
	ApplicationKeyActive(ctx context.Context, project, key uuid.UUID) (bool, error)
	ArtifactSigningKey(ctx context.Context, artifact uuid.UUID) (string, error)
	Version(ctx context.Context, project uuid.UUID, environment string, function, version uuid.UUID) (VersionTruth, error)
	PreparingProfiles(ctx context.Context, project uuid.UUID, environment string, function, version, configuration uuid.UUID) ([]StoredProfile, error)
	Build(ctx context.Context, project uuid.UUID, environment string, function, build, job uuid.UUID) (BuildTruth, error)
	ManifestIdentity(ctx context.Context, project uuid.UUID, environment string, function, version uuid.UUID) (string, error)
	// Configuration returns ONLY digests and resources, never values.
	FunctionLive(ctx context.Context, project uuid.UUID, environment string, function uuid.UUID) (bool, error)
	ObjectRecorded(ctx context.Context, project uuid.UUID, environment, kind, sha256 string, size int64) (bool, error)
	Configuration(ctx context.Context, project uuid.UUID, environment string, function, configuration uuid.UUID) (hash string, resources d.Resources, snapshotSHA256 string, err error)
}

// ExecutionTruth is what the database says about one active deployment.
type ExecutionTruth struct {
	PolicyEpoch                                               int64
	VersionID, BuildID, SourceID, ArtifactID, ConfigurationID uuid.UUID
	RuntimeID                                                 uuid.UUID
	Runtime                                                   w.Runtime
}

// Transport hides the spool and record directories.
type Transport interface {
	Offers(ctx context.Context) ([]Offer, error)
	Done(ctx context.Context, o Offer) error
	Publish(ctx context.Context, name string, record []byte) error
}

type Audit func(decision string, o Offer, reason string)

type Observer struct {
	Seed     ed25519.PrivateKey
	Manifest Manifest
	Facts    Facts
	Out      Transport
	Lifetime time.Duration // 1s..300s
	Now      func() time.Time
	Audit    Audit
	// Load re-reads and re-hashes the owner manifest on EVERY pass (G-a).
	// Missing or changed → every offer in that pass is refused.
	Load func() (Manifest, error)
	// Decision bounds each verification (G-b); default 5 s.
	Decision time.Duration
	// Tickets persists one custody ticket per object binding (custody-*).
	Tickets Tickets
	// Hidden rebuilds digest-only subjects; nil refuses those purposes.
	Hidden HiddenFacts
	// Stops reads signed launcher stop records (physical role, purpose
	// "recover" for build/readiness); nil refuses those decisions.
	Stops StopReader
	// PassBudget (≤10 s) and VerifyPerPurpose (≤256) bound one pass (R1, R2).
	PassBudget       time.Duration
	VerifyPerPurpose int
	window           map[string][]int64
}

var hex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

const maxLifetime = 300 * time.Second

// refusedPurposes are never handled here. artifact-review has its own
// observer (functions-artifact-review observe mode, ArtifactObserver key),
// kept separate by design; relaying through this observer would weaken that.
var refusedPurposes = map[string]bool{"artifact-review": true}

func (m Manifest) allows(purpose string) bool {
	if refusedPurposes[purpose] {
		return false
	}
	for _, p := range m.Purposes {
		if p == purpose {
			return true
		}
	}
	return false
}

func (o *Observer) valid() bool {
	m := o.Manifest
	return len(o.Seed) == ed25519.PrivateKeySize && o.Facts != nil && o.Out != nil && o.Now != nil &&
		o.Lifetime >= time.Second && o.Lifetime <= maxLifetime && m.Deployment != uuid.Nil &&
		(m.Stage == "development" || m.Stage == "staging" || m.Stage == "production") &&
		(m.Role == "physical" || m.Role == "policy") && m.Runtime != "" && len(m.Workers) > 0 && m.NotAfter > 0 &&
		m.OwnerID != uuid.Nil && len(m.Projects) > 0 && m.MaxPerMinute >= 1 && m.MaxPerMinute <= 600 && !m.listsRefused()
}

// admit is a per-purpose sliding one-minute window over SIGNATURES only.
func (o *Observer) admit(purpose string, now int64) bool {
	if o.window == nil {
		o.window = map[string][]int64{}
	}
	kept := o.window[purpose][:0]
	for _, t := range o.window[purpose] {
		if t > now-60 {
			kept = append(kept, t)
		}
	}
	if len(kept) >= o.Manifest.MaxPerMinute {
		o.window[purpose] = kept
		return false
	}
	o.window[purpose] = append(kept, now)
	return true
}

// OwnerProject is the gate every project-scoped verifier must pass first.
func (o *Observer) OwnerProject(ctx context.Context, project uuid.UUID) error {
	listed := false
	for _, p := range o.Manifest.Projects {
		if p == project && p != uuid.Nil {
			listed = true
		}
	}
	if !listed {
		return ErrRefused
	}
	owner, e := o.Facts.ProjectOwner(ctx, project)
	if e != nil || owner != o.Manifest.OwnerID {
		return ErrRefused
	}
	return nil
}

// Decide verifies one offer and returns the signed envelope bytes.
func (o *Observer) Decide(ctx context.Context, f Offer) ([]byte, error) {
	if !o.valid() || ctx.Err() != nil {
		return nil, ErrRefused
	}
	now := o.Now()
	if f.Deployment != o.Manifest.Deployment.String() || !hex64.MatchString(f.Binding) || !o.Manifest.allows(f.Purpose) || now.Unix() >= o.Manifest.NotAfter {
		return nil, ErrRefused
	}
	// Digest-only purposes arrive without a subject and are rebuilt from
	// facts; every other purpose must carry the exact preimage of Binding.
	if hiddenPurposes[f.Purpose] != (len(f.Subject) == 0) {
		return nil, ErrRefused
	}
	if len(f.Subject) > 0 {
		if h := sha256.Sum256(f.Subject); hex.EncodeToString(h[:]) != f.Binding {
			return nil, ErrRefused
		}
	}
	expires := now.Add(o.Lifetime).Unix()
	if expires > o.Manifest.NotAfter {
		expires = o.Manifest.NotAfter
	}
	if expires <= now.Unix() {
		return nil, ErrRefused
	}
	var result json.RawMessage
	var err error
	switch f.Purpose {
	case "peer":
		result, err = o.peer(ctx, f.Subject)
	case "execution-job", "execution-recover":
		result, err = o.executionTemplate(ctx, f.Subject)
	case "recover", "recover-unmetered":
		result, err = o.recoverPreparation(ctx, f.Subject, f.Binding, f.Purpose == "recover-unmetered")
	case "execution-assignment":
		result, err = o.executionAssignment(ctx, f.Subject)
	case "job":
		result, err = o.buildJob(ctx, f.Subject)
	case "control":
		result, err = o.control(f.Subject)
	case "wrapping":
		result, err = o.wrapping(f.Subject)
	case "capability-key":
		result, err = o.capabilityKey(f.Subject)
	case "input-mac":
		result, err = o.inputMAC(ctx, f.Subject)
	case "build":
		result, err = o.buildAttest(ctx, f.Subject)
	case "custody-put", "custody-capacity", "custody-stat", "custody-open":
		result, err = o.custody(ctx, f.Subject, f.Purpose)
	case "readiness-admit", "readiness-finish":
		result, err = o.readinessAdmit(ctx, f.Subject, f.Purpose)
	case "readiness-job", "readiness-assignment":
		result, err = o.readinessTemplate(ctx, f.Subject, f.Purpose)
	case "expire-preparation":
		result, err = o.expirePreparation(ctx, f.Binding)
	case "activate":
		result, err = o.activate(ctx, f.Binding)
	case "invocation":
		result, err = o.invocation(ctx, f.Binding, expires)
	case "capture", "secrets":
		result, err = o.leaseScope(ctx, f.Subject, f.Binding, f.Purpose)
	default:
		err = ErrRefused // fail closed: no verifier, no record
	}
	if err != nil || o.Now().Unix() >= expires {
		return nil, ErrRefused
	}
	st := sp.Statement{Deployment: f.Deployment, Purpose: f.Purpose, Binding: f.Binding, Issued: now.Unix(), Expires: expires, Result: result}
	body, e := json.Marshal(st)
	if e != nil {
		return nil, ErrRefused
	}
	return json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(o.Seed, append([]byte(sp.Domain), body...))})
}

// strict decodes exactly one canonical JSON value.
func strict(raw []byte, v any) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.More() {
		return false
	}
	canonical, e := json.Marshal(v)
	return e == nil && bytes.Equal(canonical, raw)
}

// peer: the worker must be in the owner manifest with the same pool and leaf,
// active and unrevoked in the database, and the runtime pinned and qualified.
func (o *Observer) peer(ctx context.Context, raw []byte) (json.RawMessage, error) {
	var s sp.PeerRuntime
	if o.Manifest.Role != "physical" || !strict(raw, &s) || o.peerFacts(ctx, s.Peer, s.Runtime) != nil {
		return nil, ErrRefused
	}
	return json.RawMessage("true"), nil
}

// peerFacts: pinned worker (id, pool, leaf), live in the DB, runtime pinned+qualified.
func (o *Observer) peerFacts(ctx context.Context, peer w.Peer, runtime string) error {
	s := sp.PeerRuntime{Peer: peer, Runtime: runtime}
	if s.Runtime != o.Manifest.Runtime || s.Peer.ID == uuid.Nil {
		return ErrRefused
	}
	pinned := false
	for _, k := range o.Manifest.Workers {
		if k.ID == s.Peer.ID && k.Pool == s.Peer.Pool && k.CertificateSHA256 == s.Peer.CertificateFingerprint {
			pinned = true
		}
	}
	if !pinned {
		return ErrRefused
	}
	ok, e := o.Facts.WorkerActive(ctx, s.Peer.ID, s.Peer.Pool, s.Peer.CertificateFingerprint)
	if e != nil || !ok {
		return ErrRefused
	}
	ok, e = o.Facts.RuntimeQualified(ctx, s.Runtime)
	if e != nil || !ok {
		return ErrRefused
	}
	return nil
}

// Once processes pending offers within a bounded pass (R1): at most PassBudget
// of wall time and VerifyPerPurpose verifications per purpose (R2); anything
// left stays in the spool for the next pass. The manifest is reloaded before
// EVERY decision, so a withdrawal stops signing at the next offer. Each offer
// handled is consumed; a failed consumption is an audited error (R3).
func (o *Observer) Once(ctx context.Context) (signed, refused int, err error) {
	offers, err := o.Out.Offers(ctx)
	if err != nil {
		return 0, 0, err
	}
	timeout := o.Decision
	if timeout <= 0 || timeout > 5*time.Second {
		timeout = 5 * time.Second
	}
	budget := o.PassBudget
	if budget <= 0 || budget > 10*time.Second {
		budget = 10 * time.Second
	}
	perPurpose := o.VerifyPerPurpose
	if perPurpose <= 0 || perPurpose > 256 {
		perPurpose = 64
	}
	passEnd := time.Now().Add(budget)
	verified := map[string]int{}
	quiet := map[string]int{} // refusals are summarised per purpose, never one line each
	for _, f := range offers {
		if time.Now().After(passEnd) || ctx.Err() != nil {
			break // left in the spool for the next pass
		}
		if verified[f.Purpose] >= perPurpose {
			continue
		}
		verified[f.Purpose]++
		var record []byte
		e := ErrRefused
		reason := "unverified"
		manifestOK := true
		if o.Load != nil {
			m, le := o.Load()
			if le != nil {
				manifestOK = false
			} else {
				o.Manifest = m
			}
		}
		if !manifestOK {
			reason = "manifest"
		} else {
			left := time.Until(passEnd)
			if left > timeout {
				left = timeout
			}
			dctx, cancel := context.WithTimeout(ctx, left)
			record, e = o.Decide(dctx, f)
			cancel()
			if e == nil && !o.admit(f.Purpose, o.Now().Unix()) {
				e, reason = ErrRefused, "rate" // only signatures consume the window
			}
		}
		decision := "signed"
		if e == nil {
			if pe := o.Out.Publish(ctx, f.Purpose+"-"+f.Binding+".json", record); pe != nil {
				decision, reason = "error", "publish"
			}
		} else {
			decision = "refused"
		}
		if decision == "signed" {
			signed++
			reason = ""
		} else {
			refused++
		}
		if o.Audit != nil && (decision != "refused" || quiet[f.Purpose+reason] == 0) {
			o.Audit(decision, f, reason)
		}
		if decision == "refused" {
			quiet[f.Purpose+reason]++
		}
		if de := o.Out.Done(ctx, f); de != nil && o.Audit != nil {
			o.Audit("error", f, "done")
		}
	}
	if o.Audit != nil {
		for k, n := range quiet {
			if n > 1 {
				o.Audit("refused-summary", Offer{Purpose: k}, strconv.Itoa(n))
			}
		}
	}
	return signed, refused, nil
}

func hashOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// listsRefused: a manifest that lists a refused purpose is invalid as a whole.
func (m Manifest) listsRefused() bool {
	for _, p := range m.Purposes {
		if refusedPurposes[p] {
			return true
		}
	}
	return false
}
