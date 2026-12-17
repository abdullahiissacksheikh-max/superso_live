// Package gatewayrpc carries one native object operation per mutually
// authenticated connection. The native caller owns current actor authority
// and quota. The gateway alone owns vault and receipt keys.
package gatewayrpc

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"net"
	"net/netip"
	"superso.io/core/internal/modules/functions/artifact"
	g "superso.io/core/internal/modules/functions/gateway"
	fn "superso.io/core/internal/modules/functions/runtime"
	"time"
)

type frame struct {
	Op      string
	Spec    g.ObjectSpec
	Host    g.Host
	Purpose string
	ID      string
	N       int64
	Signed  *g.Signed
}

func send(w io.Writer, f frame) error {
	b, e := json.Marshal(f)
	if e != nil || len(b) > 32768 || binary.Write(w, binary.BigEndian, uint32(len(b))) != nil {
		return g.ErrUnavailable
	}
	if n, e := w.Write(b); e != nil || n != len(b) {
		return g.ErrUnavailable
	}
	return nil
}
func receive(r io.Reader) (frame, error) {
	var n uint32
	var f frame
	if binary.Read(r, binary.BigEndian, &n) != nil || n < 2 || n > 32768 {
		return f, g.ErrDenied
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil || fn.ValidateJSON(b, 32768) != nil || json.Unmarshal(b, &f) != nil || f.Op == "" {
		return frame{}, g.ErrDenied
	}
	return f, nil
}
func canonical(spec g.ObjectSpec) (g.ObjectSpec, error) {
	limit, ok := map[string]int64{"source": 10 << 20, "artifact": 100 << 20, "log": 64 << 10, "input": 256 << 10, "result": 256 << 10}[spec.Kind]
	if !ok || spec.ProjectID == uuid.Nil || spec.ID == uuid.Nil || spec.SizeBytes < 0 || spec.SizeBytes > limit || !fingerprint(spec.SHA256) || (spec.Environment != "production" && spec.Environment != "development") {
		return g.ObjectSpec{}, g.ErrDenied
	}
	path := "private/" + spec.ProjectID.String() + "/" + spec.Environment + "/" + spec.Kind + "/" + spec.SHA256 + "/" + spec.ID.String()
	if spec.StorageKey != "" && spec.StorageKey != path {
		return g.ObjectSpec{}, g.ErrDenied
	}
	spec.StorageKey = path
	return spec, nil
}
func fingerprint(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func private(addr string) bool {
	a, e := netip.ParseAddrPort(addr)
	return e == nil && a.Port() != 0 && a.Addr().Zone() == "" && (a.Addr().IsPrivate() || a.Addr().IsLoopback())
}
func authenticate(ctx context.Context, c *tls.Conn, pin string) bool {
	if !fingerprint(pin) || c.HandshakeContext(ctx) != nil {
		return false
	}
	s := c.ConnectionState()
	return s.Version == tls.VersionTLS13 && len(s.VerifiedChains) > 0 && len(s.PeerCertificates) > 0 && artifact.Digest(s.PeerCertificates[0].Raw) == pin
}
func secure(config *tls.Config) bool {
	return config != nil && config.MinVersion == tls.VersionTLS13 && !config.InsecureSkipVerify && len(config.Certificates) == 1 && config.GetConfigForClient == nil && config.GetCertificate == nil && config.GetClientCertificate == nil
}
func bound(ctx context.Context, c net.Conn) (context.Context, func()) {
	ctx, stop := context.WithTimeout(ctx, 35*time.Second)
	end, _ := ctx.Deadline()
	_ = c.SetDeadline(end)
	interrupt := context.AfterFunc(ctx, func() { c.Close() })
	return ctx, func() { interrupt(); stop(); c.Close() }
}
func receipt(s *g.Signed, spec g.ObjectSpec, keys map[string]ed25519.PublicKey) bool {
	if s == nil || len(keys[s.KeyID]) != 32 || !ed25519.Verify(keys[s.KeyID], append([]byte("superso.functions.private-object/1\x00"), s.Payload...), s.Signature) {
		return false
	}
	var r g.ObjectReceipt
	now := time.Now()
	return json.Unmarshal(s.Payload, &r) == nil && r.Object == spec && r.EncryptionProtocol == g.Protocol && fingerprint(r.EvidenceSHA256) && !r.IssuedAt.After(now.Add(2*time.Second)) && r.ExpiresAt.After(now) && r.ExpiresAt.After(r.IssuedAt) && r.ExpiresAt.Sub(r.IssuedAt) <= time.Minute
}
