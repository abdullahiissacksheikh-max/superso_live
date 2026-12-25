package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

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

// P4 (production fix for per-content ticket poisoning). The policy observer
// keeps ONE ticket per content binding, but each hold binds one object
// identity. A put interrupted before the API committed its row (crash,
// abort, rollback) left that hold behind, and every later put of the same
// content under a new object ID was refused forever. A ticket therefore owns
// a contiguous chain of hold generations: hold-<ticket> (generation 0, the
// original format) and hold-<ticket>.<n>. A new generation may supersede the
// latest one only when that put was aborted, or when its hold is older than
// staleHold by this authority's own durable record (the hold file's mtime).
// Earlier generations stay intact, so an object that was committed after all
// still passes stat/open against its own generation; the authority never
// rewrites or deletes a hold. This keeps one in-flight object per ticket and
// bounds re-binding to one object per ticket per staleHold. A superseded,
// unfinished generation can only be aborted, so at most one put per ticket can
// still publish. Physical orphans are reclaimed only by the existing
// maintenance role. After maxGenerations generations the content is refused
// (ledger-generations, logged): reaching it needs 4096 interrupted puts of
// one content, at most one per staleHold unless aborted; recovery from that
// state is an operator action on the ledger, recorded as a known limit.
const (
	staleHold      = 120 * time.Second
	maxGenerations = 4096
)

func generation(ticket uuid.UUID, n int) (hold, terminal string) {
	if n == 0 {
		return "hold-" + ticket.String(), "terminal-" + ticket.String()
	}
	suffix := "." + strconv.Itoa(n)
	return "hold-" + ticket.String() + suffix, "terminal-" + ticket.String() + suffix
}

// supersedable reports whether generation n of ticket may be superseded.
func (l *quotaLedger) supersedable(ticket uuid.UUID, n int) (bool, error) {
	hold, terminal := generation(ticket, n)
	a, e := l.read(hold)
	if e != nil || a == nil {
		return false, denied
	}
	end, e := l.read(terminal)
	if e != nil {
		return false, denied
	}
	if end != nil && bytes.Equal(end, append([]byte("aborted\n"), a...)) {
		return true, nil // nothing was published under the aborted hold
	}
	st, e := l.root.Lstat(hold)
	if e != nil || !st.Mode().IsRegular() {
		return false, denied
	}
	return time.Since(st.ModTime()) > staleHold, nil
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
	return &quotaLedger{root: root, path: path, pin: pin}, nil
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
		return refuse("ledger-pin")
	}
	defer fresh.root.Close()
	before, e := l.root.Stat(".")
	if e != nil {
		return refuse("ledger-pin")
	}
	dir, e := fresh.root.Open(".")
	if e != nil {
		return refuse("ledger-pin")
	}
	defer dir.Close()
	after, e := dir.Stat()
	if e != nil || !os.SameFile(before, after) {
		return refuse("ledger-pin")
	}
	if unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
		return refuse("ledger-busy")
	}
	object := "binding-" + r.spec.ProjectID.String() + "-" + r.spec.ID.String()
	raw, e := json.Marshal(struct {
		Ticket  uuid.UUID
		Binding string
		Bytes   int64
	}{ticket, r.digest, r.weight})
	if e != nil {
		return denied
	}
	// P4: the observer issues one stable ticket per CONTENT binding, while a
	// hold binds one object identity. Find the generation that holds exactly
	// this object; otherwise decide whether a new generation may supersede the
	// latest one (see supersedable). Generations are contiguous from 0.
	gen, last := -1, -1
	var a []byte
	for i := 0; i < maxGenerations; i++ {
		h, _ := generation(ticket, i)
		v, e := l.read(h)
		if e != nil {
			return refuse("ledger-state")
		}
		if v == nil {
			break
		}
		last = i
		if gen < 0 && bytes.Equal(v, raw) {
			gen, a = i, v
		}
	}
	if gen < 0 {
		if last >= 0 {
			ok, e := l.supersedable(ticket, last)
			if e != nil {
				return refuse("ledger-state")
			}
			if r.operation != "put" || !ok {
				return refuse("ledger-hold-mismatch")
			}
		}
		gen = last + 1
		if gen >= maxGenerations {
			return refuse("ledger-generations")
		}
	}
	holding, terminal := generation(ticket, gen)
	b, e := l.read(object)
	if e != nil || b != nil && (a == nil || !bytes.Equal(b, raw)) {
		return refuse("ledger-binding")
	}
	end, e := l.read(terminal)
	if e != nil || end != nil && (a == nil || b == nil) {
		return refuse("ledger-terminal")
	}
	published := append([]byte("published\n"), raw...)
	aborted := append([]byte("aborted\n"), raw...)
	if end != nil && !bytes.Equal(end, published) && !bytes.Equal(end, aborted) {
		return refuse("ledger-terminal")
	}
	if bytes.Equal(end, aborted) && purpose != "physical-aborted" {
		return refuse("ledger-aborted")
	}
	// A superseded generation whose put never finished may only be aborted:
	// at most one put per ticket can still publish (the latest generation).
	if gen < last && end == nil && r.operation == "put" && purpose != "physical-aborted" {
		return refuse("ledger-superseded")
	}
	if r.operation != "put" {
		if !bytes.Equal(end, published) {
			return refuse("ledger-unpublished")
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
