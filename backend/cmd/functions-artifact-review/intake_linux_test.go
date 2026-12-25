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
	"superso.io/core/internal/modules/functions/artifactchain"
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

// Live defect (4d949dd): Complete re-reviews after the first receipt (60 s
// lifetime) expired. The intake must wait past the expired receipt and accept
// the fresh chain's verified envelope, which the supervisor must be able to
// publish under the same binding name (previously EEXIST: no acknowledgement).
func TestIntakeReReviewAfterReceiptExpiry(t *testing.T) {
	gid := uint32(os.Getgid())
	if gid == 0 {
		t.Skip("Publish refuses group 0 on purpose")
	}
	c, r, input, result := testRoles(t)
	pub, secret, _ := ed25519.GenerateKey(nil)
	p := intakeConfig{Public: c, CoreUID: uint32(os.Geteuid()), Observer: pub}
	raw, _ := json.Marshal(result)
	envelope := func(issued, expires int64) []byte {
		s := sp.Statement{Deployment: c.Deployment.String(), Purpose: "artifact-review", Binding: digest(r.Identity), Issued: issued, Expires: expires, Result: raw}
		signed, _ := json.Marshal(s)
		data, _ := json.Marshal(sp.Envelope{Statement: s, Signature: ed25519.Sign(secret, append([]byte(sp.Domain), signed...))})
		return data
	}
	dir, recordsDir := t.TempDir(), t.TempDir()
	records, _ := os.OpenRoot(recordsDir)
	proofs, _ := os.OpenRoot(dir)
	defer records.Close()
	defer proofs.Close()
	name := "artifact-review-" + digest(r.Identity) + ".json"
	now := time.Now().Unix()
	if e := artifactchain.Publish(records, proofs, name, envelope(now-70, now-10), gid); e != nil {
		t.Fatal(e)
	}
	h, _ := json.Marshal(r)
	b := binary.BigEndian.AppendUint32(nil, uint32(len(h)))
	b = append(append(b, h...), input...)
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(dir, "private"), Net: "unix"})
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
		if _, e := os.Stat(filepath.Join(job, "request.json")); e == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e := artifactchain.Publish(records, proofs, name, envelope(now, now+10), gid); e != nil {
		t.Fatal("fresh re-review receipt not published:", e)
	}
	if out, e := io.ReadAll(d); e != nil || string(out) != digest(r)+"\n" {
		t.Fatal("re-review not acknowledged")
	}
}
