package workerbootstrap

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"superso.io/core/internal/modules/functions/workerobjects"
	"superso.io/core/internal/modules/functions/workersecrets"
)

type denyAuthority struct {
	called int
	db     *sql.DB
}

func (a *denyAuthority) CheckWorkerControl(_ context.Context, db *sql.DB) error {
	a.called++
	a.db = db
	return errors.New("denied")
}

type artifactPolicy struct {
	custody.AssignmentArtifactPolicy
}
type memoryGateway struct{ buildplane.Gateway }
type qualified struct{ workerengine.Qualifications }
type successful struct{ workerengine.Successes }
type teardown struct{ workerengine.Teardown }
type metering struct{ workerengine.Metering }
type logClosure struct{ workerengine.LogFinalization }
type capability struct{ brokercap.Verifier }
type logBackend struct{ workerlogs.Service }
type sourceBackend struct{ workerobjects.Service }
type secretBackend struct{ workersecrets.Service }
type artifactBackend struct{ artifactclosure.Service }
type brokerBackend struct{ broker.Service }

type noListen struct{ closed int }

func (*noListen) Accept() (net.Conn, error) { panic("no listener startup expected") }
func (*noListen) Addr() net.Addr            { panic("no listener startup expected") }
func (n *noListen) Close() error            { n.closed++; return nil }

// Certificates and keys are generated only when this synthetic fixture runs.
func controlFixtures(t *testing.T) (ControlInputs, time.Time) {
	t.Helper()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	root := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign}
	rootDER, err := x509.CreateCertificate(rand.Reader, root, root, pub, priv)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), NotBefore: root.NotBefore, NotAfter: root.NotAfter, DNSNames: []string{"worker-control.example.test"}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, KeyUsage: x509.KeyUsageDigitalSignature}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, root, pub, priv)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	key[0] = 1
	policyDigest := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	keys := map[string]ed25519.PublicKey{"credential": pub}
	return ControlInputs{
		DB: new(sql.DB), Authority: &denyAuthority{},
		ServerName:        "worker-control.example.test",
		ServerCertificate: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER}),
		ServerPrivateKey:  pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}),
		WorkerRoots:       pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER}),
		ActiveReplayKey:   "replay", ReplayKeys: map[string][]byte{"replay": key},
		Objects:      &custody.Objects{Gateway: memoryGateway{}, ReceiptKeys: keys},
		ArtifactKeys: keys, ArtifactPolicy: artifactPolicy{}, Qualifications: qualified{},
		Successes: successful{}, Teardown: teardown{}, Metering: metering{}, LogFinalization: logClosure{},
		BrokerCapabilities: capability{}, BuildPolicyKeys: keys, ReadinessKeys: keys,
		BuildAdmissionPolicyHash: policyDigest, ReadinessPolicyHash: policyDigest,
		PoolSlots: map[string]int{"build": 1, "execution": 2, "readiness": 0},
		Logs:      logBackend{}, Sources: sourceBackend{}, Secrets: secretBackend{}, Artifacts: artifactBackend{}, Broker: brokerBackend{},
	}, now
}

func TestNewControlWiresNativeSQLAndAssignmentWithoutActivating(t *testing.T) {
	inputs, now := controlFixtures(t)
	control, err := NewControl(inputs, now)
	if err != nil {
		t.Fatal(err)
	}
	opts := control.state.options
	engine, ok := opts.Engine.(*workerengine.Store)
	if !ok {
		t.Fatal("expected native engine")
	}
	if _, ok := engine.Cipher.(*workerengine.AESReplayCipher); !ok {
		t.Fatal("expected dedicated native replay cipher")
	}
	if _, ok := engine.Assignments.(*custody.Assignments); !ok {
		t.Fatal("expected transactional native resolver")
	}
	if engine.DB != inputs.DB || opts.Registry.(workerapi.SQLRegistry).DB != inputs.DB || opts.Limiter.(workerapi.SQLRequestLimiter).DB != inputs.DB {
		t.Fatal("stage DB handle split")
	}
	inputs.PoolSlots["execution"] = 99
	if engine.PoolSlots["execution"] != 2 || engine.PoolSlots["readiness"] != 0 {
		t.Fatal("pool slots were not copied")
	}
	previous := engine.BuildPolicyKeys["credential"][0]
	inputs.BuildPolicyKeys["credential"][0] ^= 0xff
	if engine.BuildPolicyKeys["credential"][0] != previous {
		t.Fatal("public key inventory aliases input")
	}
	if inputs.Authority.(*denyAuthority).called != 0 {
		t.Fatal("construction activated")
	}
}

func TestControlDenialClosesListenerAndRetiresCopiedHandle(t *testing.T) {
	inputs, now := controlFixtures(t)
	control, err := NewControl(inputs, now)
	if err != nil {
		t.Fatal(err)
	}
	copyControl := *control
	first, second := new(noListen), new(noListen)
	if control.Run(context.Background(), first, time.Second) != workerapi.ErrUnavailable ||
		copyControl.Run(context.Background(), second, time.Second) != workerapi.ErrUnavailable {
		t.Fatal("denied startup or retired copy served")
	}
	authority := inputs.Authority.(*denyAuthority)
	if first.closed != 1 || second.closed != 1 || authority.called != 1 || authority.db != inputs.DB {
		t.Fatal("listener ownership or activation attempt not fenced")
	}
}
func TestNewControlRejectsIncompleteInputs(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*ControlInputs)
	}{
		{"no authority", func(c *ControlInputs) { c.Authority = nil }},
		{"no meter", func(c *ControlInputs) { c.Metering = nil }},
		{"no log closure", func(c *ControlInputs) { c.LogFinalization = nil }},
		{"missing teardown", func(c *ControlInputs) { c.Teardown = nil }},
		{"missing custody", func(c *ControlInputs) { c.Objects = nil }},
		{"unknown pool", func(c *ControlInputs) { delete(c.PoolSlots, "readiness"); c.PoolSlots["other"] = 1 }},
		{"oversize pool", func(c *ControlInputs) { c.PoolSlots["execution"] = 1025 }},
		{"duplicate replay key", func(c *ControlInputs) { c.ReplayKeys["next"] = c.ReplayKeys["replay"] }},
		{"invalid policy digest", func(c *ControlInputs) { c.ReadinessPolicyHash = "unset" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, now := controlFixtures(t)
			tc.change(&c)
			if result, err := NewControl(c, now); result != nil || err != workerapi.ErrUnavailable {
				t.Fatal("incomplete control config did not refuse")
			}
		})
	}
}
