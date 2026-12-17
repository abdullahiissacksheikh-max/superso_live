package gatewayrpc

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"hash"
	"io"
	"net"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildplane"
	g "superso.io/core/internal/modules/functions/gateway"
	"sync"
	"time"
)

type Client struct {
	Address, ServerFingerprint string
	TLS                        *tls.Config
	Policy                     g.Attestor
	KeyPolicy                  g.KeyPolicy
	Quota                      g.Quota
	ReceiptKeys                map[string]ed25519.PublicKey
}

var _ buildplane.Gateway = (*Client)(nil)

func (c *Client) Put(ctx context.Context, s g.ObjectSpec, body io.Reader) (g.Signed, error) {
	if body == nil {
		return g.Signed{}, g.ErrDenied
	}
	_, proof, e := c.exchange(ctx, "put", s, body)
	return proof, e
}
func (c *Client) Stat(ctx context.Context, s g.ObjectSpec) (g.Signed, error) {
	_, proof, e := c.exchange(ctx, "stat", s, nil)
	return proof, e
}
func (c *Client) Open(ctx context.Context, s g.ObjectSpec) (io.ReadCloser, g.Signed, error) {
	return c.exchange(ctx, "open", s, nil)
}
func (c *Client) exchange(ctx context.Context, op string, want g.ObjectSpec, input io.Reader) (io.ReadCloser, g.Signed, error) {
	var none g.Signed
	spec, e := canonical(want)
	if e != nil || ctx == nil || ctx.Err() != nil || !c.Configured() {
		return nil, none, g.ErrDenied
	}
	config := c.TLS.Clone()
	config.ServerName, _, _ = net.SplitHostPort(c.Address)
	d := net.Dialer{Timeout: 3 * time.Second}
	raw, e := d.DialContext(ctx, "tcp", c.Address)
	if e != nil {
		return nil, none, g.ErrUnavailable
	}
	conn := tls.Client(raw, config)
	bounded, finish := bound(ctx, conn)
	transferred := false
	defer func() {
		if !transferred {
			finish()
		}
	}()
	if !authenticate(bounded, conn, c.ServerFingerprint) || send(conn, frame{Op: op, Spec: spec}) != nil {
		return nil, none, g.ErrUnavailable
	}
	var buf []byte
	if op == "put" {
		buf, e = io.ReadAll(io.LimitReader(input, spec.SizeBytes+1))
		defer clear(buf)
		if e != nil || int64(len(buf)) != spec.SizeBytes || artifact.Digest(buf) != spec.SHA256 {
			return nil, none, g.ErrIntegrity
		}
	}
	var expiry time.Time
	var reservation string
	var authorized, published, transmitted bool
	for calls := 0; calls < 16384 && bounded.Err() == nil; calls++ {
		f, e := receive(conn)
		if e != nil {
			return nil, none, g.ErrUnavailable
		}
		reply := frame{Op: "allow"}
		if f.Spec != spec && !(f.Spec == (g.ObjectSpec{}) && (f.Op == "key" || f.Op == "body" || f.Op == "reader" || f.Op == "complete")) {
			return nil, none, g.ErrDenied
		}
		switch f.Op {
		case "policy":
			if f.Purpose != op {
				return nil, none, g.ErrDenied
			}
			decision, e := c.Policy.Attest(bounded, op, spec, f.Host)
			if e != nil {
				return nil, none, g.ErrDenied
			}
			var permit g.PolicyClaim
			if json.Unmarshal(decision.Payload, &permit) != nil || !permit.ExpiresAt.After(time.Now()) {
				return nil, none, g.ErrDenied
			}
			if expiry.IsZero() || permit.ExpiresAt.Before(expiry) {
				expiry = permit.ExpiresAt
			}
			reply.Signed = &decision
			authorized = true
		case "key":
			if !authorized || f.ID == "" || len(f.ID) > 128 {
				return nil, none, g.ErrDenied
			}
			if !(f.Purpose == "object-key" && f.Spec == spec || (f.Purpose == "object-metadata" || f.Purpose == "superso.functions.private-object/1") && f.Spec == (g.ObjectSpec{})) {
				return nil, none, g.ErrDenied
			}
			if c.KeyPolicy.Allow(bounded, f.ID, f.Spec, f.Purpose) != nil {
				return nil, none, g.ErrDenied
			}
		case "reserve":
			if !authorized || op != "put" || reservation != "" || f.N < spec.SizeBytes || f.N > spec.SizeBytes+(2<<20) {
				return nil, none, g.ErrDenied
			}
			reservation, e = c.Quota.Reserve(bounded, spec, f.N)
			if e != nil || reservation == "" || len(reservation) > 256 {
				return nil, none, g.ErrQuota
			}
			reply.ID = reservation
		case "published", "aborted":
			if op != "put" || published || reservation == "" || reservation != f.ID {
				return nil, none, g.ErrDenied
			}
			if f.Op == "aborted" {
				_ = c.Quota.Aborted(bounded, reservation, spec)
				return nil, none, g.ErrUnavailable
			}
			if c.Quota.Published(bounded, reservation, spec) != nil {
				return nil, none, g.ErrQuota
			}
			published = true
		case "body":
			if op != "put" || transmitted || !authorized || published || reservation == "" || f.N != spec.SizeBytes {
				return nil, none, g.ErrDenied
			}
			if n, e := conn.Write(buf); e != nil || n != len(buf) {
				return nil, none, g.ErrUnavailable
			}
			transmitted = true
			continue
		case "reader":
			if op != "open" || !authorized || !receipt(f.Signed, spec, c.ReceiptKeys) {
				return nil, none, g.ErrDenied
			}
			var r g.ObjectReceipt
			if json.Unmarshal(f.Signed.Payload, &r) != nil {
				return nil, none, g.ErrDenied
			}
			if r.ExpiresAt.Before(expiry) {
				expiry = r.ExpiresAt
			}
			readCtx, stop := context.WithDeadline(bounded, expiry)
			interrupt := context.AfterFunc(readCtx, func() { conn.Close() })
			transferred = true
			return &payload{client: c, ctx: readCtx, conn: conn, spec: spec, hash: sha256.New(), close: func() { interrupt(); stop(); finish() }}, *f.Signed, nil
		case "complete":
			if !authorized || op == "open" || op == "put" && !published || !receipt(f.Signed, spec, c.ReceiptKeys) || bounded.Err() != nil {
				return nil, none, g.ErrIntegrity
			}
			return nil, *f.Signed, nil
		default:
			return nil, none, g.ErrDenied
		}
		if send(conn, reply) != nil {
			return nil, none, g.ErrUnavailable
		}
	}
	return nil, none, g.ErrUnavailable
}

