package gatewayrpc

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"time"

	"superso.io/core/internal/modules/functions/artifact"
	g "superso.io/core/internal/modules/functions/gateway"
	"superso.io/core/internal/modules/functions/workerconfig"
)

// Activation is canonical JSON with public pins only. The signing authority
// is provisioned separately from policy, receipt, journal and vault keys.
type Activation struct {
	Stage, Address, Directory, Journal      string
	UID                                     uint32
	Slots                                   int
	IssuedAt, ExpiresAt                     time.Time
	Binary, Server, Client, CA, Wrapping    string
	ReceiptID, JournalID, VaultID, PolicyID string
	ReceiptKey, JournalKey, PolicyKey       ed25519.PublicKey
}
type envelope struct{ Payload, Signature []byte }

func validate(a Activation, root ed25519.PublicKey, now time.Time) bool {
	if a.Stage != "development" && a.Stage != "staging" && a.Stage != "production" || !private(a.Address) || a.Slots < 1 || a.Slots > 16 || a.UID == 0 || a.UID == ^uint32(0) || a.IssuedAt.After(now) || !a.ExpiresAt.After(now) || a.ExpiresAt.Sub(a.IssuedAt) > 24*time.Hour {
		return false
	}
	seen := map[string]bool{"": true, string(make([]byte, 32)): true}
	for _, id := range []string{a.ReceiptID, a.JournalID, a.VaultID, a.PolicyID, a.Binary, a.Server, a.Client, a.CA, a.Wrapping} {
		if seen[id] || len(id) > 80 {
			return false
		}
		seen[id] = true
	}
	for _, digest := range []string{a.Binary, a.Server, a.Client, a.CA, a.Wrapping} {
		if !fingerprint(digest) {
			return false
		}
	}
	for _, key := range []ed25519.PublicKey{root, a.ReceiptKey, a.JournalKey, a.PolicyKey} {
		if len(key) != 32 || seen[string(key)] {
			return false
		}
		seen[string(key)] = true
	}
	return true
}
func open(dir string) (*Service, string, error) {
	real, e := filepath.EvalSymlinks(dir)
	if e != nil || real != dir || !filepath.IsAbs(dir) {
		return nil, "", g.ErrDenied
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return nil, "", g.ErrDenied
	}
	defer root.Close()
	read := func(name string, limit int) []byte { v, _ := workerconfig.ReadServiceFile(root, name, limit); return v }
	pub := read("activation.pub", 32)
	var doc envelope
	var a Activation
	if len(pub) != 32 || json.Unmarshal(read("activation.json", 65536), &doc) != nil || !ed25519.Verify(pub, append([]byte("superso.functions.gateway-activation/1\x00"), doc.Payload...), doc.Signature) || json.Unmarshal(doc.Payload, &a) != nil || !validate(a, pub, time.Now()) || a.UID != uint32(os.Geteuid()) {
		return nil, "", g.ErrDenied
	}
	canonical, _ := json.Marshal(a)
	if !bytes.Equal(doc.Payload, canonical) {
		return nil, "", g.ErrDenied
	}
	for _, path := range []string{a.Directory, a.Journal} {
		if p, e := filepath.EvalSymlinks(path); e != nil || p != path || !filepath.IsAbs(path) || p == "/" || nested(p, dir) || nested(dir, p) {
			return nil, "", g.ErrDenied
		}
	}
	executable, e := os.Executable()
	if e != nil {
		return nil, "", g.ErrDenied
	}
	binary, e := os.ReadFile(executable)
	if e != nil || artifact.Digest(binary) != a.Binary {
		return nil, "", g.ErrDenied
	}
	key := read("gateway-key.pem", 65536)
	defer clear(key)
	cert, e := tls.X509KeyPair(read("gateway-cert.pem", 65536), key)
	if e != nil || artifact.Digest(cert.Certificate[0]) != a.Server {
		return nil, "", g.ErrDenied
	}
	leaf, e := x509.ParseCertificate(cert.Certificate[0])
	ip, _, _ := net.SplitHostPort(a.Address)
	ca := read("control-ca.pem", 65536)
	roots := x509.NewCertPool()
	if e != nil || leaf.NotAfter.Before(a.ExpiresAt) || leaf.NotBefore.After(time.Now()) || leaf.VerifyHostname(ip) != nil || artifact.Digest(ca) != a.CA || !roots.AppendCertsFromPEM(ca) {
		return nil, "", g.ErrDenied
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots, SessionTicketsDisabled: true}
	wrap, sign, journal := read("vault.key", 32), read("receipt.seed", 32), read("journal.seed", 32)
	defer clear(wrap)
	defer clear(sign)
	defer clear(journal)
	service, e := build(a, cfg, wrap, sign, journal)
	return service, a.Address, e
}
func nested(parent, child string) bool {
	rel, e := filepath.Rel(parent, child)
	return e != nil || filepath.IsLocal(rel)
}
func build(a Activation, cfg *tls.Config, wrap, sign, journal []byte) (*Service, error) {
	if len(wrap) != 32 || len(sign) != 32 || len(journal) != 32 || bytes.Equal(sign, make([]byte, 32)) || bytes.Equal(journal, make([]byte, 32)) || bytes.Equal(wrap, make([]byte, 32)) || bytes.Equal(wrap, sign) || bytes.Equal(wrap, journal) || bytes.Equal(sign, journal) || artifact.Digest(wrap) != a.Wrapping {
		return nil, g.ErrDenied
	}
	rk, jk := ed25519.NewKeyFromSeed(sign), ed25519.NewKeyFromSeed(journal)
	defer clear(rk)
	defer clear(jk)
	if !rk.Public().(ed25519.PublicKey).Equal(a.ReceiptKey) || !jk.Public().(ed25519.PublicKey).Equal(a.JournalKey) {
		return nil, g.ErrDenied
	}
	hooks := callbacks{}
	v, e := g.NewAESVault(a.VaultID, map[string][]byte{a.VaultID: wrap}, hooks)
	if e != nil {
		return nil, e
	}
	r, e := g.NewEdSigner(a.ReceiptID, rk, hooks)
	if e != nil {
		return nil, e
	}
	j, e := g.NewEdSigner(a.JournalID, jk, hooks)
	if e != nil {
		return nil, e
	}
	store, e := g.New(g.Options{Directory: a.Directory, RevocationDirectory: a.Journal, Policy: hooks, Quota: hooks, Vault: v, Signer: r, JournalSigner: j, PolicyKeys: map[string]ed25519.PublicKey{a.PolicyID: a.PolicyKey}, SignerKeys: map[string]ed25519.PublicKey{a.ReceiptID: a.ReceiptKey}, JournalKeys: map[string]ed25519.PublicKey{a.JournalID: a.JournalKey}})
	if e != nil {
		return nil, e
	}
	return &Service{store: store, tls: cfg, pin: a.Client, expires: a.ExpiresAt, slots: a.Slots}, nil
}
func Run(ctx context.Context, dir string, check bool) error {
	if ctx == nil || ctx.Err() != nil {
		return g.ErrDenied
	}
	s, address, e := open(dir)
	if e != nil {
		return e
	}
	defer s.Close()
	if check {
		return nil
	}
	l, e := net.Listen("tcp", address)
	if e != nil {
		return g.ErrUnavailable
	}
	return s.Serve(ctx, l)
}
