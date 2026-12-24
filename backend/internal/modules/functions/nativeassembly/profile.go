package nativeassembly

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"os"
	"path/filepath"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/gatewayrpc"
	"superso.io/core/internal/modules/functions/management"
	fn "superso.io/core/internal/modules/functions/runtime"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
	"time"
)

// Profile is a private, stage-specific service credential, never a dashboard
// setting. The approved digest is supplied independently by the service unit.
type Profile struct {
	ReviewTransport *sp.ReviewTransport          `json:",omitempty"`
	ReviewSocket    string                       `json:",omitempty"` // absent = sp.ReviewSocket (staging default)
	VerifierKeys    map[string]ed25519.PublicKey `json:",omitempty"`

	BuildBootAuthority                                            ed25519.PublicKey      `json:",omitempty"`
	BuildPolicyApprovals                                          []buildpolicy.Detached `json:",omitempty"`
	BrokerProfiles                                                bool                   `json:",omitempty"`
	ArtifactReviews                                               bool                   `json:",omitempty"`
	LauncherReadiness                                             bool                   `json:",omitempty"`
	LauncherEOF                                                   bool                   `json:",omitempty"`
	DocumentInput                                                 map[string][]byte      `json:",omitempty"`
	HTTPTransport                                                 HTTPTransport
	DocumentEvents                                                bool `json:",omitempty"`
	Stage, ControlAddress, GatewayAddress, GatewayFingerprint     string
	Deployment                                                    uuid.UUID
	ReceiptDirectory, PhysicalSocket, PolicySocket                string
	PhysicalIssuer, PolicyIssuer                                  ed25519.PublicKey
	ControlTLS, GatewayTLS                                        Transport
	ActiveID                                                      string
	Replay, Input, Operations, Wrapping, TriggerInput, HTTPInput  map[string][]byte
	SecretMAC, AssignmentSeed, CapabilitySeed                     []byte
	ReceiptKeys, BuildKeys, ArtifactKeys, ScanKeys, ReadinessKeys map[string]ed25519.PublicKey
	BuildDigest, ScanDigest, ReadinessDigest                      string
	Slots                                                         map[string]int
	TransferSlots, Rate, SweepSeconds                             int
}
type Transport struct{ Certificate, Key, CA []byte }

func (t Transport) config(server bool) (*tls.Config, error) {
	cert, err := tls.X509KeyPair(t.Certificate, t.Key)
	if err != nil {
		return nil, w.ErrUnavailable
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(t.CA) {
		return nil, w.ErrUnavailable
	}
	c := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}}
	if server {
		c.ClientCAs = pool
		c.ClientAuth = tls.RequireAndVerifyClientCert
	} else {
		c.RootCAs = pool
	}
	return c, nil
}