// The remote authenticated reader remains open. Every read requests at most
// one chunk and runs under the original permit and caller deadlines.
type payload struct {
	client *Client
	spec   g.ObjectSpec
	conn   *tls.Conn
	ctx    context.Context
	close  func()
	once   sync.Once
	mu     sync.Mutex
	read   int64
	hash   hash.Hash
	eof    bool
}

func (p *payload) Close() error { p.once.Do(p.close); return nil }
func (p *payload) Read(out []byte) (n int, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.eof {
		return 0, io.EOF
	}
	if len(out) == 0 {
		return 0, nil
	}
	defer func() {
		if err != nil {
			p.Close()
		}
	}()
	size := min(len(out), 64<<10)
	if p.ctx.Err() != nil || send(p.conn, frame{Op: "next", N: int64(size)}) != nil {
		return 0, g.ErrUnavailable
	}
	authorized, key := false, false
	for i := 0; i < 12; i++ {
		f, e := receive(p.conn)
		if e != nil || p.ctx.Err() != nil {
			return 0, g.ErrDenied
		}
		reply := frame{Op: "allow"}
		switch f.Op {
		case "policy":
			if f.Spec != p.spec || f.Purpose != "open" {
				return 0, g.ErrDenied
			}
			d, e := p.client.Policy.Attest(p.ctx, "open", p.spec, f.Host)
			if e != nil {
				return 0, g.ErrDenied
			}
			reply.Signed = &d
			authorized = true
		case "key":
			if f.Spec != p.spec || f.Purpose != "object-key" || p.client.KeyPolicy.Allow(p.ctx, f.ID, p.spec, f.Purpose) != nil {
				return 0, g.ErrDenied
			}
			key = true
		case "chunk":
			if !authorized || !key || f.N < 1 || f.N > int64(size) || p.read+f.N > p.spec.SizeBytes {
				return 0, g.ErrIntegrity
			}
			raw := make([]byte, f.N)
			defer clear(raw)
			if _, e = io.ReadFull(p.conn, raw); e != nil || p.ctx.Err() != nil {
				return 0, g.ErrUnavailable
			}
			p.hash.Write(raw)
			p.read += f.N
			return copy(out, raw), nil
		case "complete":
			if !authorized || !key || p.read != p.spec.SizeBytes || hex.EncodeToString(p.hash.Sum(nil)) != p.spec.SHA256 || !receipt(f.Signed, p.spec, p.client.ReceiptKeys) {
				return 0, g.ErrIntegrity
			}
			p.eof = true
			return 0, io.EOF
		default:
			return 0, g.ErrDenied
		}
		if send(p.conn, reply) != nil {
			return 0, g.ErrUnavailable
		}
	}
	return 0, g.ErrDenied
}

// Configured checks the private client shape only. No online permission or
// peer availability is inferred from construction.
func (c *Client) Configured() bool {
	return c != nil && private(c.Address) && secure(c.TLS) && c.TLS.RootCAs != nil && c.TLS.ServerName == "" && fingerprint(c.ServerFingerprint) && c.Policy != nil && c.KeyPolicy != nil && c.Quota != nil && len(c.ReceiptKeys) > 0
}
