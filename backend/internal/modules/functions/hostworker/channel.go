package hostworker

import (
	"encoding/binary"
	"encoding/json"
	"golang.org/x/sys/unix"
	"io"
	"net"
	"os"
)

// Bounded frames keep the following file descriptor or binary drive outside
// the JSON decoder's read-ahead. A framing error retires the session.
func writeFrame(w io.Writer, v any) error {
	raw, e := json.Marshal(v)
	if e != nil || len(raw) > 2<<20 {
		return denied
	}
	defer clear(raw)
	if binary.Write(w, binary.BigEndian, uint32(len(raw))) != nil {
		return denied
	}
	n, e := w.Write(raw)
	if e != nil || n != len(raw) {
		return denied
	}
	return nil
}
func readFrame(r io.Reader, v any) error {
	var length uint32
	if binary.Read(r, binary.BigEndian, &length) != nil || length < 1 || length > 2<<20 {
		return denied
	}
	raw := make([]byte, length)
	defer clear(raw)
	if _, e := io.ReadFull(r, raw); e != nil || json.Unmarshal(raw, v) != nil {
		return denied
	}
	return nil
}

func passSocket(control *net.UnixConn, c net.Conn) error {
	defer c.Close()
	u, ok := c.(*net.UnixConn)
	if !ok {
		return denied
	}
	f, e := u.File()
	if e != nil {
		return denied
	}
	defer f.Close()
	rights := unix.UnixRights(int(f.Fd()))
	n, m, e := control.WriteMsgUnix([]byte{1}, rights, nil)
	if e != nil || n != 1 || m != len(rights) {
		return denied
	}
	return nil
}
func takeSocket(control *net.UnixConn) (*net.UnixConn, error) {
	var b [1]byte
	raw := make([]byte, unix.CmsgSpace(4))
	n, m, flags, _, e := control.ReadMsgUnix(b[:], raw)
	if e != nil {
		return nil, denied
	}
	msgs, e := unix.ParseSocketControlMessage(raw[:m])
	if e != nil {
		return nil, denied
	}
	var files []*os.File
	defer func() {
		for _, f := range files {
			f.Close()
		}
	}()
	for i := range msgs {
		fds, e := unix.ParseUnixRights(&msgs[i])
		if e != nil {
			return nil, denied
		}
		for _, fd := range fds {
			unix.CloseOnExec(fd)
			files = append(files, os.NewFile(uintptr(fd), "guest-channel"))
		}
	}
	if n != 1 || b[0] != 1 || flags&unix.MSG_CTRUNC != 0 || len(files) != 1 {
		return nil, denied
	}
	c, e := net.FileConn(files[0])
	if e != nil {
		return nil, denied
	}
	u, ok := c.(*net.UnixConn)
	if !ok {
		c.Close()
		return nil, denied
	}
	return u, nil
}
