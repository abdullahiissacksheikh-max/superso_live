package nativeassembly

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"io"
	"math/big"
	"strings"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"testing"
	"time"
)

// These intentionally denying providers test composition only. They are NOT
// host/key/policy/receipt qualification and never run a guest/domain action.
type deniedProviders struct{ db *sql.DB }

func (f *deniedProviders) Database() *sql.DB { return f.db }
func (*deniedProviders) Resolve(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job) (workerengine.Assignment, error) {
	return workerengine.Assignment{}, workerengine.ErrUnavailable
}
func (*deniedProviders) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return workerengine.ErrUnavailable
}
func (*deniedProviders) Job(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job) error {
	return workerengine.ErrUnavailable
}
func (*deniedProviders) Stop(context.Context, workerengine.Peer, workerengine.Job, workerengine.Lease) error {
	return workerengine.ErrUnavailable
}
func (*deniedProviders) VerifyFlush(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (bool, error) {
	return false, workerengine.ErrUnavailable
}
func (*deniedProviders) Qualify(context.Context, *sql.Tx, execution.Principal, execution.DeploymentAuthority) error {
	return workerengine.ErrUnavailable
}
func (*deniedProviders) Put(context.Context, buildplane.ObjectSpec, io.Reader) (buildplane.Signed, error) {
	return buildplane.Signed{}, workerengine.ErrUnavailable
}
func (*deniedProviders) Stat(context.Context, buildplane.ObjectSpec) (buildplane.Signed, error) {
	return buildplane.Signed{}, workerengine.ErrUnavailable
}
func (*deniedProviders) Open(context.Context, buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	return nil, buildplane.Signed{}, workerengine.ErrUnavailable
}
func (*deniedProviders) Attest(context.Context, buildplane.Runtime) (buildplane.Signed, error) {
	return buildplane.Signed{}, workerengine.ErrUnavailable
}
func (*deniedProviders) Scan(context.Context, *sql.Tx, artifactclosure.Scope, accounting.Object, artifactclosure.Inspection) (buildplane.Signed, error) {
	return buildplane.Signed{}, workerengine.ErrUnavailable
}
func (*deniedProviders) Seal(context.Context, *sql.Tx, artifactclosure.Scope, accounting.Object, artifactclosure.Inspection, buildplane.Signed, buildplane.Signed) (buildplane.ArtifactCandidate, error) {
	return buildplane.ArtifactCandidate{}, workerengine.ErrUnavailable
}
func (*deniedProviders) Retained(context.Context, string) ([]byte, error) {
	return nil, workerengine.ErrUnavailable
}
func (*deniedProviders) Validate(context.Context, *sql.Tx, workerlogs.Scope) (string, error) {
	return "", workerengine.ErrUnavailable
}
func (*deniedProviders) Snapshot(context.Context, *sql.Tx, broker.Scope, management.ConfigurationCreate) (broker.PolicySnapshot, error) {
	return broker.PolicySnapshot{}, workerengine.ErrUnavailable
}
func (*deniedProviders) Fingerprint(context.Context, *sql.Tx, broker.Scope, string, []byte) (string, string, error) {
	return "", "", workerengine.ErrUnavailable
}
func (*deniedProviders) AllowInputMAC(context.Context, *sql.Tx, execution.InputScope, string) error {
	return workerengine.ErrUnavailable
}

type deniedReplay struct{}

func (*deniedReplay) Seal(context.Context, workerengine.ClaimBinding, []byte) (string, []byte, error) {
	return "", nil, workerengine.ErrUnavailable
}
func (*deniedReplay) Open(context.Context, string, workerengine.ClaimBinding, []byte) ([]byte, error) {
	return nil, workerengine.ErrUnavailable
}
func (*deniedReplay) Fingerprint(context.Context, string, []byte) (string, error) {
	return "", workerengine.ErrUnavailable
}

type deniedMeter struct{}

func (*deniedMeter) Verify(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (workerengine.Allocation, error) {
	return workerengine.Allocation{}, workerengine.ErrUnavailable
}

type deniedCapability struct{}

func (*deniedCapability) Verify(context.Context, string, time.Time) (brokercap.Claims, error) {
	return brokercap.Claims{}, workerengine.ErrUnavailable
}
func (*deniedCapability) Issue(context.Context, brokercap.Claims, time.Time) (string, error) {
	return "", workerengine.ErrUnavailable
}
func factoryConfig(t *testing.T, db *sql.DB) Config {
	t.Helper()
	p := &deniedProviders{db}
	key, private, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	mac, e := custody.NewMACKeys("input-test", map[string][]byte{"input-test": make([]byte, 32)}, p)
	if e != nil {
		t.Fatal(e)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, DNSNames: []string{"localhost"}}
	der, e := x509.CreateCertificate(rand.Reader, template, template, key, private)
	if e != nil {
		t.Fatal(e)
	}
	keys := map[string]ed25519.PublicKey{"operator-test": key}
	return Config{DB: db, TLS: &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: private}}, ClientCAs: x509.NewCertPool(), ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}, TransferSlots: 1, PoolSlots: map[string]int{"build": 0, "execution": 0, "readiness": 0}, Replay: &deniedReplay{}, Qualifications: p, Assignments: p, Teardown: p, Metering: &deniedMeter{}, LogFinalization: p, DeploymentQualifier: p, Gateway: p, ReceiptKeys: keys, BuildPolicyKeys: keys, ArtifactKeys: keys, ScanKeys: keys, ReadinessKeys: keys, BuildAdmissionSHA256: strings.Repeat("a", 64), ScanPolicySHA256: strings.Repeat("b", 64), ReadinessPolicySHA256: strings.Repeat("c", 64), BuildPolicies: p, Scanner: p, Sealer: p, InputMAC: mac, WrappingKeys: p, LogAuthority: p, SecretAuthority: p, CapabilityVerifier: &deniedCapability{}, CapabilitySigner: &deniedCapability{}, BrokerPolicy: p, OperationFingerprints: p}
}
func TestAssemblyOwnsNativeGraphAndOneTransferBudget(t *testing.T) {
	db, _ := testutil.New(t)
	c := factoryConfig(t, db.DB)
	a, e := New(c)
	if e != nil {
		t.Fatal(e)
	}
	if a.Engine.DB != db.DB || a.Artifacts.Engine != a.Engine || a.Objects.Engine != a.Engine || a.Secrets.Engine != a.Engine || a.Logs.Engine != a.Engine || a.Broker.Engine != a.Engine || a.Executions.DB != db.DB || a.Owner.Service != a.Executions || a.Application.Service != a.Executions {
		t.Fatal("split DB/engine")
	}
	if a.Artifacts.Transfers != a.Transfers || a.Objects.Budget != a.Transfers {
		t.Fatal("transfer pools split")
	}
	release, e := a.Artifacts.Transfers.Acquire(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if r, e := a.Objects.Budget.Acquire(context.Background()); e == nil {
		r()
		t.Fatal("download escaped occupied upload budget")
	}
	release()
	release()
	r, e := a.Objects.Budget.Acquire(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	r()
	if _, ok := a.Executions.Authority.(nativeauth.Authority); !ok {
		t.Fatal("arbitrary auth installed")
	}
	if _, ok := a.Application.Actors.(nativeauth.Resolver); !ok {
		t.Fatal("arbitrary actor installed")
	}
	if a.Inputs.Objects != a.Results.Objects || a.Assigned.Objects != a.Results.Objects || a.BrokerResults.Objects != a.Results.Objects || a.ArtifactCustody.Objects != a.Results.Objects || a.LogCustody.Objects != a.Results.Objects {
		t.Fatal("cipher custody split")
	}
	if a.Executions.InputPublisher != a.Inputs || a.Executions.Inputs != nil || a.Application.Results != a.Results || a.Owner.Results != a.Results {
		t.Fatal("native transactional custody not wired")
	}
	if a.Private.Engine != a.Engine || a.Private.Broker != a.Broker || a.Private.Artifacts != a.Artifacts || a.Private.Objects != a.Objects || a.Server == nil {
		t.Fatal("private services not wired")
	}
	if _, ok := a.Private.Registry.(workerapi.SQLRegistry); !ok {
		t.Fatal("native registry absent")
	}
	// Construction makes no schema changes and never starts the transport.
	var tables int
	if e := db.QueryRow(`SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name LIKE 'functions_%'`).Scan(&tables); e != nil || tables != 0 {
		t.Fatal("constructor performed migration", tables, e)
	}
}
func TestAssemblyDetachesOperatorMapsAndTLS(t *testing.T) {
	db, _ := testutil.New(t)
	c := factoryConfig(t, db.DB)
	a, e := New(c)
	if e != nil {
		t.Fatal(e)
	}
	original := a.Engine.BuildPolicyKeys["operator-test"][0]
	originalDER := a.Private.TLS.Certificates[0].Certificate[0][0]
	originalPrivate := a.Private.TLS.Certificates[0].PrivateKey.(ed25519.PrivateKey)[0]
	c.BuildPolicyKeys["operator-test"][0] ^= 255
	c.PoolSlots["build"] = 100
	c.TLS.Certificates[0].Certificate[0][0] = 99
	c.TLS.NextProtos[0] = "changed"
	c.TLS.ClientAuth = tls.NoClientCert
	c.TLS.Certificates[0].PrivateKey.(ed25519.PrivateKey)[0] ^= 255
	if a.Engine.BuildPolicyKeys["operator-test"][0] != original || a.Buildplane.GatewayKeys["operator-test"][0] != original || a.Artifacts.ScanKeys["operator-test"][0] != original || a.Engine.PoolSlots["build"] != 0 || a.Private.TLS.Certificates[0].Certificate[0][0] != originalDER || a.Private.TLS.NextProtos[0] != "http/1.1" || a.Private.TLS.ClientAuth != tls.RequireAndVerifyClientCert || a.Private.TLS.Certificates[0].PrivateKey.(ed25519.PrivateKey)[0] != originalPrivate {
		t.Fatal("mutable caller configuration retained")
	}
	a.Engine.BuildPolicyKeys["operator-test"][0] ^= 255
	if a.Buildplane.PolicyKeys["operator-test"][0] != original {
		t.Fatal("key maps alias between domains")
	}
}
func TestAssemblyRejectsMissingTypedNilForeignDBAndUnsafeConfig(t *testing.T) {
	db, _ := testutil.New(t)
	foreign := &sql.DB{}
	cases := map[string]func(*Config){"db": func(c *Config) { c.DB = nil }, "nilReplay": func(c *Config) { c.Replay = nil }, "typedReplay": func(c *Config) { c.Replay = (*deniedReplay)(nil) }, "assignments": func(c *Config) { c.Assignments = (*deniedProviders)(nil) }, "scannerDB": func(c *Config) { c.Scanner = &deniedProviders{foreign} }, "sealerDB": func(c *Config) { c.Sealer = &deniedProviders{foreign} }, "assignmentDB": func(c *Config) { c.Assignments = &deniedProviders{foreign} }, "declaredGatewayDB": func(c *Config) { c.Gateway = &deniedProviders{foreign} }, "logAuthority": func(c *Config) { c.LogAuthority = (*deniedProviders)(nil) }, "secretAuthority": func(c *Config) { c.SecretAuthority = nil }, "brokerPolicy": func(c *Config) { c.BrokerPolicy = nil }, "capability": func(c *Config) { c.CapabilityVerifier = (*deniedCapability)(nil) }, "inputMAC": func(c *Config) { c.InputMAC = nil }, "key": func(c *Config) { c.ScanKeys = map[string]ed25519.PublicKey{"bad": {1}} }, "hash": func(c *Config) { c.BuildAdmissionSHA256 = "bad" }, "slots": func(c *Config) { c.TransferSlots = 5 }, "zeroSlots": func(c *Config) { c.TransferSlots = 0 }, "pool": func(c *Config) { c.PoolSlots["other"] = 1 }, "negative": func(c *Config) { c.PoolSlots["build"] = -1 }, "overslots": func(c *Config) { c.PoolSlots["execution"] = 1025 }, "readinessUnqualified": func(c *Config) { c.PoolSlots["readiness"] = 1 }, "badCert": func(c *Config) { c.TLS.Certificates[0].Certificate[0] = []byte{1} }, "missingPrivate": func(c *Config) { c.TLS.Certificates[0].PrivateKey = nil }, "tlsCallback": func(c *Config) {
		c.TLS.GetConfigForClient = func(*tls.ClientHelloInfo) (*tls.Config, error) { return &tls.Config{}, nil }
	}, "tlsKeyLog": func(c *Config) { c.TLS.KeyLogWriter = io.Discard }, "tls": func(c *Config) { c.TLS.ClientAuth = tls.NoClientCert }}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			c := factoryConfig(t, db.DB)
			mutate(&c)
			if a, e := New(c); e == nil || a != nil {
				t.Fatal("unsafe constructor accepted")
			}
		})
	}
}

func TestVerifierKeysFailClosedAndCopied(t *testing.T) {
	db, _ := testutil.New(t)
	c := factoryConfig(t, db.DB)
	if _, err := New(c); err != nil {
		t.Fatal("build disabled", err)
	}
	c.PoolSlots["build"] = 1
	for _, keys := range []map[string]ed25519.PublicKey{nil, {}, {"zero": make([]byte, 32)}, {"alias": c.ReceiptKeys["operator-test"]}} {
		c.VerifierKeys = keys
		if _, err := New(c); err == nil {
			t.Fatal("invalid verifier ring admitted")
		}
	}
	key, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	c.VerifierKeys = map[string]ed25519.PublicKey{"independent": key}
	a, err := New(c)
	if err != nil {
		t.Fatal(err)
	}
	first := key[0]
	key[0] ^= 255
	delete(c.VerifierKeys, "independent")
	if k := a.Buildplane.VerifierKeys["independent"]; len(k) != 32 || k[0] != first {
		t.Fatal("retained caller verifier material")
	}
}
