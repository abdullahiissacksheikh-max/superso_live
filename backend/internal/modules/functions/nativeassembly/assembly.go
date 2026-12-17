package nativeassembly

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"superso.io/core/internal/database"
	domain "superso.io/core/internal/modules/database/service"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/control"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/logpolicy"
	"superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/persistence"
	"superso.io/core/internal/modules/functions/waiter"
	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"superso.io/core/internal/modules/functions/workerobjects"
	"superso.io/core/internal/modules/functions/workersecrets"
)

// Assembly is owned by its trusted composition caller. Do not mutate stores
// after publishing them to concurrent callers. Server has not started listening.
// No readiness/host qualification is implied by successful construction.
type Assembly struct {
	Engine          *workerengine.Store
	Inputs          *custody.Inputs
	Results         *custody.Results
	Assigned        *custody.Assigned
	ArtifactCustody *custody.Artifacts
	BrokerResults   *custody.BrokerResults
	LogCustody      *custody.Logs
	Buildplane      *buildplane.Store
	Artifacts       *artifactclosure.Store
	Objects         *workerobjects.Store
	Secrets         *workersecrets.Store
	Logs            *workerlogs.Store
	Broker          *broker.Runtime
	Executions      *execution.Store
	Application     application.Handler
	Owner           *control.OwnerExecutionPlane
	Private         workerapi.Options
	Server          *workerapi.Server
	Transfers       *custody.TransferBudget
}

