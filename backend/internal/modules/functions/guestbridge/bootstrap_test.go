package guestbridge

import (
	"context"
	"github.com/google/uuid"
	"os"
	"testing"
	"time"
)

type provision struct {
	serviceFixture
	m      *Material
	called bool
}

func (p *provision) ResolveGuest(context.Context, Binding) (*Material, error) {
	p.called = true
	return p.m, nil
}
func TestBootstrap(t *testing.T) {
	for _, test := range []string{"ok", "revoked", "nonce", "version", "duplicate", "build"} {
		t.Run(test, func(t *testing.T) {
			b := setup(t).a.Binding
			s := Settings{map[string]string{"MODE": "fixture"}, map[string]uuid.UUID{"TEST": uuid.New()}}
			b.SettingsSHA256, _ = s.Digest()
			data := []byte("test-only")
			p := &provision{m: &Material{s, map[string][]byte{"TEST": data}, b.Nonce}}
			g := &guard{}
			if test == "version" {
				s.Versions["TEST"] = uuid.New()
			}
			if test == "revoked" {
				g.denyAt = 2
			}
			if test == "build" {
				b.Kind = "build"
			}
			h := Host{Broker: p, Guard: g}
			a, c := pair(t)
			defer c.Close()
			done := make(chan struct{})
			go func(b Binding) { defer close(done); h.serveBroker(context.Background(), a, b) }(b)
			root, e := os.OpenRoot(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer root.Close()
			if e = root.Mkdir("secrets", 0700); e != nil {
				t.Fatal(e)
			}
			if test == "duplicate" {
				if root.WriteFile("variables.json", nil, 0600) != nil {
					t.Fatal("fixture")
				}
			}
			if test == "nonce" {
				b.Nonce = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
				if b.Nonce == p.m.Nonce {
					b.Nonce = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
				}
			}
			e = receiveSettings(c, b, root)
			c.Close()
			<-done
			if (e == nil) != (test == "ok") {
				t.Fatal("release status", e)
			}
			if p.called && data[0] != 0 {
				t.Fatal("buffer retained")
			}
			if (test == "nonce" || test == "build") && p.called {
				t.Fatal("early resolution")
			}
			info, err := root.Stat("secrets/TEST")
			if test == "ok" {
				if err != nil || info.Mode().Perm() != 0400 || info.Size() != 9 {
					t.Fatal("file")
				}
			} else if err == nil {
				t.Fatal("unexpected file")
			}
		})
	}
}
func TestStalledBootstrap(t *testing.T) {
	for _, deadline := range []bool{true, false} {
		b := setup(t).a.Binding
		ctx, cancel := context.WithCancel(context.Background())
		a, c := pair(t)
		if deadline {
			b.Deadline = time.Now().Add(300 * time.Millisecond)
		}
		done := make(chan error, 1)
		go func() { done <- boundedSettings(ctx, c, b, nil) }()
		if _, err := readOne(a); err != nil {
			t.Fatal(err)
		}
		if !deadline {
			cancel()
		}
		select {
		case e := <-done:
			if e == nil {
				t.Fatal("released")
			}
		case <-time.After(2 * time.Second):
			t.Error("unbounded read")
		}
		cancel()
		a.Close()
		c.Close()
	}
}
