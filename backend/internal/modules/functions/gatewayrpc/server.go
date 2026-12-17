package gatewayrpc

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	g "superso.io/core/internal/modules/functions/gateway"
	"sync"
	"time"
)

type connection struct{}
type callbacks struct{}

func ask(ctx context.Context, f frame) (frame, error) {
	c, ok := ctx.Value(connection{}).(*tls.Conn)
	if !ok || ctx.Err() != nil || send(c, f) != nil {
		return frame{}, g.ErrDenied
	}
	reply, e := receive(c)
	if e != nil || reply.Op != "allow" {
		return frame{}, g.ErrDenied
	}
	return reply, nil
}
func (callbacks) Attest(ctx context.Context, op string, spec g.ObjectSpec, h g.Host) (g.Signed, error) {
	r, e := ask(ctx, frame{Op: "policy", Purpose: op, Spec: spec, Host: h})
	if e != nil || r.Signed == nil {
		return g.Signed{}, g.ErrDenied
	}
	return *r.Signed, nil
}
func (callbacks) Allow(ctx context.Context, id string, spec g.ObjectSpec, purpose string) error {
	_, e := ask(ctx, frame{Op: "key", Purpose: purpose, Spec: spec, ID: id})
	return e
}
func (callbacks) Reserve(ctx context.Context, s g.ObjectSpec, n int64) (string, error) {
	r, e := ask(ctx, frame{Op: "reserve", Spec: s, N: n})
	return r.ID, e
}
func (callbacks) Published(ctx context.Context, id string, s g.ObjectSpec) error {
	_, e := ask(ctx, frame{Op: "published", ID: id, Spec: s})
	return e
}
func (callbacks) Aborted(ctx context.Context, id string, s g.ObjectSpec) error {
	_, e := ask(ctx, frame{Op: "aborted", ID: id, Spec: s})
	return e
}
func (callbacks) Erased(context.Context, g.ObjectSpec) error          { return g.ErrDenied }
func (callbacks) Reconcile(context.Context, g.ObjectSpec, bool) error { return g.ErrDenied }

type Service struct {
	store   *g.Store
	tls     *tls.Config
	pin     string
	expires time.Time
	slots   int
}

func (s *Service) Close() error { return s.store.Close() }
func (s *Service) Serve(ctx context.Context, l net.Listener) error {
	if l == nil {
		return g.ErrUnavailable
	}
	defer l.Close()
	if s == nil || s.store == nil || !secure(s.tls) || s.tls.ClientAuth != tls.RequireAndVerifyClientCert || s.tls.ClientCAs == nil || !private(l.Addr().String()) || s.slots < 1 || s.slots > 16 || !s.expires.After(time.Now()) {
		return g.ErrDenied
	}
	run, cancel := context.WithDeadline(ctx, s.expires)
	stop := context.AfterFunc(run, func() { l.Close() })
	defer stop()
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()
	slots := make(chan struct{}, s.slots)
	for {
		raw, e := l.Accept()
		if e != nil {
			if ctx.Err() != nil {
				return nil
			}
			return g.ErrUnavailable
		}
		select {
		case slots <- struct{}{}:
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-slots }()
				c := tls.Server(raw, s.tls)
				bounded, done := bound(run, c)
				defer done()
				if authenticate(bounded, c, s.pin) {
					s.handle(context.WithValue(bounded, connection{}, c), c)
				}
			}()
		default:
			raw.Close()
		}
	}
}
func (s *Service) handle(ctx context.Context, c *tls.Conn) {
	r, e := receive(c)
	if e != nil {
		return
	}
	spec, e := canonical(r.Spec)
	if e != nil || spec != r.Spec {
		return
	}
	var proof g.Signed
	switch r.Op {
	case "put":
		// Ask for bytes only after native authorization and quota reservation.
		proof, e = s.store.Put(ctx, spec, &upload{c: c, remaining: spec.SizeBytes})
	case "stat":
		proof, e = s.store.Stat(ctx, spec)
	case "open":
		var body io.ReadCloser
		body, proof, e = s.store.Open(ctx, spec)
		if e != nil {
			return
		}
		defer body.Close()
		if send(c, frame{Op: "reader", Signed: &proof}) != nil {
			return
		}
		buf := make([]byte, 64<<10)
		defer clear(buf)
		var total int64
		for {
			next, err := receive(c)
			if err != nil || next.Op != "next" || next.N < 1 || next.N > int64(len(buf)) {
				return
			}
			n, err := body.Read(buf[:next.N])
			if n > 0 {
				total += int64(n)
				if total > spec.SizeBytes || send(c, frame{Op: "chunk", N: int64(n)}) != nil {
					return
				}
				if wrote, e := c.Write(buf[:n]); e != nil || wrote != n {
					return
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil || n == 0 {
				return
			}
		}
		if total != spec.SizeBytes {
			return
		}
	default:
		return
	}
	if e == nil && ctx.Err() == nil {
		_ = send(c, frame{Op: "complete", Signed: &proof})
	}
}

type upload struct {
	c         *tls.Conn
	remaining int64
	started   bool
}

func (u *upload) Read(p []byte) (int, error) {
	if u.remaining == 0 {
		return 0, io.EOF
	}
	if !u.started {
		u.started = true
		if e := send(u.c, frame{Op: "body", N: u.remaining}); e != nil {
			return 0, e
		}
	}
	if int64(len(p)) > u.remaining {
		p = p[:u.remaining]
	}
	n, e := u.c.Read(p)
	u.remaining -= int64(n)
	if e == io.EOF && u.remaining > 0 {
		e = g.ErrIntegrity
	}
	return n, e
}
