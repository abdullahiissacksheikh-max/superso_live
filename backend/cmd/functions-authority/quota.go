package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/google/uuid"
	"golang.org/x/sys/unix"
	g "superso.io/core/internal/modules/functions/gateway"
)

// Quota tickets are one-use physical holds, not logical charges. They never
// refund upon abort, expiry, transport failure or process restart. Reclaim
// physical capacity only through the existing authenticated maintenance role.
type quotaLedger struct {
	root      *os.Root
	path, pin string
}

func openLedger(c config) (*quotaLedger, error) {
	if os.Geteuid() == 0 || !c.validGateway() {
		return nil, denied
	}
	path := "/var/lib/superso-functions-authority-" + c.Stage + "-policy"
	for _, dir := range []string{c.Directory, filepath.Dir(c.Socket)} {
		resolved, e := filepath.EvalSymlinks(dir)
		if e != nil || resolved != dir || resolved == path || strings.HasPrefix(resolved+"/", path+"/") || strings.HasPrefix(path+"/", resolved+"/") {
			return nil, denied
		}
	}
	for parent := filepath.Dir(path); ; parent = filepath.Dir(parent) {
		st, e := os.Lstat(parent)
		if e != nil || !st.IsDir() || st.Mode().Perm()&0022 != 0 {
			return nil, denied
		}
		stat, ok := st.Sys().(*syscall.Stat_t)
		if !ok || stat.Uid != 0 {
			return nil, denied
		}
		if parent == "/" {
			break
		}
	}
	return pinnedLedger(path, c.Gateway.Profile.LedgerRoot)
}
func pinnedLedger(path, pin string) (*quotaLedger, error) {
	root, actual, e := g.OpenPrivateRoot(path)
	if e != nil {
		return nil, denied
	}
	if actual != pin {
		root.Close()
		return nil, denied
	}
	return &quotaLedger{root, path, pin}, nil
}
func (l *quotaLedger) read(name string) ([]byte, error) {
	st, e := l.root.Lstat(name)
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || st.Size() < 1 || st.Size() > 1024 {
		return nil, denied
	}
	stat, ok := st.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Geteuid() {
		return nil, denied
	}
	f, e := l.root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return nil, denied
	}
	defer f.Close()
	cur, e := f.Stat()
	if e != nil || !os.SameFile(st, cur) {
		return nil, denied
	}
	raw, e := io.ReadAll(io.LimitReader(f, 1025))
	if e != nil || int64(len(raw)) != st.Size() {
		return nil, denied
	}
	return raw, nil
}

// Write and sync before link. A crash may strand an unlinked temporary
// record, never an accepted incomplete record or a reusable approved ticket.
func (l *quotaLedger) install(dir *os.File, name string, raw []byte) error {
	tmp := ".holding-" + uuid.NewString()
	f, e := l.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return denied
	}
	defer l.root.Remove(tmp)
	n, e := f.Write(raw)
	if e != nil || n != len(raw) || f.Sync() != nil {
		f.Close()
		return denied
	}
	if f.Close() != nil || l.root.Link(tmp, name) != nil || dir.Sync() != nil {
		return denied
	}
	return nil
}
func (l *quotaLedger) check(purpose string, r gatewayRequest, ticket uuid.UUID) error {
	// Reopen and compare against the original approved descriptor even when
	// replaying an existing decision. Never follow a replaced state tree.
	fresh, e := pinnedLedger(l.path, l.pin)
	if e != nil {
		return denied
	}
	defer fresh.root.Close()
	before, e := l.root.Stat(".")
	if e != nil {
		return denied
	}
	dir, e := fresh.root.Open(".")
	if e != nil {
		return denied
	}
	defer dir.Close()
	after, e := dir.Stat()
	if e != nil || !os.SameFile(before, after) || unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
		return denied
	}
	holding := "hold-" + ticket.String()
	object := "binding-" + r.spec.ProjectID.String() + "-" + r.spec.ID.String()
	terminal := "terminal-" + ticket.String()
	raw, e := json.Marshal(struct {
		Ticket  uuid.UUID
		Binding string
		Bytes   int64
	}{ticket, r.digest, r.weight})
	if e != nil {
		return denied
	}
	a, e := l.read(holding)
	if e != nil || a != nil && !bytes.Equal(a, raw) {
		return denied
	}
	b, e := l.read(object)
	if e != nil || b != nil && (a == nil || !bytes.Equal(b, raw)) {
		return denied
	}
	end, e := l.read(terminal)
	if e != nil || end != nil && (a == nil || b == nil) {
		return denied
	}
	published := append([]byte("published\n"), raw...)
	aborted := append([]byte("aborted\n"), raw...)
	if end != nil && !bytes.Equal(end, published) && !bytes.Equal(end, aborted) {
		return denied
	}
	if bytes.Equal(end, aborted) && purpose != "physical-aborted" {
		return denied
	}
	if r.operation != "put" {
		if !bytes.Equal(end, published) {
			return denied
		}
		return dir.Sync()
	}
	switch purpose {
	case "gateway":
		// The first host challenge precedes reservation. It permits neither
		// key use nor a remote write until the hold is durably recorded.
		return nil
	case "physical-reserved":
		if a == nil && l.install(dir, holding, raw) != nil {
			return denied
		}
		if b == nil && l.install(dir, object, raw) != nil {
			return denied
		}
		return dir.Sync()
	case "physical-aborted", "physical-published":
		if a == nil || b == nil {
			return denied
		}
		expected := published
		if purpose == "physical-aborted" {
			expected = aborted
		}
		if end == nil {
			return l.install(dir, terminal, expected)
		}
		if !bytes.Equal(end, expected) {
			return denied
		}
		return dir.Sync()
	case "gateway-key":
		if a != nil && b != nil {
			return dir.Sync()
		}
	}
	return denied
}