// New performs local composition/shape validation only, without SQL, migration,
// provider IO or execution. Required providers are never replaced with defaults.
func New(c Config) (*Assembly, error) {
	fail := func() (*Assembly, error) { return nil, workerengine.ErrUnavailable }
	if !validTLSCertificate(c.TLS) {
		return fail()
	}
	if c.TLS != nil && (c.TLS.GetConfigForClient != nil || c.TLS.GetCertificate != nil || c.TLS.KeyLogWriter != nil || c.TLS.Time != nil) {
		return fail()
	}
	if c.DB == nil || missing(c.Replay) || missing(c.Qualifications) || missing(c.Assignments) || missing(c.Teardown) || missing(c.Metering) || missing(c.LogFinalization) || missing(c.DeploymentQualifier) || missing(c.Gateway) || missing(c.BuildPolicies) || missing(c.Scanner) || missing(c.Sealer) || c.InputMAC == nil || missing(c.WrappingKeys) || missing(c.LogAuthority) || missing(c.SecretAuthority) || missing(c.CapabilityVerifier) || missing(c.CapabilitySigner) || missing(c.BrokerPolicy) || missing(c.OperationFingerprints) {
		return fail()
	}
	if c.Assignments.Database() != c.DB || c.Scanner.Database() != c.DB || c.Sealer.Database() != c.DB {
		return fail()
	}
	// Any provider which declares a database must use the exact native handle;
	// opaque cryptographic/host providers need not own a SQL connection.
	for _, v := range []any{c.Replay, c.Qualifications, c.Teardown, c.Metering, c.LogFinalization, c.DeploymentQualifier, c.Gateway, c.BuildPolicies, c.WrappingKeys, c.LogAuthority, c.SecretAuthority, c.CapabilityVerifier, c.CapabilitySigner, c.BrokerPolicy, c.OperationFingerprints} {
		if d, ok := v.(interface{ Database() *sql.DB }); ok && d.Database() != c.DB {
			return fail()
		}
	}
	if !digest(c.BuildAdmissionSHA256) || !digest(c.ScanPolicySHA256) || !digest(c.ReadinessPolicySHA256) {
		return fail()
	}
	for _, keys := range []map[string]ed25519.PublicKey{c.ReceiptKeys, c.BuildPolicyKeys, c.ArtifactKeys, c.ScanKeys, c.ReadinessKeys} {
		if !validKeys(keys) {
			return fail()
		}
	}
	if c.PoolSlots["build"] > 0 || c.VerifierKeys != nil {
		if !buildplane.IndependentVerifiers(c.VerifierKeys, c.ReceiptKeys, c.ArtifactKeys, c.BuildPolicyKeys, c.ScanKeys, c.ReadinessKeys) {
			return fail()
		}
	}
	slots := make(map[string]int, 3)
	if len(c.PoolSlots) != 3 {
		return fail()
	}
	for k, v := range c.PoolSlots {
		if (k != "build" && k != "execution" && k != "readiness") || v < 0 || v > 1024 {
			return fail()
		}
		slots[k] = v
	}
	if c.Readiness != nil && missing(c.Readiness) || !missing(c.Readiness) && c.Readiness.Database() != c.DB || slots["readiness"] > 0 && missing(c.Readiness) {
		return fail()
	}
	budget, err := custody.NewTransferBudget(c.TransferSlots)
	if err != nil {
		return fail()
	}
	objects := &custody.Objects{Gateway: c.Gateway, ReceiptKeys: copyKeys(c.ReceiptKeys)}
	a := &Assembly{Transfers: budget}
	a.Engine = &workerengine.Store{LeaseCursor: &persistence.SweepCursor{}, PreparationCursor: &persistence.SweepCursor{}, DB: c.DB, Cipher: c.Replay, Qualifications: c.Qualifications, Assignments: c.Assignments, Teardown: c.Teardown, Metering: c.Metering, LogFinalization: c.LogFinalization, BrokerCapabilities: c.CapabilityVerifier, BuildPolicyKeys: copyKeys(c.BuildPolicyKeys), BuildAdmissionPolicyHash: c.BuildAdmissionSHA256, ReadinessKeys: copyKeys(c.ReadinessKeys), ReadinessPolicyHash: c.ReadinessPolicySHA256, PoolSlots: slots}
	a.Inputs = &custody.Inputs{DB: c.DB, Objects: objects, MAC: c.InputMAC}
	a.Results = &custody.Results{DB: c.DB, Objects: objects}
	a.Assigned = &custody.Assigned{DB: c.DB, Objects: objects}
	a.ArtifactCustody = &custody.Artifacts{DB: c.DB, Objects: objects}
	a.BrokerResults = &custody.BrokerResults{DB: c.DB, Objects: objects}
	a.LogCustody = &custody.Logs{DB: c.DB, Objects: objects}
	a.Buildplane = &buildplane.Store{DB: c.DB, Gateway: c.Gateway, GatewayKeys: copyKeys(c.ReceiptKeys), VerifierKeys: copyKeys(c.VerifierKeys), Policies: c.BuildPolicies, PolicyKeys: copyKeys(c.BuildPolicyKeys), AdmissionPolicySHA256: c.BuildAdmissionSHA256, ArtifactKeys: copyKeys(c.ArtifactKeys)}
	a.Artifacts = &artifactclosure.Store{DB: c.DB, Engine: a.Engine, Publisher: a.ArtifactCustody, Scanner: c.Scanner, Sealer: c.Sealer, ScanKeys: copyKeys(c.ScanKeys), ScanPolicySHA256: c.ScanPolicySHA256, Buildplane: a.Buildplane, Transfers: budget}
	mux, err := NewSuccessesMux(c.DB, buildSuccesses{a.Artifacts}, a.Results, c.Readiness)
	if err != nil {
		return fail()
	}
	a.Engine.Successes = mux
	a.Objects = &workerobjects.Store{DB: c.DB, Engine: a.Engine, Reader: a.Assigned, Budget: budget}
	a.Secrets = &workersecrets.Store{DB: c.DB, Engine: a.Engine, Keys: c.WrappingKeys, Authority: c.SecretAuthority}
	redactor := &logpolicy.Store{DB: c.DB, Keys: c.WrappingKeys, Authority: c.LogAuthority}
	a.Logs = &workerlogs.Store{DB: c.DB, Engine: a.Engine, Publisher: a.LogCustody, Redactor: redactor}
	native := domain.NewDatabaseServices(&database.DB{DB: c.DB})
	if c.documentEvents {
		// This service has no external HTTP handler. Never reinterpret missing
		// broker ancestry as an external root, even for direct adapter calls.
		if err := native.EnableDocumentCreatedEvents(orchestration.DocumentCreatedProducer{MaxBacklog: 1000, MaxFanout: 32}); err != nil {
			return fail()
		}
	}
	a.Broker = &broker.Runtime{ExternalDocumentEvents: c.documentEvents, DB: c.DB, Engine: a.Engine, Signer: c.CapabilitySigner, Policy: c.BrokerPolicy, Fingerprints: c.OperationFingerprints, Results: a.BrokerResults, Database: broker.Database{Rules: native.Rules, Documents: native.Document}, AI: c.AI, Storage: c.Storage, Realtime: c.Realtime, RealtimeMaxPerSecond: c.RealtimeMaxPerSecond}
	a.Executions = &execution.Store{RecoveryCursor: &persistence.SweepCursor{}, DB: c.DB, Authority: nativeauth.Authority{Qualifier: c.DeploymentQualifier}, InputPublisher: a.Inputs}
	wait := waiter.Polling{Service: a.Executions}
	a.Application = application.Handler{Service: a.Executions, Actors: nativeauth.Resolver{DB: c.DB}, Results: a.Results, Waiter: wait}
	a.Owner = &control.OwnerExecutionPlane{DB: c.DB, Service: a.Executions, Results: a.Results, Waiter: wait}
	a.Private = workerapi.Options{TLS: copyTLS(c.TLS), Registry: workerapi.SQLRegistry{DB: c.DB}, Engine: a.Engine, Limiter: workerapi.SQLRequestLimiter{DB: c.DB}, Logs: a.Logs, Objects: a.Objects, Secrets: a.Secrets, Artifacts: a.Artifacts, Broker: a.Broker}
	a.Server, err = workerapi.New(a.Private)
	if err != nil {
		return fail()
	}
	return a, nil
}
func validKeys(keys map[string]ed25519.PublicKey) bool {
	if len(keys) < 1 || len(keys) > 128 {
		return false
	}
	for id, k := range keys {
		if len(id) < 1 || len(id) > 128 || len(k) != ed25519.PublicKeySize {
			return false
		}
	}
	return true
}
func copyKeys(keys map[string]ed25519.PublicKey) map[string]ed25519.PublicKey {
	out := make(map[string]ed25519.PublicKey, len(keys))
	for id, k := range keys {
		out[id] = append(ed25519.PublicKey(nil), k...)
	}
	return out
}
func copyTLS(c *tls.Config) *tls.Config {
	if c == nil {
		return nil
	}
	o := c.Clone()
	if c.RootCAs != nil {
		o.RootCAs = c.RootCAs.Clone()
	}
	if c.ClientCAs != nil {
		o.ClientCAs = c.ClientCAs.Clone()
	}
	o.NextProtos = append([]string(nil), c.NextProtos...)
	o.CipherSuites = append([]uint16(nil), c.CipherSuites...)
	o.CurvePreferences = append([]tls.CurveID(nil), c.CurvePreferences...)
	o.Certificates = make([]tls.Certificate, len(c.Certificates))
	for i, v := range c.Certificates {
		o.Certificates[i] = v
		switch key := v.PrivateKey.(type) {
		case ed25519.PrivateKey:
			o.Certificates[i].PrivateKey = append(ed25519.PrivateKey(nil), key...)
		case *rsa.PrivateKey, *ecdsa.PrivateKey:
			if encoded, e := x509.MarshalPKCS8PrivateKey(key); e == nil {
				if detached, e := x509.ParsePKCS8PrivateKey(encoded); e == nil {
					o.Certificates[i].PrivateKey = detached
				}
				clear(encoded)
			}
		}
		o.Certificates[i].Leaf = nil // parse our detached DER; never retain caller mutable certificate state
		o.Certificates[i].Certificate = make([][]byte, len(v.Certificate))
		for j, b := range v.Certificate {
			o.Certificates[i].Certificate[j] = append([]byte(nil), b...)
		}
		o.Certificates[i].OCSPStaple = append([]byte(nil), v.OCSPStaple...)
		o.Certificates[i].SupportedSignatureAlgorithms = append([]tls.SignatureScheme(nil), v.SupportedSignatureAlgorithms...)
		o.Certificates[i].SignedCertificateTimestamps = make([][]byte, len(v.SignedCertificateTimestamps))
		for j, b := range v.SignedCertificateTimestamps {
			o.Certificates[i].SignedCertificateTimestamps[j] = append([]byte(nil), b...)
		}
	}
	// NameToCertificate contains pointers into the caller's certificate state.
	// Let crypto/tls select cloned certificates instead; no legacy map alias.
	o.NameToCertificate = nil
	return o
}

func validTLSCertificate(c *tls.Config) bool {
	if c == nil || len(c.Certificates) < 1 {
		return false
	}
	for _, cert := range c.Certificates {
		if len(cert.Certificate) < 1 {
			return false
		}
		leaf, e := x509.ParseCertificate(cert.Certificate[0])
		if e != nil {
			return false
		}
		signer, ok := cert.PrivateKey.(crypto.Signer)
		if !ok || missing(signer) {
			return false
		}
		a, e := x509.MarshalPKIXPublicKey(leaf.PublicKey)
		if e != nil {
			return false
		}
		b, e := x509.MarshalPKIXPublicKey(signer.Public())
		if e != nil || !bytes.Equal(a, b) {
			return false
		}
	}
	return true
}
