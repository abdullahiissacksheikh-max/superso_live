package workerapi

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

type inertControlListener struct {
	closed bool
	closes int
}

func (*inertControlListener) Accept() (net.Conn, error) { panic("unexpected accept") }
func (*inertControlListener) Addr() net.Addr            { return nil }
func (l *inertControlListener) Close() error            { l.closed = true; l.closes++; return nil }

func TestRunControlRejectsIncompleteOptionsWithoutServing(t *testing.T) {
	l := new(inertControlListener)
	if err := RunControl(context.Background(), l, Options{}, time.Second); err != ErrUnavailable || !l.closed {
		t.Fatal("incomplete options must refuse and close")
	}
	var missing *inertControlListener
	if err := RunControl(context.Background(), missing, Options{}, time.Second); err != ErrUnavailable {
		t.Fatal("typed nil listener must refuse")
	}
}

func TestSuperviseControlDrainsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stop := make(chan struct{})
	forced := false
	err := superviseControl(ctx, time.Second, func() error {
		cancel()
		<-stop
		return http.ErrServerClosed
	}, func(drain context.Context) error {
		if drain.Err() != nil {
			return drain.Err()
		}
		if _, ok := drain.Deadline(); !ok {
			return errors.New("missing deadline")
		}
		close(stop)
		return nil
	}, func() error { forced = true; return nil })
	if err != nil || forced {
		t.Fatal("expected graceful shutdown", err)
	}
}

func TestSuperviseControlClosesOnFailedDrain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stop := make(chan struct{})
	forced := false
	err := superviseControl(ctx, time.Second, func() error {
		cancel()
		<-stop
		return http.ErrServerClosed
	}, func(context.Context) error { return context.DeadlineExceeded }, func() error {
		forced = true
		close(stop)
		return nil
	})
	if err != ErrControlDrain || !forced {
		t.Fatal("expected forced shutdown", err)
	}
}

func TestSuperviseControlReportsUnexpectedServeExit(t *testing.T) {
	drained := false
	err := superviseControl(context.Background(), time.Second, func() error { return errors.New("listener failed") }, func(context.Context) error {
		drained = true
		return nil
	}, func() error { panic("unexpected hard close") })
	if !drained || err != ErrControlStopped {
		t.Fatal("unexpected exit must fail even after drain", err)
	}
}

func TestControlListenerClosesUnderlyingListenerOnce(t *testing.T) {
	l := new(inertControlListener)
	owned := &controlListener{Listener: l, closeOnce: sync.OnceValue(l.Close)}
	if owned.Close() != nil || owned.Close() != nil || l.closes != 1 {
		t.Fatal("listener ownership must close exactly once")
	}
}

func TestControlTLSOptionsRejectDynamicOrIncompleteIdentity(t *testing.T) {
	identity := tls.Certificate{Certificate: [][]byte{{1}}, PrivateKey: struct{}{}}
	valid := func() *tls.Config { return &tls.Config{Certificates: []tls.Certificate{identity}} }
	if !fixedControlTLS(valid()) {
		t.Fatal("test baseline must satisfy the static TLS identity shape")
	}
	for _, test := range []struct {
		name   string
		change func(*tls.Config)
	}{
		{"dynamic config", func(c *tls.Config) {
			c.GetConfigForClient = func(*tls.ClientHelloInfo) (*tls.Config, error) { panic("not invoked") }
		}},
		{"dynamic certificate", func(c *tls.Config) {
			c.GetCertificate = func(*tls.ClientHelloInfo) (*tls.Certificate, error) { panic("not invoked") }
		}},
		{"named certificates", func(c *tls.Config) { c.NameToCertificate = map[string]*tls.Certificate{"example.test": &identity} }},
		{"missing certificate", func(c *tls.Config) { c.Certificates[0].Certificate = nil }},
		{"missing key", func(c *tls.Config) { c.Certificates[0].PrivateKey = nil }},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := valid()
			test.change(config)
			if fixedControlTLS(config) {
				t.Fatal("unsafe TLS options must refuse")
			}
		})
	}
}

func TestSuperviseControlWaitExpiryClosesUnjoinedServer(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stop := make(chan struct{})
	err := superviseControl(ctx, 20*time.Millisecond, func() error {
		cancel()
		<-stop
		return http.ErrServerClosed
	}, func(context.Context) error { return nil }, func() error {
		close(stop)
		return nil
	})
	if err != ErrControlDrain {
		t.Fatal("successful shutdown callback does not prove Serve returned", err)
	}
}
