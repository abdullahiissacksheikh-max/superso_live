package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	g "superso.io/core/internal/modules/functions/gateway"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func TestQuotaLedgerRecovery(t *testing.T) {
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
	request := func() gatewayRequest {
		o, n, e := g.CheckedObject(g.ObjectSpec{ID: uuid.New(), ProjectID: project, Environment: "development", Kind: "log", SizeBytes: 3, SHA256: strings.Repeat("a", 64)})
		if e != nil {
			t.Fatal(e)
		}
		d, _ := scopeHash(o)
		return gatewayRequest{spec: o, operation: "put", digest: d, weight: n}
	}
	ticket := uuid.New()
	r := request()
	check := func(op string, allow bool) {
		t.Helper()
		if (l.check(op, r, ticket) == nil) != allow {
			t.Fatalf("unexpected %s decision", op)
		}
	}
	check("gateway", true)
	check("gateway-key", false)
	check("physical-published", false)
	check("physical-aborted", false)
	check("physical-reserved", true)
	// Simulate interruption after only the first of the two immutable links.
	if l.root.Remove("binding-"+project.String()+"-"+r.spec.ID.String()) != nil {
		t.Fatal("partial hold")
	}
	l = reopen()
	check("gateway-key", false)
	if l.check("physical-reserved", request(), ticket) == nil {
		t.Fatal("ticket reused")
	}
	check("physical-reserved", true)
	l = reopen()
	check("physical-reserved", true)
	check("gateway-key", true)
	r.operation = "open"
	check("gateway", false)
	r.operation = "put"
	check("physical-published", true)
	l = reopen()
	check("physical-published", true)
	check("physical-aborted", false)
	r.operation = "stat"
	check("gateway", true)
	r.operation = "open"
	check("gateway-key", true)
	if l.check("gateway-key", r, uuid.New()) == nil {
		t.Fatal("unrelated ticket")
	}
	r.operation = "put"
	if l.check("physical-reserved", r, uuid.New()) == nil {
		t.Fatal("object reassigned")
	}
	if l.root.WriteFile("terminal-"+ticket.String(), []byte("invalid"), 0600) != nil {
		t.Fatal("mutate fixture")
	}
	check("gateway", false)
	check("physical-reserved", false)
	ticket, r = uuid.New(), request()
	check("physical-reserved", true)
	check("physical-aborted", true)
	l = reopen()
	check("physical-aborted", true)
	check("physical-reserved", false)
	check("physical-published", false)
	check("gateway-key", false)
	// Multiple concurrent issuers cannot spend a single ticket twice.
	ticket = uuid.New()
	var wg sync.WaitGroup
	admitted := make(chan gatewayRequest, 10)
	for i := 0; i < 10; i++ {
		candidate := request()
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.check("physical-reserved", candidate, ticket) == nil {
				admitted <- candidate
			}
		}()
	}
	wg.Wait()
	close(admitted)
	if len(admitted) != 1 {
		t.Fatalf("admitted %d identities", len(admitted))
	}
	r = <-admitted
	check("physical-reserved", true)
	if os.Chmod(path, 0755) != nil {
		t.Fatal("mode")
	}
	check("physical-reserved", false)
	if os.Chmod(path, 0700) != nil {
		t.Fatal("mode")
	}
	victim := "hold-" + ticket.String()
	if l.root.Remove(victim) != nil || os.Symlink(filepath.Join(path, "binding-"+project.String()+"-"+r.spec.ID.String()), filepath.Join(path, victim)) != nil {
		t.Fatal("substituted ticket")
	}
	check("gateway-key", false)
}
func TestGatewayApprovalBinding(t *testing.T) {
	p := GatewayProfile{VaultID: "vault", ReceiptID: "receipt", Host: g.Host{DataRoot: strings.Repeat("a", 64)}}
	s, n, e := g.CheckedObject(g.ObjectSpec{ID: uuid.New(), ProjectID: uuid.New(), Environment: "development", Kind: "result", SHA256: strings.Repeat("a", 64), SizeBytes: 5})
	if e != nil {
		t.Fatal(e)
	}
	check := func(ok bool, purpose string, fields ...any) {
		t.Helper()
		raw, _ := json.Marshal(fields)
		if _, e := p.parse(sp.Request{Purpose: purpose, Subject: raw}); (e == nil) != ok {
			t.Fatal(purpose)
		}
	}
	check(true, "gateway", "put", s, p.Host)
	check(false, "gateway", "delete", s, p.Host)
	check(false, "gateway", "put", s, g.Host{})
	check(false, "gateway-key", "put", s, p.VaultID, "superso.functions.private-object/1")
	check(false, "gateway-key", "put", s, p.ReceiptID, "object-key")
	check(false, "gateway-key", "open", s, p.ReceiptID, "superso.functions.object-erasure/1")
	check(true, "gateway-key", "open", s, p.VaultID, "object-key")
	check(true, "physical-reserved", s, n)
	check(false, "physical-reserved", s, n-1)
	check(false, "physical-published", "", s)
	s.StorageKey = ""
	check(false, "gateway", "put", s, p.Host)
}
