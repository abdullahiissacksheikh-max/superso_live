package hostworker

import (
	"bytes"
	"golang.org/x/sys/unix"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

func localPair(t *testing.T) (*net.UnixConn, *net.UnixConn) {
	t.Helper()
	fd, e := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if e != nil {
		t.Fatal(e)
	}
	conv := func(i int) *net.UnixConn {
		f := os.NewFile(uintptr(i), "local-channel")
		c, e := net.FileConn(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { c.Close() })
		c.SetDeadline(time.Now().Add(time.Second))
		return c.(*net.UnixConn)
	}
	return conv(fd[0]), conv(fd[1])
}
func TestPrivateLauncherPassesOnlySocketAfterOneFrame(t *testing.T) {
	sender, receiver := localPair(t)
	left, right := localPair(t)
	if writeFrame(sender, "assignment") != nil || passSocket(sender, left) != nil {
		t.Fatal("send")
	}
	var line string
	if readFrame(receiver, &line) != nil || line != "assignment" {
		t.Fatal("lost framing")
	}
	c, e := takeSocket(receiver)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	if _, e = c.Write([]byte("ok")); e != nil || c.CloseWrite() != nil {
		t.Fatal("send failed")
	}
	got, e := io.ReadAll(right)
	if e != nil || string(got) != "ok" {
		t.Fatal("half close", e)
	}
}
func TestRejectTruncatedTicketAndNonSocket(t *testing.T) {
	for _, b := range [][]byte{{0, 0, 0, 0}, {0, 32, 0, 1}, {0, 0, 0, 3, 1}} {
		var v any
		if readFrame(bytes.NewReader(b), &v) == nil {
			t.Fatal("bad frame")
		}
	}
	a, b := localPair(t)
	f, e := os.Open(os.DevNull)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if _, _, e = a.WriteMsgUnix([]byte{1}, unix.UnixRights(int(f.Fd())), nil); e != nil {
		t.Fatal(e)
	}
	if c, e := takeSocket(b); e == nil || c != nil {
		t.Fatal("non socket")
	}
}
