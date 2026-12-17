package nativeassembly

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"math/big"
	"net"
	"testing"
	"time"
)

func TestRecoveryAssemblyRejectsMutableCertificateCallback(t *testing.T) {
	c := factoryConfig(t, &sql.DB{})
	calls := 0
	c.TLS.GetCertificate = func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
		calls++
		return &c.TLS.Certificates[0], nil
	}
	a, err := New(c)
	if err == nil || a != nil {
		// The callback retained by Clone can reach original mutable certificate
		// bytes even though the ordinary Certificates slice is detached.
		c.TLS.Certificates[0].Certificate[0][0] ^= 255
		got, callbackErr := a.Private.TLS.GetCertificate(&tls.ClientHelloInfo{ServerName: "localhost"})
		if callbackErr != nil || got != &c.TLS.Certificates[0] || got.Certificate[0][0] == a.Private.TLS.Certificates[0].Certificate[0][0] {
			t.Fatal("review reproduction did not reach mutable certificate alias")
		}
		t.Fatal("constructor admitted callback replacing detached TLS certificate with caller-owned mutable state")
	}
	if calls != 0 {
		t.Fatal("constructor performed callback IO")
	}
}

func TestRecoveryAssemblyRejectsCertificateClockOverride(t *testing.T) {
	c := factoryConfig(t, &sql.DB{})
	now := time.Now()
	old := now.Add(-2 * time.Hour)
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(201), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: now.Add(-3 * time.Hour), NotAfter: now.Add(time.Hour)}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, public, private)
	if err != nil {
		t.Fatal(err)
	}
	root, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	client := &x509.Certificate{SerialNumber: big.NewInt(202), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, NotBefore: now.Add(-3 * time.Hour), NotAfter: now.Add(-time.Hour)}
	clientDER, err := x509.CreateCertificate(rand.Reader, client, ca, public, private)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(root)
	c.TLS.ClientCAs = pool
	c.TLS.Time = func() time.Time { return old }
	a, err := New(c)
	if err == nil || a != nil {
		left, right := net.Pipe()
		defer left.Close()
		defer right.Close()
		left.SetDeadline(now.Add(3 * time.Second))
		right.SetDeadline(now.Add(3 * time.Second))
		server := tls.Server(left, a.Private.TLS)
		// Only the in-memory test client's server verification is omitted; the
		// server must perform its real RequireAndVerifyClientCert validation.
		peer := tls.Client(right, &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true, Certificates: []tls.Certificate{{Certificate: [][]byte{clientDER, caDER}, PrivateKey: private}}})
		done := make(chan error, 1)
		go func() { done <- server.Handshake() }()
		clientErr := peer.Handshake()
		serverErr := <-done
		if clientErr != nil || serverErr != nil {
			t.Fatalf("review reproduction did not establish expired-client TLS: client=%v server=%v", clientErr, serverErr)
		}
		if !server.ConnectionState().PeerCertificates[0].NotAfter.Before(now) {
			t.Fatal("review client certificate was not expired")
		}
		t.Fatal("constructor admitted TLS clock override and authenticated an expired client certificate")
	}
}
