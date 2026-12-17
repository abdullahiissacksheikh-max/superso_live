package gatewayrpc

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"github.com/google/uuid"
	"io"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"superso.io/core/internal/modules/functions/artifact"
	g "superso.io/core/internal/modules/functions/gateway"
	"sync/atomic"
	"testing"
	"time"
)

func certificates(t *testing.T) (*x509.CertPool, tls.Certificate, tls.Certificate) {
	t.Helper()
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Functions fixture CA"}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, e := x509.CreateCertificate(rand.Reader, ca, ca, pub, key)
	if e != nil {
		t.Fatal(e)
	}
	root, e := x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	pool := x509.NewCertPool()
	pool.AddCert(root)
	issue := func(serial int64, client bool) tls.Certificate {
		p, k, e := ed25519.GenerateKey(rand.Reader)
		if e != nil {
			t.Fatal(e)
		}
		v := &x509.Certificate{SerialNumber: big.NewInt(serial), NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, Subject: pkix.Name{CommonName: "synthetic fixture only"}}
		if client {
			v.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
		} else {
			v.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
			v.IPAddresses = []net.IP{net.ParseIP("127.0.0.1")}
		}
		d, e := x509.CreateCertificate(rand.Reader, v, root, p, key)
		if e != nil {
			t.Fatal(e)
		}
		return tls.Certificate{Certificate: [][]byte{d, der}, PrivateKey: k}
	}
	return pool, issue(2, false), issue(3, true)
}

type testPermit struct {
	key       ed25519.PrivateKey
	denied    atomic.Bool
	short     atomic.Bool
	published atomic.Int32
}

func (p *testPermit) Attest(_ context.Context, op string, s g.ObjectSpec, h g.Host) (g.Signed, error) {
	if p.denied.Load() {
		return g.Signed{}, g.ErrDenied
	}
	raw, _ := json.Marshal(s)
	now := time.Now()
	ttl := 20 * time.Second
	if p.short.Load() {
		ttl = 500 * time.Millisecond
	}
	b, _ := json.Marshal(g.PolicyClaim{Host: h, Operation: op, ObjectSHA256: artifact.Digest(raw), EvidenceSHA256: artifact.Digest([]byte("simulated gateway policy")), IssuedAt: now, ExpiresAt: now.Add(ttl), MaxStoredBytes: 1 << 30, MaxObjects: 100, MinFreeBytes: 1})
	return g.Signed{KeyID: "policy", Payload: b, Signature: ed25519.Sign(p.key, append([]byte("superso.functions.private-object-policy/1\x00"), b...))}, nil
}
func (p *testPermit) Allow(context.Context, string, g.ObjectSpec, string) error {
	if p.denied.Load() {
		return g.ErrDenied
	}
	return nil
}
func (p *testPermit) Reserve(_ context.Context, s g.ObjectSpec, n int64) (string, error) {
	return s.ID.String(), nil
}
func (p *testPermit) Published(context.Context, string, g.ObjectSpec) error {
	p.published.Add(1)
	return nil
}
func (p *testPermit) Aborted(context.Context, string, g.ObjectSpec) error { return nil }
func (p *testPermit) Erased(context.Context, g.ObjectSpec) error          { return g.ErrDenied }
func (p *testPermit) Reconcile(context.Context, g.ObjectSpec, bool) error { return g.ErrDenied }

