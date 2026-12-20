package supervisorproof

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPeerBeforePayload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "review")
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	for _, mode := range []string{"wrong-uid", "wrong-ack", "valid"} {
		uid := uint32(os.Geteuid())
		if mode == "wrong-uid" {
			uid++
		}
		r := ReviewRequest{Schema: ReviewProtocol, SourceBytes: 2}
		r.Identity.Deadline = time.Now().UTC().Add(4 * time.Second)
		r.Identity.SizeBytes = 4
		done := make(chan error, 1)
		go func() { done <- dispatchReview(context.Background(), path, uid, r, bytes.NewBufferString("123456")) }()
		c, e := l.AcceptUnix()
		if e != nil {
			t.Fatal(e)
		}
		c.SetDeadline(time.Now().Add(5 * time.Second))
		got, e := io.ReadAll(c)
		if e != nil {
			t.Fatal(e)
		}
		if mode == "wrong-uid" {
			if len(got) != 0 {
				t.Fatal("source disclosure")
			}
		} else {
			b, _ := json.Marshal(r)
			if len(got) < 4 || int(binary.BigEndian.Uint32(got)) != len(b) || !bytes.Equal(got[4:], append(b, []byte("123456")...)) {
				t.Fatal("frame")
			}
			ack, _ := digest(r)
			if mode == "wrong-ack" {
				ack += "x"
			}
			io.WriteString(c, ack+"\n")
		}
		c.Close()
		if (<-done == nil) != (mode == "valid") {
			t.Fatal(mode)
		}
	}
}
