package tests

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"github.com/google/uuid"
	"math/big"
	"os"
	"path/filepath"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/service"
	"testing"
	"time"
)

// Disposable local trust domain. No workstation or service credentials.
func memberFixture(t *testing.T) string {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "member.pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEDIA_MEMBERSHIP_SIGNER_FILE", path)
	return base64.RawURLEncoding.EncodeToString(pub)
}
func meshFixture(t *testing.T) func(string) {
	t.Helper()
	root := t.TempDir()
	write := func(name, kind string, data []byte) string {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: data}), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	now := time.Now()
	keypair := func() (ed25519.PublicKey, ed25519.PrivateKey) {
		pub, key, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return pub, key
	}
	pub, key := keypair()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true}
	rootDER, err := x509.CreateCertificate(rand.Reader, ca, ca, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEDIA_NODE_TLS_CA", write("ca.pem", "CERTIFICATE", rootDER))
	serial := int64(1)
	return func(name string) {
		serial++
		pub, private := keypair()
		template := &x509.Certificate{SerialNumber: big.NewInt(serial), DNSNames: []string{name + ".media.internal"}, NotBefore: ca.NotBefore, NotAfter: ca.NotAfter, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth}}
		der, err := x509.CreateCertificate(rand.Reader, template, ca, pub, key)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := x509.MarshalPKCS8PrivateKey(private)
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("MEDIA_NODE_TLS_CERT", write(name+".crt", "CERTIFICATE", der))
		t.Setenv("MEDIA_NODE_TLS_KEY", write(name+".key", "PRIVATE KEY", raw))
	}
}

func TestMediaNodeIdentities(t *testing.T) {
	cert := meshFixture(t)
	t.Setenv("MEDIA_NODE_ID", "primary")
	t.Setenv("MEDIA_NODE_ROUTES", "primary=127.0.0.1:8101,other=127.0.0.1:8102")
	t.Setenv("MEDIA_NODE_CAPACITY", "2")
	t.Setenv("MEDIA_NODE_REGION", uuid.NewString())
	e := getEnv(t)
	svc, err := service.NewMediaServices(e.db, testJWTSecret, engine.NetworkConfig{LoopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	cert("other")
	if svc.ConfigureNode(ctx) == nil {
		t.Fatal("wrong identity accepted")
	}
	cert("primary")
	if err := svc.ConfigureNode(ctx); err != nil {
		t.Fatal(err)
	}
	defer svc.StopNode(ctx)
	addr, server := svc.OwnerServerTLS()
	if addr != "127.0.0.1:8101" || server.ClientAuth != tls.RequireAndVerifyClientCert || server.MinVersion != tls.VersionTLS13 {
		t.Fatal("server TLS policy")
	}
	client, err := svc.OwnerClientTLS("127.0.0.1:8102")
	if err != nil || client.ServerName != "other.media.internal" || client.MinVersion != tls.VersionTLS13 || client.InsecureSkipVerify {
		t.Fatal("client TLS policy")
	}
	if _, err := svc.OwnerClientTLS("127.0.0.1:8103"); err == nil {
		t.Fatal("unknown destination")
	}
	for _, san := range []string{"*.media.internal", "primary.media.internal", "absent.media.internal"} {
		state := tls.ConnectionState{ServerName: "primary.media.internal", PeerCertificates: []*x509.Certificate{{DNSNames: []string{san}}}}
		if server.VerifyConnection(state) == nil || client.VerifyConnection(state) == nil {
			t.Fatal("unapproved peer accepted", san)
		}
	}
}
