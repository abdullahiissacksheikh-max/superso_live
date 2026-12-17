package guestbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"testing"
	"time"

	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

type assignmentMemoryConn struct {
	input  *bytes.Reader
	output bytes.Buffer
}

func (c *assignmentMemoryConn) Read(p []byte) (int, error)     { return c.input.Read(p) }
func (c *assignmentMemoryConn) Write(p []byte) (int, error)    { return c.output.Write(p) }
func (*assignmentMemoryConn) Close() error                     { return nil }
func (*assignmentMemoryConn) CloseWrite() error                { return nil }
func (*assignmentMemoryConn) LocalAddr() net.Addr              { return nil }
func (*assignmentMemoryConn) RemoteAddr() net.Addr             { return nil }
func (*assignmentMemoryConn) SetDeadline(time.Time) error      { return nil }
func (*assignmentMemoryConn) SetReadDeadline(time.Time) error  { return nil }
func (*assignmentMemoryConn) SetWriteDeadline(time.Time) error { return nil }

type assignmentOriginalObserver struct {
	original []byte
	calls    int
}

func (*assignmentOriginalObserver) run(context.Context, Assignment, io.Writer, io.Writer) ([]byte, error) {
	return nil, ErrUnavailable
}
func (r *assignmentOriginalObserver) runOriginal(_ context.Context, _ Assignment, raw []byte, _, _ io.Writer) ([]byte, error) {
	r.original = bytes.Clone(raw)
	r.calls++
	return []byte(`{"protocol":"superso.functions/1","error":{"code":"USER_ERROR","message":"Synthetic bytes only"}}`), nil
}
func TestBuilderServePreservesOriginalSignedEnvelopeBytesWithoutExecuting(t *testing.T) {
	f, _ := buildFixture(t)
	raw, _ := json.Marshal(f.s)
	// Outer whitespace is not signed. Re-indenting the payload would change its
	// signed bytes and correctly invalidate the signature.
	raw = append(append([]byte(" \n"), raw...), '\n')
	var input bytes.Buffer
	if e := fnruntime.WriteFrame(&input, raw); e != nil {
		t.Fatal(e)
	}
	c := &assignmentMemoryConn{input: bytes.NewReader(input.Bytes())}
	r := &assignmentOriginalObserver{}
	if e := serve(context.Background(), c, f.profile, r); e != nil {
		t.Fatal(e)
	}
	if r.calls != 1 || !bytes.Equal(r.original, raw) {
		t.Fatal("original signed bytes were replaced or omitted")
	}
	if _, e := VerifyBuilderAssignment(r.original, f.a.Request, f.profile, time.Now()); e != nil {
		t.Fatal(e)
	}
	if _, e := VerifyBuilderAssignment(bytes.Repeat([]byte{'x'}, MaxBuilderAssignmentBytes+1), f.a.Request, f.profile, time.Now()); e == nil {
		t.Fatal("unbounded envelope accepted")
	}
}
