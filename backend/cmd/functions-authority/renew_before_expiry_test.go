package main

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"

	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func (f spoolFixture) signWindow(t *testing.T, purpose, binding string, issued, expires int64) {
	t.Helper()
	st := sp.Statement{Deployment: f.cfg.Deployment.String(), Purpose: purpose, Binding: binding, Issued: issued, Expires: expires, Result: json.RawMessage("true")}
	body, _ := json.Marshal(st)
	packet, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(f.observer, append([]byte(sp.Domain), body...))})
	if e := f.records.WriteFile(purpose+"-"+binding+".json", packet, 0o640); e != nil {
		t.Fatal(e)
	}
}

func TestRenewDue(t *testing.T) {
	for _, c := range []struct {
		issued, expires, now int64
		want                 bool
	}{
		{0, 60, 0, false}, {0, 60, 39, false}, {0, 60, 40, true}, {0, 60, 59, true},
		{0, 300, 199, false}, {0, 300, 200, true}, {10, 10, 10, false},
	} {
		if got := renewDue(sp.Statement{Issued: c.issued, Expires: c.expires}, c.now); got != c.want {
			t.Fatalf("renewDue(%d,%d,%d)=%v", c.issued, c.expires, c.now, got)
		}
	}
}

// A valid record in its last third is still served, and offered once for renewal.
func TestValidRecordNearExpiryIsServedAndOffered(t *testing.T) {
	f := newSpoolFixture(t, true)
	q, raw := peerRequest(t, f.cfg.Deployment)
	now := time.Now().Unix()
	f.signWindow(t, "peer", q.Binding, now-50, now+10)
	if _, e := f.cfg.answer(f.records, q); e != nil {
		t.Fatal("valid record near expiry refused")
	}
	b, e := f.spool.ReadFile("peer-" + q.Binding + ".json")
	if e != nil {
		t.Fatal("no renewal offer for a record in its last third")
	}
	var o spoolEntry
	if json.Unmarshal(b, &o) != nil || o.Purpose != "peer" || o.Binding != q.Binding || string(o.Subject) != string(raw) {
		t.Fatal("renewal offer is not the exact request")
	}
	// A second request while the offer is pending does not duplicate it.
	if _, e := f.cfg.answer(f.records, q); e != nil {
		t.Fatal("second request refused")
	}
	if n, _ := f.spool.Open("."); n != nil {
		names, _ := n.ReadDir(-1)
		n.Close()
		if len(names) != 1 {
			t.Fatalf("expected one pending offer, got %d", len(names))
		}
	}
}

// A fresh record is served without any offer; with the spool off nothing is written.
func TestFreshRecordIsNotOffered(t *testing.T) {
	f := newSpoolFixture(t, true)
	q, _ := peerRequest(t, f.cfg.Deployment)
	now := time.Now().Unix()
	f.signWindow(t, "peer", q.Binding, now, now+60)
	if _, e := f.cfg.answer(f.records, q); e != nil {
		t.Fatal("fresh record refused")
	}
	if _, e := f.spool.Lstat("peer-" + q.Binding + ".json"); e == nil {
		t.Fatal("fresh record offered for renewal")
	}
	off := newSpoolFixture(t, false)
	q2, _ := peerRequest(t, off.cfg.Deployment)
	off.signWindow(t, "peer", q2.Binding, now-50, now+10)
	if _, e := off.cfg.answer(off.records, q2); e != nil {
		t.Fatal("near-expiry record refused with spool off")
	}
}

// A first request for a new binding waits for the observer's record instead of failing.
func TestFirstRequestWaitsForObserverRecord(t *testing.T) {
	f := newSpoolFixture(t, true)
	q, _ := peerRequest(t, f.cfg.Deployment)
	go func() {
		time.Sleep(300 * time.Millisecond)
		now := time.Now().Unix()
		f.signWindow(t, "peer", q.Binding, now, now+60)
	}()
	start := time.Now()
	if _, e := f.cfg.answer(f.records, q); e != nil {
		t.Fatal("first request refused although the observer signed within the wait")
	}
	if d := time.Since(start); d < 250*time.Millisecond || d > firstDecisionWait {
		t.Fatalf("unexpected wait %v", d)
	}
}

// Without an observer answer the request is still denied, within the bound.
func TestFirstRequestDeniedWithinBound(t *testing.T) {
	f := newSpoolFixture(t, true)
	q, _ := peerRequest(t, f.cfg.Deployment)
	start := time.Now()
	if _, e := f.cfg.answer(f.records, q); e == nil {
		t.Fatal("approved without a record")
	}
	if d := time.Since(start); d > firstDecisionWait+500*time.Millisecond {
		t.Fatalf("waited too long: %v", d)
	}
	off := newSpoolFixture(t, false)
	q2, _ := peerRequest(t, off.cfg.Deployment)
	start = time.Now()
	if _, e := off.cfg.answer(off.records, q2); e == nil || time.Since(start) > 200*time.Millisecond {
		t.Fatal("spool off must deny immediately")
	}
}

// The first-decision wait never runs past the connection's reply deadline,
// which every decision of one request shares; an already passed deadline
// denies at once without waiting.
func TestFirstDecisionWaitStopsAtReplyDeadline(t *testing.T) {
	f := newSpoolFixture(t, true)
	q, _ := peerRequest(t, f.cfg.Deployment)
	c := f.cfg
	c.replyBy = time.Now().Add(150 * time.Millisecond)
	start := time.Now()
	if _, e := c.answer(f.records, q); e == nil {
		t.Fatal("approved without a record")
	}
	// Upper bound stays well below the 1.4 s wait (proving the deadline cut
	// it short) but leaves room for a loaded CI runner.
	if d := time.Since(start); d < 100*time.Millisecond || d > 1100*time.Millisecond {
		t.Fatalf("wait not bounded by the reply deadline: %v", d)
	}
	c.replyBy = time.Now().Add(-time.Millisecond)
	start = time.Now()
	if _, e := c.answer(f.records, q); e == nil || time.Since(start) > 700*time.Millisecond {
		t.Fatal("expired reply deadline must deny without waiting")
	}
}
