package workerapi

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"reflect"
	"sync"
	"time"
)

var (
	ErrControlStopped = errors.New("private functions control listener stopped")
	ErrControlDrain   = errors.New("private functions control drain failed")
)

// RunControl serves the worker-control role on one pre-bound private listener.
// A valid listener is transferred to this call and closed even on refusal.
// The caller must establish custody, stage DB isolation, registry and
// qualification before injecting dependencies. No migrations or qualification
// checks are performed here. A successful drain covers HTTP handlers only.
func RunControl(ctx context.Context, listener net.Listener, options Options, drainTimeout time.Duration) error {
	if !controlDependency(listener) {
		return ErrUnavailable
	}
	owned := &controlListener{Listener: listener, closeOnce: sync.OnceValue(listener.Close)}
	defer owned.Close()
	if ctx == nil || ctx.Err() != nil || drainTimeout <= 0 || drainTimeout > 30*time.Second ||
		!controlOptionsReady(options) {
		return ErrUnavailable
	}
	server, err := New(options)
	if err != nil {
		return ErrUnavailable
	}
	return superviseControl(ctx, drainTimeout, func() error { return server.Serve(owned) }, server.Shutdown, server.server.Close)
}

type controlListener struct {
	net.Listener
	closeOnce func() error
}

func (l *controlListener) Close() error { return l.closeOnce() }

// A full worker-control role may not start as a heartbeat-only or partial
// compatibility server. Optional worker routes remain optional in New for
// existing consumers of the lower-level library.
func fixedControlTLS(config *tls.Config) bool {
	return config != nil && config.GetConfigForClient == nil && config.GetCertificate == nil &&
		len(config.NameToCertificate) == 0 && len(config.Certificates) == 1 &&
		len(config.Certificates[0].Certificate) > 0 && len(config.Certificates[0].Certificate[0]) > 0 &&
		controlDependency(config.Certificates[0].PrivateKey)
}

func controlOptionsReady(o Options) bool {
	if !fixedControlTLS(o.TLS) {
		return false
	}
	if o.Backend != nil && !controlDependency(o.Backend) {
		return false
	}
	for _, dependency := range []any{o.Registry, o.Engine, o.Logs, o.Objects, o.Secrets, o.Artifacts, o.Broker, o.Limiter} {
		if !controlDependency(dependency) {
			return false
		}
	}
	return true
}

func controlDependency(value any) bool {
	if value == nil {
		return false
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return !v.IsNil()
	default:
		return true
	}
}

func superviseControl(ctx context.Context, timeout time.Duration, serve func() error, shutdown func(context.Context) error, closeServer func() error) error {
	served := make(chan error, 1)
	go func() { served <- serve() }()
	var serveErr error
	var ended bool
	select {
	case serveErr = <-served:
		ended = true
	case <-ctx.Done():
	}
	// Do not inherit the canceled parent deadline. Bound the HTTP drain
	// independently and close active connections on expiry.
	drain, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if shutdown(drain) != nil {
		_ = closeServer()
		return ErrControlDrain
	}
	if !ended {
		select {
		case serveErr = <-served:
		case <-drain.Done():
			_ = closeServer()
			return ErrControlDrain
		}
	}
	if ctx.Err() == nil || !errors.Is(serveErr, http.ErrServerClosed) {
		return ErrControlStopped
	}
	return nil
}
