// Package workerobjects delivers immutable assigned private bytes to a currently
// authenticated worker. It has no HTTP listener or filesystem/plaintext fallback.
package workerobjects

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"reflect"
	"sync"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/workerengine"
)

type Reader interface {
	Database() *sql.DB
	ReadAssigned(context.Context, *sql.Tx, workerengine.Job, workerengine.Lease, string) ([]byte, error)
}
type Service interface {
	Download(context.Context, workerengine.Peer, uuid.UUID, workerengine.Proof, string) (io.ReadCloser, int64, error)
}
type Store struct {
	DB     *sql.DB
	Engine *workerengine.Store
	Reader Reader
	Budget *custody.TransferBudget
}

func absent(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return r.IsNil()
	}
	return false
}

func (s *Store) Download(ctx context.Context, p workerengine.Peer, job uuid.UUID, proof workerengine.Proof, kind string) (io.ReadCloser, int64, error) {
	if kind != "source" && kind != "artifact" {
		return nil, 0, workerengine.ErrInvalid
	}
	if s == nil || s.DB == nil || s.Engine == nil || s.Engine.DB != s.DB || absent(s.Reader) || s.Reader.Database() != s.DB || s.Budget == nil {
		return nil, 0, workerengine.ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	release, e := s.Budget.Acquire(ctx)
	if e != nil {
		cancel()
		return nil, 0, workerengine.ErrQuota
	}
	var raw []byte
	e = s.Engine.WithObjectAuthority(ctx, p, job, proof, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		if kind == "source" && j.Kind != "build" || kind == "artifact" && j.Kind != "execution" && j.Kind != "readiness" {
			return workerengine.ErrDenied
		}
		var e error
		raw, e = s.Reader.ReadAssigned(ctx, tx, j, l, kind)
		if e != nil {
			return workerengine.ErrUnavailable
		}
		max := 100 << 20
		if kind == "source" {
			max = 10 << 20
		}
		if len(raw) < 1 || len(raw) > max {
			return workerengine.ErrUnavailable
		}
		return nil
	})
	if e != nil {
		clear(raw)
		release()
		cancel()
		return nil, 0, e
	}
	// The budget remains held while HTTP is writing, not merely until SQL commit.
	// This prevents slow consumers from accumulating unbudgeted100MiB buffers.
	body := &download{ctx: ctx, data: raw, reader: bytes.NewReader(raw), release: release, cancel: cancel}
	return body, int64(len(raw)), nil
}

type download struct {
	mu      sync.Mutex
	ctx     context.Context
	data    []byte
	reader  *bytes.Reader
	release func()
	cancel  context.CancelFunc
	closed  bool
}

func (d *download) Read(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return 0, io.ErrClosedPipe
	}
	if e := d.ctx.Err(); e != nil {
		return 0, e
	}
	return d.reader.Read(p)
}
func (d *download) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.closed {
		d.closed = true
		clear(d.data)
		d.data = nil
		d.reader = nil
		d.release()
		d.cancel()
	}
	return nil
}
