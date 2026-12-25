package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"syscall"
	"time"

	g "superso.io/core/internal/modules/functions/gateway"
)

// tick consumes a root-provisioned digest, never a path or command from an
// inventory item. The profile remains live so withdrawal stops later checks.
func tick(ctx context.Context, stage, path, approval, state string) error {
	if stage != "development" && stage != "staging" && stage != "production" || !filepath.IsAbs(approval) || !filepath.IsAbs(state) {
		return g.ErrDenied
	}
	f, err := os.OpenFile(approval, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return g.ErrDenied
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() != 64 {
		return g.ErrDenied
	}
	var pin [65]byte
	if n, e := f.Read(pin[:]); e != nil || n != 64 {
		return g.ErrDenied
	}
	return reconcile(ctx, path, string(pin[:64]), stage, state)
}

// Serialise independently issued tickets. An interrupted attempt needs a
// newer signed ticket. Never reuse a previous erasure grant after restart.
func consume(state string, issued time.Time) (func(), error) {
	dir, err := os.Lstat(state)
	if err != nil || !dir.IsDir() || dir.Mode().Perm() != 0700 {
		return nil, g.ErrDenied
	}
	root, err := os.Open(state)
	if err != nil {
		return nil, g.ErrDenied
	}
	success := false
	defer func() {
		if !success {
			root.Close()
		}
	}()
	if info, e := root.Stat(); e != nil || !os.SameFile(dir, info) || syscall.Flock(int(root.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return nil, g.ErrDenied
	}
	mark := filepath.Join(state, "last")
	const format = "2006-01-02T15:04:05.000000000Z"
	stamp := issued.UTC().Format(format)
	if info, e := os.Lstat(mark); e == nil {
		if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() != int64(len(format)) {
			return nil, g.ErrDenied
		}
		raw, e := os.ReadFile(mark)
		if e != nil || bytes.IndexByte(raw, 0) >= 0 {
			return nil, g.ErrDenied
		}
		previous, e := time.Parse(format, string(raw))
		if e != nil || previous.Format(format) != string(raw) {
			return nil, g.ErrDenied
		}
		if !issued.After(previous) {
			return nil, errRetained
		}
	} else if !os.IsNotExist(e) {
		return nil, g.ErrDenied
	}
	tmp, err := os.CreateTemp(state, ".checkpoint-")
	if err != nil {
		return nil, g.ErrDenied
	}
	defer os.Remove(tmp.Name())
	_, w := tmp.WriteString(stamp)
	s := tmp.Sync()
	c := tmp.Close()
	if w != nil || s != nil || c != nil || os.Rename(tmp.Name(), mark) != nil || root.Sync() != nil {
		return nil, g.ErrDenied
	}
	success = true
	return func() { root.Close() }, nil
}
