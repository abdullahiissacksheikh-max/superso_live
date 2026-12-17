package workerapi

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"testing"
	"time"
)

func controlTLSFixture(t *testing.T, now time.Time, usage x509.ExtKeyUsage) (cert, key, ca []byte) {
	t.Helper()
	caPub, caKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1),
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IsCA: true,
		BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, template, template, caPub, caKey)
	if err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2),
		NotBefore: template.NotBefore, NotAfter: template.NotAfter,
		DNSNames: []string{"control.example.test"}, ExtKeyUsage: []x509.ExtKeyUsage{usage},
		KeyUsage: x509.KeyUsageDigitalSignature}
	certDER, err := x509.CreateCertificate(rand.Reader, leaf, template, pub, caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}),
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})
}

func TestControlTLSUsesOnlyVerifiedClientTrust(t *testing.T) {
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	cert, key, ca := controlTLSFixture(t, now, x509.ExtKeyUsageServerAuth)
	config, err := NewControlTLS(cert, key, ca, "control.example.test", now)
	if err != nil || config.MinVersion != tls.VersionTLS13 || config.ClientAuth != tls.RequireAndVerifyClientCert ||
		config.ClientCAs == nil || len(config.Certificates) != 1 || config.InsecureSkipVerify || config.GetConfigForClient != nil {
		t.Fatal("expected dedicated verified-client configuration", err)
	}
}
func TestControlTLSRejectsInvalidPurposeAndMalformedRoots(t *testing.T) {
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	cert, key, ca := controlTLSFixture(t, now, x509.ExtKeyUsageServerAuth)
	badPurpose, badKey, _ := controlTLSFixture(t, now, x509.ExtKeyUsageClientAuth)
	for _, test := range []struct {
		name             string
		cert, key, roots []byte
		host             string
		time             time.Time
	}{
		{"wrong name", cert, key, ca, "other.example.test", now},
		{"expired", cert, key, ca, "control.example.test", now.Add(time.Hour)},
		{"wrong purpose", badPurpose, badKey, ca, "control.example.test", now},
		{"client leaf as CA", cert, key, cert, "control.example.test", now},
		{"duplicate CA", cert, key, append(append([]byte(nil), ca...), ca...), "control.example.test", now},
		{"overlapping delimiters", cert, key, append([]byte("-----BEGIN CERTIFICATE-----END CERTIFICATE-----"), ca...), "control.example.test", now},

		{"malformed earlier PEM", cert, key, append([]byte(`-----BEGIN CERTIFICATE-----
invalid
-----END CERTIFICATE-----
`), ca...), "control.example.test", now},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got, err := NewControlTLS(test.cert, test.key, test.roots, test.host, test.time); got != nil || err != ErrUnavailable {
				t.Fatal("invalid credential input must fail closed")
			}
		})
	}
}
