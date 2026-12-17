package guestbridge

import (
	"crypto/ed25519"
	"encoding/json"
	"io"
	"testing"
	"time"
)

func TestGuestPipes(t *testing.T) {
	a, b := pair(t)
	defer b.Close()
	p, e := pipeService(a)
	if e != nil {
		t.Fatal(e)
	}
	for _, channel := range []struct {
		r io.Reader
		w io.Writer
	}{{b, p.request}, {p.reply, b}} {
		if writeJSON(channel.w, "ok") != nil {
			t.Fatal("write")
		}
		raw, e := readOne(channel.r)
		if e != nil || string(raw) != `"ok"` {
			t.Fatal("read")
		}
	}
	done := make(chan struct{})
	go func() { p.close(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("shutdown")
	}
}
func TestPipeProfile(t *testing.T) {
	f := setup(t)
	for _, kind := range []string{"execution", "readiness"} {
		p := f.profile
		p.Schema = "superso.functions.guest-boot-profile/1"
		p.KeyID = "boot"
		p.NotBefore = time.Now().Add(-time.Hour)
		p.BrokerPipes = true
		p.Kind = kind
		raw, _ := json.Marshal(p)
		s := SignedBootProfile{raw, ed25519.Sign(f.key, append([]byte(bootDomain), raw...))}
		got, e := VerifyBootProfile(s, f.pub, time.Now())
		if (e == nil) != (kind == "execution") || e == nil && !got.BrokerPipes {
			t.Fatal(kind, e)
		}
	}
}
