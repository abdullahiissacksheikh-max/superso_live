package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	g "superso.io/core/internal/modules/functions/gateway"
)

// P4: an interrupted put must not poison the same content forever, and a
// superseded generation must keep serving an object that was committed.
func TestQuotaLedgerStaleHoldGenerations(t *testing.T) {
	path := t.TempDir()
	if os.Chmod(path, 0700) != nil {
		t.Fatal("private root")
	}
	root, pin, e := g.OpenPrivateRoot(path)
	if e != nil {
		t.Fatal(e)
	}
	root.Close()
	reopen := func() *quotaLedger {
		t.Helper()
		l, e := pinnedLedger(path, pin)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { l.root.Close() })
		return l
	}
	l := reopen()
	project := uuid.New()
	content := strings.Repeat("b", 64)
	object := func(op string) gatewayRequest {
		o, n, e := g.CheckedObject(g.ObjectSpec{ID: uuid.New(), ProjectID: project, Environment: "development", Kind: "log", SizeBytes: 40, SHA256: content})
		if e != nil {
			t.Fatal(e)
		}
		d, _ := scopeHash(o)
		return gatewayRequest{spec: o, operation: op, digest: d, weight: n}
	}
	as := func(r gatewayRequest, op string) gatewayRequest { r.operation = op; return r }
	ticket := uuid.New() // the observer's stable per-content ticket
	// age makes a generation's hold look older than staleHold (its mtime is
	// the authority's own durable install time).
	age := func(n int) {
		t.Helper()
		h, _ := generation(ticket, n)
		old := time.Now().Add(-staleHold - time.Second)
		if os.Chtimes(path+"/"+h, old, old) != nil {
			t.Fatal("age fixture")
		}
	}
	expect := func(r gatewayRequest, purpose string, allow bool, why string) {
		t.Helper()
		e := l.check(purpose, r, ticket)
		if (e == nil) != allow {
			t.Fatalf("%s: %s allowed=%v err=%v", why, purpose, e == nil, e)
		}
	}

	// Generation 0: the put is published, then the API transaction dies.
	x1 := object("put")
	expect(x1, "gateway", true, "x1 first challenge")
	expect(x1, "physical-reserved", true, "x1 reserve")
	expect(x1, "gateway-key", true, "x1 key")
	expect(x1, "physical-published", true, "x1 published")

	// Identical content, new object ID, while generation 0 is fresh: refused
	// (one object per ticket in flight) with a typed reason.
	x2 := object("put")
	if e := l.check("physical-reserved", x2, ticket); e == nil || reasonOf(e) != "ledger-hold-mismatch" {
		t.Fatalf("fresh hold superseded: %v", e)
	}
	expect(x2, "gateway", false, "fresh hold first challenge")

	// After staleHold, by the authority's own record, the same content gets a
	// fresh generation: the content is no longer poisoned.
	age(0)
	expect(x2, "gateway", true, "stale x2 first challenge")
	expect(x2, "physical-reserved", true, "stale x2 reserve")
	l = reopen()
	expect(x2, "physical-reserved", true, "x2 reserve replay after restart")
	expect(x2, "gateway-key", true, "x2 key")
	expect(x2, "physical-published", true, "x2 published")
	h1, _ := generation(ticket, 1)
	if raw, e := l.read(h1); e != nil || raw == nil {
		t.Fatal("generation 1 not durable")
	}

	// Earlier generations are never rewritten: if x1 had been committed after
	// all, its stat/open still verify against generation 0.
	expect(as(x1, "stat"), "gateway", true, "x1 stat")
	expect(as(x1, "open"), "gateway-key", true, "x1 open")
	expect(as(x2, "open"), "gateway-key", true, "x2 open")
	// A read of an object that was never put has no generation.
	expect(object("open"), "gateway-key", false, "unknown object read")
	// A read never creates a generation, however stale the chain is.
	age(1)
	expect(object("stat"), "gateway", false, "stale chain read")

	// While generation 2 is in flight (fresh, no terminal), a third object is
	// refused, even though generation 1 is stale.
	x3 := object("put")
	expect(x3, "physical-reserved", true, "x3 reserve")
	x4 := object("put")
	expect(x4, "physical-reserved", false, "x4 while x3 in flight")

	// Superseding an unfinished generation leaves it abort-only.
	age(2)
	expect(x4, "physical-reserved", true, "x4 supersedes stale unfinished x3")
	expect(x3, "gateway-key", false, "superseded x3 key")
	if e := l.check("physical-published", x3, ticket); reasonOf(e) != "ledger-superseded" {
		t.Fatalf("superseded x3 published: %v", e)
	}

	// An aborted put can be superseded immediately: nothing was published.
	expect(x3, "physical-aborted", true, "x3 aborted")
	expect(x3, "physical-reserved", false, "aborted object stays dead")
	expect(x4, "physical-reserved", true, "x4 replay")
	expect(x4, "physical-published", true, "x4 published")
	// An aborted latest generation is superseded immediately.
	age(3)
	x6 := object("put")
	expect(x6, "physical-reserved", true, "x6 reserve")
	expect(x6, "physical-aborted", true, "x6 aborted")
	x7 := object("put")
	expect(x7, "physical-reserved", true, "x7 right after abort")
	expect(x7, "physical-published", true, "x7 published")

	// An object ID already bound to a different hold is never re-bound.
	age(5)
	forged := x4
	forged.spec.SizeBytes = 41
	forged.digest, _ = scopeHash(forged.spec)
	expect(forged, "physical-reserved", false, "re-bound object identity")

	// A tampered chain (a deleted middle generation whose terminal remains)
	// is not a free slot.
	h2, _ := generation(ticket, 2)
	if l.root.Remove(h2) != nil {
		t.Fatal("fixture")
	}
	if e := l.check("physical-reserved", object("put"), ticket); e == nil {
		t.Fatal("gap re-used")
	}
	// x4 (generation 3) is beyond the gap and is no longer reachable: reads fail
	// closed rather than matching a different generation.
	expect(as(x4, "open"), "gateway-key", false, "beyond gap")
}

func TestRefusalLogIsTypedAndBounded(t *testing.T) {
	var buf bytes.Buffer
	refusalLog.Lock()
	old := refusalLog.out
	refusalLog.out = &buf
	refusalLog.last, refusalLog.held = map[string]time.Time{}, map[string]int{}
	refusalLog.Unlock()
	t.Cleanup(func() { refusalLog.Lock(); refusalLog.out = old; refusalLog.Unlock() })
	logRefusal("physical-reserved", "ledger-hold-mismatch")
	logRefusal("physical-reserved", "ledger-hold-mismatch")
	logRefusal("gateway", "")
	logRefusal("x\nsecret=1", "observer-record:custody-put")
	logRefusal("gateway", "../etc/passwd")
	out := buf.String()
	for _, want := range []string{
		"functions-authority refused purpose=physical-reserved reason=ledger-hold-mismatch suppressed=0\n",
		"functions-authority refused purpose=gateway reason=denied suppressed=0\n",
		"functions-authority refused purpose=invalid reason=observer-record:custody-put suppressed=0\n",
		"functions-authority refused purpose=gateway reason=invalid suppressed=0\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
	if strings.Count(out, "ledger-hold-mismatch") != 1 || strings.Contains(out, "secret") || strings.Contains(out, "passwd") {
		t.Fatalf("unbounded or unsafe log: %q", out)
	}
	if e := refuse("ledger-busy"); !errors.Is(e, denied) || reasonOf(e) != "ledger-busy" || reasonOf(denied) != "" {
		t.Fatal("refusal type")
	}
}