func TestGatewayProcessEncryptedRestartAndDenial(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires a dedicated non-root role")
	}
	dir := func() string {
		p, e := filepath.EvalSymlinks(t.TempDir())
		if e != nil || os.Chmod(p, 0700) != nil {
			t.Fatal("fixture directory")
		}
		return p
	}
	role, data, journal := dir(), dir(), dir()
	exe := filepath.Join(dir(), "functions-gateway")
	cmd := exec.Command("go", "build", "-mod=readonly", "-buildvcs=false", "-o", exe, "../../../../cmd/functions-gateway")
	cmd.Env = append(os.Environ(), "GOPROXY=off", "CGO_ENABLED=0")
	if err := cmd.Run(); err != nil {
		t.Fatal("build", err)
	}
	binary, e := os.ReadFile(exe)
	if e != nil {
		t.Fatal(e)
	}
	roots, server, worker := certificates(t)
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate[1]})
	key, e := x509.MarshalPKCS8PrivateKey(server.PrivateKey)
	if e != nil {
		t.Fatal(e)
	}
	root, sign, _ := ed25519.GenerateKey(nil)
	receipt, rk, _ := ed25519.GenerateKey(nil)
	log, jk, _ := ed25519.GenerateKey(nil)
	policy, pk, _ := ed25519.GenerateKey(nil)
	wrap := make([]byte, 32)
	rand.Read(wrap)
	listen, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	address := listen.Addr().String()
	listen.Close()
	a := Activation{Stage: "development", UID: uint32(os.Geteuid()), Directory: data, Journal: journal, Address: address, Slots: 2, IssuedAt: time.Now().UTC(), ExpiresAt: time.Now().UTC().Add(5 * time.Minute), Binary: artifact.Digest(binary), Server: artifact.Digest(server.Certificate[0]), Client: artifact.Digest(worker.Certificate[0]), CA: artifact.Digest(ca), Wrapping: artifact.Digest(wrap), ReceiptID: "receipt", ReceiptKey: receipt, JournalID: "journal", JournalKey: log, VaultID: "vault", PolicyID: "policy", PolicyKey: policy}
	for _, pair := range [][2][]byte{{make([]byte, 32), jk.Seed()}, {rk.Seed(), make([]byte, 32)}} {
		bad := a
		bad.ReceiptKey = ed25519.NewKeyFromSeed(pair[0]).Public().(ed25519.PublicKey)
		bad.JournalKey = ed25519.NewKeyFromSeed(pair[1]).Public().(ed25519.PublicKey)
		if service, err := build(bad, nil, wrap, pair[0], pair[1]); err == nil {
			service.Close()
			t.Fatal("zero signer accepted")
		}
	}
	b, _ := json.Marshal(a)
	approval, _ := json.Marshal(envelope{b, ed25519.Sign(sign, append([]byte("superso.functions.gateway-activation/1\x00"), b...))})
	for name, value := range map[string][]byte{"activation.pub": root, "activation.json": approval, "gateway-key.pem": pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}), "gateway-cert.pem": pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate[0]}), "control-ca.pem": ca, "vault.key": wrap, "receipt.seed": rk.Seed(), "journal.seed": jk.Seed()} {
		if os.WriteFile(filepath.Join(role, name), value, 0400) != nil {
			t.Fatal("fixture file")
		}
	}
	ctx, done := context.WithTimeout(context.Background(), 20*time.Second)
	defer done()
	start := func() func() {
		c := exec.CommandContext(ctx, exe, "run", role)
		c.Env = []string{}
		if e := c.Start(); e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 100; i++ {
			probe, e := net.DialTimeout("tcp", address, 50*time.Millisecond)
			if e == nil {
				probe.Close()
				return func() {
					c.Process.Signal(os.Interrupt)
					if e := c.Wait(); e != nil {
						t.Fatal("drain", e)
					}
				}
			}
			time.Sleep(25 * time.Millisecond)
		}
		c.Process.Kill()
		c.Wait()
		t.Fatal("startup")
		return nil
	}
	check := exec.CommandContext(ctx, exe, "check", role)
	check.Env = []string{}
	if e := check.Run(); e != nil {
		t.Fatal("check", e)
	}
	p := &testPermit{key: pk}
	client := &Client{Address: address, ServerFingerprint: a.Server, TLS: &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{worker}, RootCAs: roots}, Policy: p, KeyPolicy: p, Quota: p, ReceiptKeys: map[string]ed25519.PublicKey{"receipt": receipt}}
	body := bytes.Repeat([]byte("fixture plaintext"), 10000)
	spec := g.ObjectSpec{ID: uuid.New(), ProjectID: uuid.New(), Environment: "development", Kind: "artifact", SizeBytes: int64(len(body)), SHA256: artifact.Digest(body)}
	func() {
		stop := start()
		defer stop()
		if _, e := client.Put(ctx, spec, bytes.NewReader(body)); e != nil || p.published.Load() != 1 {
			t.Fatal("put", e, p.published.Load())
		}
		if _, e := client.Stat(ctx, spec); e != nil {
			t.Fatal("stat", e)
		}
	}()
	entries, e := os.ReadDir(data)
	if e != nil || len(entries) == 0 {
		t.Fatal("missing custody")
	}
	for _, entry := range entries {
		raw, e := os.ReadFile(filepath.Join(data, entry.Name()))
		if e != nil || bytes.Contains(raw, []byte("fixture plaintext")) {
			t.Fatal("plaintext or unreadable object")
		}
	}
	func() {
		stop := start()
		defer stop()
		reader, _, e := client.Open(ctx, spec)
		if e != nil {
			t.Fatal("open", e)
		}
		got, e := io.ReadAll(reader)
		reader.Close()
		if e != nil || !bytes.Equal(got, body) {
			t.Fatal("roundtrip")
		}
		other := spec
		other.ProjectID = uuid.New()
		if _, _, e = client.Open(ctx, other); e == nil {
			t.Fatal("foreign object")
		}
		p.short.Store(true)
		expired, _, err := client.Open(ctx, spec)
		if err != nil {
			t.Fatal("short-lived reader", err)
		}
		p.short.Store(false)
		time.Sleep(600 * time.Millisecond)
		if n, e := io.Copy(io.Discard, expired); n != 0 || e == nil {
			t.Fatal("expired read", n)
		}
		expired.Close()
		readCtx, stopRead := context.WithCancel(ctx)
		cancelled, _, err := client.Open(readCtx, spec)
		if err != nil {
			t.Fatal(err)
		}
		stopRead()
		if n, e := io.Copy(io.Discard, cancelled); n != 0 || e == nil {
			t.Error("cancelled bytes released", n)
		}
		cancelled.Close()
		revoked, _, err := client.Open(ctx, spec)
		if err != nil {
			t.Fatal(err)
		}
		p.denied.Store(true)
		if n, e := io.Copy(io.Discard, revoked); n != 0 || e == nil {
			t.Error("revoked after open", n)
		}
		revoked.Close()
		if _, _, e = client.Open(ctx, spec); e == nil {
			t.Fatal("revoked")
		}
	}()
	if os.Chmod(filepath.Join(role, "vault.key"), 0644) != nil {
		t.Fatal("mode")
	}
	check = exec.CommandContext(ctx, exe, "check", role)
	check.Env = []string{}
	if e := check.Run(); e == nil || check.ProcessState.ExitCode() != 78 {
		t.Fatal("unprotected material accepted")
	}
}
