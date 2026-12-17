package workerapi

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"time"
)

const (
	controlPEMLimit   = 64 << 10
	controlMaximumCAs = 16
)

// NewControlTLS constructs a private server transport from credential bytes
// supplied by the authorized role loader. It uses a dedicated client trust
// set, without system roots or an unauthenticated fallback. The caller must
// validate credential custody, enrollment and stage/host identity separately.
func NewControlTLS(certPEM, keyPEM, clientCAPEM []byte, serverName string, now time.Time) (*tls.Config, error) {
	if len(certPEM) == 0 || len(certPEM) > controlPEMLimit ||
		len(keyPEM) == 0 || len(keyPEM) > controlPEMLimit ||
		len(clientCAPEM) == 0 || len(clientCAPEM) > controlPEMLimit ||
		len(serverName) == 0 || len(serverName) > 253 || now.IsZero() {
		return nil, ErrUnavailable
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil || len(pair.Certificate) == 0 || len(pair.Certificate) > controlMaximumCAs {
		return nil, ErrUnavailable
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || leaf.IsCA || now.Before(leaf.NotBefore) || !now.Before(leaf.NotAfter) ||
		leaf.VerifyHostname(serverName) != nil || !hasExplicitControlUsage(leaf, x509.ExtKeyUsageServerAuth) {
		return nil, ErrUnavailable
	}
	roots := x509.NewCertPool()
	seen := map[string]struct{}{}
	rest := bytes.TrimSpace(clientCAPEM)
	for len(rest) > 0 {
		if len(seen) >= controlMaximumCAs || !bytes.HasPrefix(rest, []byte("-----BEGIN CERTIFICATE-----")) {
			return nil, ErrUnavailable
		}
		block, remaining := pem.Decode(rest)
		if block == nil || block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
			return nil, ErrUnavailable
		}
		// Decode can skip a malformed earlier block. Compare the first delimiter
		// span so a valid later block cannot hide a malformed prefix.
		const end = "-----END CERTIFICATE-----"
		cut := bytes.Index(rest, []byte(end))
		if cut < len("-----BEGIN CERTIFICATE-----") || bytes.Contains(rest[len("-----BEGIN CERTIFICATE-----"):cut], []byte("-----BEGIN")) || !bytes.Equal(bytes.TrimSpace(rest[cut+len(end):]), bytes.TrimSpace(remaining)) {
			return nil, ErrUnavailable
		}
		ca, err := x509.ParseCertificate(block.Bytes)
		if err != nil || !ca.BasicConstraintsValid || !ca.IsCA || ca.KeyUsage&x509.KeyUsageCertSign == 0 ||
			now.Before(ca.NotBefore) || !now.Before(ca.NotAfter) {
			return nil, ErrUnavailable
		}
		key := string(ca.Raw)
		if _, duplicate := seen[key]; duplicate {
			return nil, ErrUnavailable
		}
		seen[key] = struct{}{}
		roots.AddCert(ca)
		rest = bytes.TrimSpace(remaining)
	}
	if len(seen) == 0 {
		return nil, ErrUnavailable
	}
	pair.Leaf = leaf
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    roots,
		Certificates: []tls.Certificate{pair},
	}, nil
}

func hasExplicitControlUsage(cert *x509.Certificate, purpose x509.ExtKeyUsage) bool {
	for _, usage := range cert.ExtKeyUsage {
		if usage == purpose {
			return true
		}
	}
	return false
}
