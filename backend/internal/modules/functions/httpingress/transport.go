package httpingress

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/net/netutil"
)

var ErrHTTPConflict = errors.New("conflicting signed event")
var ErrUnsupportedMedia = errors.New("unsupported media")

type Transport struct {
	Socket                       string
	Connections, Slots, Attempts int
	MaxBytes                     int64
}

func (t Transport) Valid() bool {
	if !filepath.IsAbs(t.Socket) || filepath.Clean(t.Socket) != t.Socket || t.Connections < 1 || t.Connections > 64 || t.Slots < 1 || t.Slots > t.Connections || t.Attempts < 1 || t.Attempts > 1000 || t.MaxBytes < MaxEventEnvelopeBytes+1 || t.MaxBytes > 64<<20 {
		return false
	}
	d, e := os.Lstat(filepath.Dir(t.Socket))
	return e == nil && d.IsDir() && d.Mode().Perm() == 0700
}

type Admission func(context.Context, *BodyBudget, int, uuid.UUID, http.Header, io.Reader) (time.Duration, error)

// Start is a private Unix transport for disposable qualification. No request
// controls a target host. No public HTTP server or owner credential is used.
func (t Transport) Start(parent context.Context, check func(context.Context) error, admit Admission) (<-chan error, error) {
	if parent == nil || parent.Err() != nil || !t.Valid() || check == nil || admit == nil {
		return nil, ErrBodyBudgetInvalid
	}
	budget, err := NewBodyBudget(t.Slots, t.MaxBytes)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	authorized := func() bool {
		c, stop := context.WithTimeout(ctx, 3*time.Second)
		defer stop()
		return check(c) == nil && c.Err() == nil
	}
	if !authorized() {
		cancel()
		return nil, ErrAttemptUnavailable
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Net: "unix", Name: t.Socket})
	if err != nil {
		cancel()
		return nil, ErrAttemptUnavailable
	}
	if os.Chmod(t.Socket, 0600) != nil {
		l.Close()
		cancel()
		return nil, ErrAttemptUnavailable
	}
	var active sync.RWMutex
	server := &http.Server{
		BaseContext:    func(net.Listener) context.Context { return ctx },
		MaxHeaderBytes: 16 << 10, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 5 * time.Second,
		ErrorLog: log.New(io.Discard, "", 0),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			active.RLock()
			defer active.RUnlock()
			if ctx.Err() != nil {
				w.WriteHeader(503)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Connection", "close")
			fail := func(code int) { w.WriteHeader(code); _, _ = io.WriteString(w, `{"success":false}`) }
			const prefix = "/v1/functions/triggers/"
			id, err := uuid.Parse(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix), "/events"))
			if err != nil || id == uuid.Nil || r.RequestURI != prefix+id.String()+"/events" || r.Method != "POST" {
				fail(404)
				return
			}
			if r.ContentLength > MaxEventEnvelopeBytes {
				fail(413)
				return
			}
			if r.Header.Get("Expect") != "" || len(r.Trailer) != 0 {
				fail(400)
				return
			}
			if !authorized() {
				fail(503)
				cancel()
				return
			}
			c, stop := context.WithTimeout(r.Context(), 22*time.Second)
			defer stop()
			wait, err := admit(c, budget, t.Attempts, id, r.Header, r.Body)
			switch {
			case wait > 0 && err == nil:
				w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
				fail(429)
			case errors.Is(err, ErrBodyTooLarge):
				fail(413)
			case errors.Is(err, ErrUnsupportedMedia):
				fail(415)
			case errors.Is(err, ErrUnauthenticated):
				fail(401)
			case errors.Is(err, ErrInvalid):
				fail(400)
			case errors.Is(err, ErrHTTPConflict):
				fail(409)
			case err != nil || wait != 0:
				fail(503)
			default:
				w.WriteHeader(202)
				_, _ = io.WriteString(w, `{"success":true,"data":{"accepted":true}}`)
			}
		}),
	}
	server.SetKeepAlivesEnabled(false)
	done := make(chan error, 1)
	go func() {
		defer close(done)
		defer cancel()
		stop := context.AfterFunc(ctx, func() { server.Close() })
		e := server.Serve(netutil.LimitListener(l, t.Connections))
		stop()
		cancel()
		// Close interrupts reads, but does not itself join handler goroutines.
		// Wait before the supervisor releases signing and custody dependencies.
		active.Lock()
		active.Unlock()
		drain, finish := context.WithTimeout(context.Background(), 12*time.Second)
		defer finish()
		if server.Shutdown(drain) != nil || parent.Err() == nil || !errors.Is(e, http.ErrServerClosed) {
			done <- ErrAttemptUnavailable
			return
		}
		done <- nil
	}()
	return done, nil
}
