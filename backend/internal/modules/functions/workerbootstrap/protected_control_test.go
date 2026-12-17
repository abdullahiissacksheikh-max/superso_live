//go:build linux || darwin

package workerbootstrap

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/workerapi"
)

type addressOnlyListener struct {
	address *net.TCPAddr
	closed  int
}

func (l *addressOnlyListener) Addr() net.Addr          { return l.address }
func (*addressOnlyListener) Accept() (net.Conn, error) { panic("unexpected listener startup") }
func (l *addressOnlyListener) Close() error            { l.closed++; return nil }

type observedProtectedAuthority struct {
	calls  int
	target ControlTarget
	db     *sql.DB
}

func (a *observedProtectedAuthority) CheckProtectedWorkerControl(_ context.Context, db *sql.DB, target ControlTarget) error {
	a.calls++
	a.db = db
	a.target = target
	return errors.New("activation denied")
}

func TestProtectedControlRefusesWrongListenerBeforeActivation(t *testing.T) {
	target := ControlTarget{Address: netip.MustParseAddrPort("127.0.0.1:19001"), Stage: "development", ConfigSHA256: strings.Repeat("a", 64)}
	authority := new(observedProtectedAuthority)
	db := new(sql.DB)
	control := &ProtectedControl{control: &Control{state: &controlState{db: db, authority: boundAuthority{guard: authority, target: target}}}, target: target}
	for _, address := range []*net.TCPAddr{
		net.TCPAddrFromAddrPort(netip.MustParseAddrPort("127.0.0.1:19002")),
		{IP: net.IP{127, 0, 0, 1}, Port: 19001 + 65536},
		{IP: net.IP{127, 0, 0, 1}, Port: 19001, Zone: "bad"},
	} {
		listener := &addressOnlyListener{address: address}
		if control.Run(context.Background(), listener, time.Second) != workerapi.ErrUnavailable || listener.closed != 1 || authority.calls != 0 {
			t.Fatal("unexpected authority evaluation for unselected listener")
		}
	}
	exact := &addressOnlyListener{address: net.TCPAddrFromAddrPort(target.Address)}
	if control.Run(context.Background(), exact, time.Second) != workerapi.ErrUnavailable || exact.closed != 1 ||
		authority.calls != 1 || authority.target != target || authority.db != db {
		t.Fatal("expected exact target and DB to reach denying authority")
	}
}
func TestProtectedControlRequiresExplicitAuthority(t *testing.T) {
	candidate := strings.Repeat("b", 64)
	deps := ControlInputs{DB: new(sql.DB)}
	guard := new(observedProtectedAuthority)
	if !validProtectedInputs(candidate, guard, deps) {
		t.Fatal("synthetic baseline invalid")
	}
	if validProtectedInputs(candidate, nil, deps) {
		t.Fatal("missing guard accepted")
	}
	var missing *observedProtectedAuthority
	if validProtectedInputs(candidate, missing, deps) {
		t.Fatal("typed nil guard accepted")
	}
	deps.ActiveReplayKey = "unprotected"
	if validProtectedInputs(candidate, guard, deps) {
		t.Fatal("unprotected override accepted")
	}
}