func ReadProfile(path, pin, stage string) (Profile, error) {
	var p Profile
	if stage != "development" && stage != "staging" && stage != "production" || !filepath.IsAbs(path) || !digest(pin) {
		return p, w.ErrUnavailable
	}
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 1<<20 {
		return p, w.ErrUnavailable
	}
	f, e := os.Open(path)
	if e != nil {
		return p, w.ErrUnavailable
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !os.SameFile(st, info) || st.Mode().Perm()&0077 != 0 {
		return p, w.ErrUnavailable
	}
	raw, e := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	defer clear(raw)
	sum := sha256.Sum256(raw)
	if e != nil || hex.EncodeToString(sum[:]) != pin || fn.ValidateJSON(raw, 1<<20) != nil {
		return p, w.ErrUnavailable
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&p) != nil || p.Stage != stage || !p.valid() {
		return Profile{}, w.ErrUnavailable
	}
	return p, nil
}

// reviewValid checks the artifact review transport pins. ReviewSocket is
// optional only for staging (absent = sp.ReviewSocket, unchanged). Any other
// stage with a review transport must pin its stage-scoped socket, so it can
// never dial the staging intake. A socket without a transport is refused.
func (p Profile) reviewValid() bool {
	if p.ReviewTransport == nil {
		return p.ReviewSocket == ""
	}
	return p.ArtifactReviews && p.ReviewTransport.Valid(p.Stage) && sp.ReviewScope(p.ReviewSocket, p.Stage)
}
func (p Profile) valid() bool {
	if !p.reviewValid() {
		return false
	}
	if !p.HTTPTransport.valid(p.HTTPInput != nil) {
		return false
	}
	if p.Deployment == uuid.Nil || !filepath.IsAbs(p.ReceiptDirectory) || p.Rate < 1 || p.Rate > 1000 || p.SweepSeconds < 1 || p.SweepSeconds > 60 ||
		!digest(p.BuildDigest) || !digest(p.ScanDigest) || !digest(p.ReadinessDigest) || !digest(p.GatewayFingerprint) {
		return false
	}
	seen := map[[32]byte]bool{}
	distinct := func(key []byte) bool {
		if len(key) != 32 {
			return false
		}
		k := [32]byte(key)
		if k == [32]byte{} || seen[k] {
			return false
		}
		seen[k] = true
		return true
	}
	for _, key := range [][]byte{p.PhysicalIssuer, p.PolicyIssuer, p.SecretMAC, p.AssignmentSeed, p.CapabilitySeed} {
		if !distinct(key) {
			return false
		}
	}
	buildConfigured := p.Slots["build"] > 0 || p.BuildBootAuthority != nil || p.BuildPolicyApprovals != nil
	if buildConfigured {
		if !distinct(p.BuildBootAuthority) {
			return false
		}
		if _, e := buildpolicy.Approvals(p.BuildBootAuthority, p.BuildPolicyApprovals, time.Now()); e != nil {
			return false
		}
	}
	rings := []map[string][]byte{p.Replay, p.Input, p.Operations, p.Wrapping}
	if p.TriggerInput != nil {
		rings = append(rings, p.TriggerInput)
	}
	if p.HTTPInput != nil {
		if p.TriggerInput == nil {
			return false
		}
		rings = append(rings, p.HTTPInput)
	}
	if p.DocumentInput != nil {
		if !p.DocumentEvents || p.TriggerInput == nil {
			return false
		}
		rings = append(rings, p.DocumentInput)
	}
	for _, ring := range rings {
		if len(ring) == 0 || len(ring) > 128 || len(ring[p.ActiveID]) != 32 {
			return false
		}
		for _, key := range ring {
			if !distinct(key) {
				return false
			}
		}
	}
	for _, key := range [][]byte{p.AssignmentSeed, p.CapabilitySeed} {
		if !distinct(ed25519.NewKeyFromSeed(key)[32:]) {
			return false
		}
	}
	public := []map[string]ed25519.PublicKey{p.ReceiptKeys, p.BuildKeys, p.ArtifactKeys, p.ScanKeys, p.ReadinessKeys}
	if buildConfigured || p.ArtifactReviews || p.VerifierKeys != nil {
		public = append(public, p.VerifierKeys)
	}
	for _, ring := range public {
		if !validKeys(ring) {
			return false
		}
		for _, key := range ring {
			if !distinct(key) {
				return false
			}
		}
	}
	return true
}

// LoadProfile resolves local cryptographic material only. InstallPlatform then
// requires fresh independent control authorization against the real DB.
func LoadProfile(ctx context.Context, db *sql.DB, stage, path, pin string) (out Supervised, err error) {
	if db == nil || ctx == nil || ctx.Err() != nil {
		return out, w.ErrUnavailable
	}
	p, err := ReadProfile(path, pin, stage)
	if err != nil {
		return out, err
	}
	// Document dispatch locks trigger and function rows FOR SHARE. A role
	// with SELECT alone would start successfully and then fail every sweep.
	// Check the actual lock projection without reading or locking tenant rows.
	if p.DocumentEvents {
		rows, e := db.QueryContext(ctx, `SELECT t.id,t.revision,f.id
 FROM functions_triggers t JOIN functions_functions f
 ON f.id=t.function_id AND f.project_id=t.project_id AND f.environment=t.environment
 WHERE false FOR SHARE OF t,f`)
		if e != nil || rows.Close() != nil {
			return out, w.ErrUnavailable
		}
	}
	physical, e := sp.Connect(p.ReceiptDirectory, p.PhysicalSocket, p.Deployment, p.PhysicalIssuer)
	if e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			physical.Close()
		}
	}()
	proof, e := sp.Connect(p.ReceiptDirectory, p.PolicySocket, p.Deployment, p.PolicyIssuer)
	if e != nil {
		return out, e
	}
	defer func() {
		if err != nil {
			proof.Close()
		}
	}()
	policy := &sp.Policy{ReviewTransport: p.ReviewTransport, ReviewSocket: p.ReviewSocket, ArtifactReviews: p.ArtifactReviews, Proof: proof, DB: db, Stage: stage, ConfigurationDigest: pin, Wrapping: p.Wrapping}
	if p.BrokerProfiles {
		policy.BrokerEvidence = physical
	}
	if p.LauncherReadiness {
		policy.ReadinessEvidence = physical
	}
	control, e := p.ControlTLS.config(true)
	if e != nil {
		return out, e
	}
	client, e := p.GatewayTLS.config(false)
	if e != nil || bytes.Equal(control.Certificates[0].Certificate[0], client.Certificates[0].Certificate[0]) {
		return out, w.ErrUnavailable
	}
	replay, e := w.NewAESReplayCipher(p.ActiveID, p.Replay)
	if e != nil {
		return out, w.ErrUnavailable
	}
	mac, e := custody.NewMACKeys(p.ActiveID, p.Input, policy)
	if e != nil {
		return out, w.ErrUnavailable
	}
	ops, e := broker.NewOperationMACKeys(p.ActiveID, p.Operations, policy)
	if e != nil {
		return out, w.ErrUnavailable
	}
	secret, e := management.NewDedicatedKeys(p.ActiveID, p.Wrapping[p.ActiveID], p.SecretMAC)
	if e != nil {
		return out, w.ErrUnavailable
	}
	issuer := p.Deployment.String()
	caps, e := brokercap.NewEd25519(brokercap.Options{ActiveKeyID: p.ActiveID, Issuer: issuer, AllowedIssuers: []string{issuer}, PrivateKeys: map[string]ed25519.PrivateKey{p.ActiveID: ed25519.NewKeyFromSeed(p.CapabilitySeed)}, Policy: sp.CapabilityKeys{Proof: proof}})
	if e != nil {
		return out, w.ErrUnavailable
	}
	services := Config{DB: db, TLS: control, TransferSlots: p.TransferSlots, PoolSlots: p.Slots, Replay: replay, DeploymentQualifier: policy,
		ReceiptKeys: p.ReceiptKeys, VerifierKeys: p.VerifierKeys, BuildPolicyKeys: p.BuildKeys, ArtifactKeys: p.ArtifactKeys, ScanKeys: p.ScanKeys, ReadinessKeys: p.ReadinessKeys,
		BuildAdmissionSHA256: p.BuildDigest, ScanPolicySHA256: p.ScanDigest, ReadinessPolicySHA256: p.ReadinessDigest, BuildPolicies: policy, Scanner: policy, Sealer: policy, InputMAC: mac, WrappingKeys: policy,
		LogAuthority: sp.LeasePolicy{Proof: proof, Purpose: "capture"}, SecretAuthority: sp.LeasePolicy{Proof: proof, Purpose: "secrets"},
		CapabilityVerifier: caps, CapabilitySigner: caps, BrokerPolicy: policy, OperationFingerprints: ops, Readiness: policy}
	cfg := RuntimeConfig{BuildBootAuthority: p.BuildBootAuthority, BuildPolicyApprovals: p.BuildPolicyApprovals, Services: services, AssignmentPolicy: policy, AssignmentKeyID: p.ActiveID, AssignmentKey: ed25519.NewKeyFromSeed(p.AssignmentSeed), Activation: policy.Activate, Secrets: secret, Grants: policy.Grants,
		Deployments: &deployments.Store{DB: db, Validator: policy, ProfileKeys: p.ReadinessKeys, AdmissionPolicySHA256: p.ReadinessDigest}}
	data := sp.DataPlane{Proof: proof}
	gateway := gatewayrpc.Client{Address: p.GatewayAddress, ServerFingerprint: p.GatewayFingerprint, TLS: client, Policy: data, KeyPolicy: data, Quota: data, ReceiptKeys: p.ReceiptKeys}
	if !gateway.Configured() {
		return out, w.ErrUnavailable
	}
	out = Supervised{LauncherEOF: p.LauncherEOF, HTTPTransport: p.HTTPTransport, DocumentEvents: p.DocumentEvents, Config: cfg, Gateway: gateway, Authority: policy, Receipts: physical, policyReceipts: proof, Rate: p.Rate, Address: p.ControlAddress, Interval: time.Duration(p.SweepSeconds) * time.Second}
	if p.TriggerInput != nil {
		if e = out.configureSchedules(ctx, policy, p.ActiveID, p.TriggerInput); e != nil {
			return Supervised{}, e
		}
	}
	if p.HTTPInput != nil {
		if e = out.configureHTTP(ctx, policy, p.ActiveID, p.HTTPInput); e != nil {
			return Supervised{}, e
		}
	}
	if p.DocumentInput != nil {
		if e = out.configureDocuments(ctx, policy, p.ActiveID, p.DocumentInput); e != nil {
			return Supervised{}, e
		}
	}
	return out, nil
}
func (s Supervised) Close() {
	if s.policyReceipts != nil {
		s.policyReceipts.Close()
	}
	if s.Receipts != nil {
		s.Receipts.Close()
	}
}
