package service

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var meshLabel = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")
var invalidMesh = errors.New("invalid media owner transport")

type ownerMesh struct {
	local    string
	names    map[string]string
	roots    *x509.CertPool
	identity tls.Certificate
}

func loadMesh(name string, routes map[string]string) (*ownerMesh, error) {
	certPath, keyPath, caPath := os.Getenv("MEDIA_NODE_TLS_CERT"), os.Getenv("MEDIA_NODE_TLS_KEY"), os.Getenv("MEDIA_NODE_TLS_CA")
	if certPath == "" && keyPath == "" && caPath == "" {
		return nil, nil
	}
	if routes[name] == "" || !filepath.IsAbs(certPath) || !filepath.IsAbs(keyPath) || !filepath.IsAbs(caPath) {
		return nil, invalidMesh
	}
	m := &ownerMesh{local: routes[name], names: map[string]string{}, roots: x509.NewCertPool()}
	for id, target := range routes {
		if !meshLabel.MatchString(id) {
			return nil, invalidMesh
		}
		m.names[target] = id + ".media.internal"
	}
	for _, path := range []string{certPath, keyPath, caPath} {
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 || path == keyPath && info.Mode().Perm()&0077 != 0 {
			return nil, invalidMesh
		}
	}
	ca, err := os.ReadFile(caPath)
	if err != nil || !m.roots.AppendCertsFromPEM(ca) {
		return nil, invalidMesh
	}
	pair, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, invalidMesh
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || !meshIdentity(leaf, m.names[m.local]) {
		return nil, invalidMesh
	}
	inter := x509.NewCertPool()
	for _, raw := range pair.Certificate[1:] {
		cert, e := x509.ParseCertificate(raw)
		if e != nil {
			return nil, invalidMesh
		}
		inter.AddCert(cert)
	}
	for _, usage := range []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth} {
		if _, err := leaf.Verify(x509.VerifyOptions{Roots: m.roots, Intermediates: inter, KeyUsages: []x509.ExtKeyUsage{usage}}); err != nil {
			return nil, invalidMesh
		}
	}
	m.identity = pair
	return m, nil
}
func meshIdentity(cert *x509.Certificate, expected string) bool {
	return !cert.IsCA && len(cert.DNSNames) == 1 && cert.DNSNames[0] == expected && !strings.Contains(expected, "*")
}

func (s *MediaServices) OwnerClientTLS(target string) (*tls.Config, error) {
	if s.mesh == nil {
		a, e := netip.ParseAddrPort(target)
		if e != nil || !a.Addr().IsLoopback() {
			return nil, invalidMesh
		}
		return nil, nil
	}
	m := s.mesh
	name := m.names[target]
	if name == "" || target == m.local {
		return nil, invalidMesh
	}
	return &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: m.roots, Certificates: []tls.Certificate{m.identity}, ServerName: name,
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 || !meshIdentity(cs.PeerCertificates[0], name) {
				return invalidMesh
			}
			return nil
		}}, nil
}

func (s *MediaServices) OwnerServerTLS() (string, *tls.Config) {
	m := s.mesh
	if m == nil {
		return "", nil
	}
	return m.local, &tls.Config{MinVersion: tls.VersionTLS13, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: m.roots, Certificates: []tls.Certificate{m.identity},
		VerifyConnection: func(cs tls.ConnectionState) error {
			if cs.ServerName != m.names[m.local] || len(cs.PeerCertificates) == 0 {
				return invalidMesh
			}
			for target, peer := range m.names {
				if target != m.local && meshIdentity(cs.PeerCertificates[0], peer) {
					return nil
				}
			}
			return invalidMesh
		}}
}
