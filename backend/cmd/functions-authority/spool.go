package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// Optional observer request spool. It is OFF unless the pinned profile sets
// Spool. It never grants anything: a decision still requires a fresh record
// signed by the independent Observer key. On a denied lookup the authority
// offers the exact request (and, when it holds them, the preimage bytes whose
// SHA-256 is Binding) so an observer can verify the facts independently. The
// spool and the records Directory are plain directories, so the observer may
// run on this host or receive them through a separate transport.
type spoolEntry struct {
	Deployment, Purpose, Binding string
	Subject                      json.RawMessage `json:",omitempty"`
	Requested                    int64
}

const (
	spoolMaxEntries = 4096
	spoolMaxSubject = 256 << 10
)

func hashBytes(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func (c config) validSpool() bool {
	if c.Spool == "" {
		return true
	}
	if !filepath.IsAbs(c.Spool) || filepath.Clean(c.Spool) != c.Spool {
		return false
	}
	for _, other := range []string{c.Directory, filepath.Dir(c.Socket)} {
		rel, e := filepath.Rel(other, c.Spool)
		back, e2 := filepath.Rel(c.Spool, other)
		if e != nil || e2 != nil || rel == "." || filepath.IsLocal(rel) || filepath.IsLocal(back) {
			return false
		}
	}
	st, e := os.Lstat(c.Spool)
	return e == nil && st.IsDir() && st.Mode().Perm()&0002 == 0
}

// offer is best effort and silent: every failure leaves the decision denied.
func (c config) offer(q sp.Request, subject []byte) {
	if c.spool == nil || q.Purpose == "" || len(q.Binding) != 64 || len(subject) > spoolMaxSubject {
		return
	}
	if len(subject) > 0 && hashBytes(subject) != q.Binding {
		return
	}
	name := q.Purpose + "-" + q.Binding + ".json"
	if _, e := c.spool.Lstat(name); !errors.Is(e, fs.ErrNotExist) {
		return
	}
	dir, e := c.spool.Open(".")
	if e != nil {
		return
	}
	names, _ := dir.ReadDir(spoolMaxEntries + 1)
	dir.Close()
	if len(names) >= spoolMaxEntries {
		return
	}
	body, e := json.Marshal(spoolEntry{Deployment: q.Deployment, Purpose: q.Purpose, Binding: q.Binding, Subject: subject, Requested: time.Now().Unix()})
	if e != nil {
		return
	}
	nonce := make([]byte, 8)
	if _, e := rand.Read(nonce); e != nil {
		return
	}
	tmp := ".offer-" + hex.EncodeToString(nonce) + "-" + name
	f, e := c.spool.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if e != nil {
		return
	}
	_, werr := f.Write(body)
	serr := f.Sync()
	cerr := f.Close()
	if werr != nil || serr != nil || cerr != nil || c.spool.Rename(tmp, name) != nil {
		_ = c.spool.Remove(tmp)
	}
}

// renewShort offers a still-valid record for replacement when it would end
// before the decision needs it (M1): the caller still denies this request.
func (c config) renewShort(e error, s sp.Statement, need int64, q sp.Request, subject []byte) {
	if e == nil && s.Expires < need {
		c.offer(q, subject)
	}
}

// cleanSpool removes temporary offers left by an interrupted authority (M2).
// It runs once at startup, before the socket accepts requests.
func cleanSpool(root *os.Root) {
	dir, e := root.Open(".")
	if e != nil {
		return
	}
	names, _ := dir.ReadDir(spoolMaxEntries * 2)
	dir.Close()
	for _, n := range names {
		if len(n.Name()) > 7 && n.Name()[:7] == ".offer-" {
			_ = root.Remove(n.Name())
		}
	}
}

// approvedFor is approved plus an offer on denial. subject must be the exact
// preimage of q.Binding, or nil when the authority holds only the digest.
// A still-valid record in the last third of its life is served AND offered for
// renewal, so bindings in continuous use (control, peer) never lapse. The offer
// grants nothing: the observer re-verifies every fact before signing again.
//
// On a denial with the spool enabled, the authority waits briefly for the
// observer's answer (it polls the spool every PollMilliseconds and signs in
// well under a second) instead of failing the first request for every new
// binding. The wait (10 ms poll doubling to 100 ms) is bounded at 1.4 s and by
// the connection's reply deadline (shared by every decision of one request); the
// record is still read and verified exactly as for any other request.
func (c config) approvedFor(root *os.Root, q sp.Request, subject []byte) (sp.Statement, error) {
	s, e := c.approved(root, q)
	if e != nil || renewDue(s, time.Now().Unix()) {
		c.offer(q, subject)
	}
	if e == nil || c.spool == nil {
		if e != nil {
			c.note("observer-record:" + q.Purpose)
		}
		return s, e
	}
	until := time.Now().Add(firstDecisionWait)
	if !c.replyBy.IsZero() && c.replyBy.Before(until) {
		// Several decisions in one request share the connection's budget:
		// never wait past the point where the answer could still be written.
		until = c.replyBy
	}
	for poll := firstDecisionPoll; ; poll = min(2*poll, firstDecisionMaxPoll) {
		left := time.Until(until)
		if left <= 0 {
			c.note("observer-record:" + q.Purpose)
			return s, e
		}
		time.Sleep(min(poll, left))
		if fresh, err := c.approved(root, q); err == nil {
			return fresh, nil
		}
	}
}

const (
	firstDecisionWait    = 1400 * time.Millisecond
	firstDecisionPoll    = 10 * time.Millisecond
	firstDecisionMaxPoll = 100 * time.Millisecond
	connectionDeadline   = 2 * time.Second
	answerReserve        = 200 * time.Millisecond
)

func renewDue(s sp.Statement, now int64) bool {
	life := s.Expires - s.Issued
	return life > 0 && s.Expires-now <= life/3
}
