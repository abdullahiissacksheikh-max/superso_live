package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	"testing"
	"time"
)

func TestIntake(t *testing.T) {
	c, r, input, result := testRoles(t)
	pub, secret, _ := ed25519.GenerateKey(nil)
	p := intakeConfig{Public: c, CoreUID: uint32(os.Geteuid()), Observer: pub}
	h, _ := json.Marshal(r)
	b := binary.BigEndian.AppendUint32(nil, uint32(len(h)))
	b = append(append(b, h...), input...)
	for _, bad := range [][]byte{b[:3], b[:len(b)-1], append(bytes.Clone(b), 0), {0xff, 0xff, 0xff, 0xff}} {
		if _, e := receive(bytes.NewReader(bad), p, t.TempDir()); e == nil {
			t.Fatal("invalid frame")
		}
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "private")
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	d, e := net.DialUnix("unix", nil, l.Addr().(*net.UnixAddr))
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	d.SetDeadline(time.Now().Add(5 * time.Second))
	server, e := l.AcceptUnix()
	if e != nil {
		t.Fatal(e)
	}
	go handle(server, p, dir, dir)
	if _, e := d.Write(b); e != nil {
		t.Fatal(e)
	}
	d.CloseWrite()
	job := filepath.Join(dir, "pending-"+digest(r))
	for i := 0; i < 100; i++ {
		if data, e := os.ReadFile(filepath.Join(job, "input")); e == nil && bytes.Equal(data, input) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, e = os.Stat(filepath.Join(job, "request.json")); e != nil {
		t.Fatal("no delivery")
	}
	now := time.Now().Unix()
	raw, _ := json.Marshal(result)
	s := sp.Statement{Deployment: c.Deployment.String(), Purpose: "artifact-review", Binding: digest(r.Identity), Issued: now, Expires: now + 10, Result: raw}
	signed, _ := json.Marshal(s)
	env := sp.Envelope{Statement: s, Signature: ed25519.Sign(secret, append([]byte(sp.Domain), signed...))}
	data, _ := json.Marshal(env)
	if !observed(p, r, data, now) || observed(p, r, data, now+10) {
		t.Fatal("expiry")
	}
	env.Signature[0] ^= 1
	other, _ := json.Marshal(env)
	if observed(p, r, other, now) {
		t.Fatal("forged observer")
	}
	if os.WriteFile(filepath.Join(dir, "artifact-review-"+s.Binding+".json"), data, 0400) != nil {
		t.Fatal("publish")
	}
	out, e := io.ReadAll(d)
	if e != nil || string(out) != digest(r)+"\n" {
		t.Fatal("delivery not acknowledged")
	}
	if _, e = os.Stat(job); !os.IsNotExist(e) {
		t.Fatal("retained request")
	}
}
