package guestbridge

import (
	"io"
	"os"
	"sync"
)

// Pipe mode allows the Dart AOT template to use dart:io without FFI. Only
// unprivileged guest bytes cross these pipes. The host still authorizes frames.
type servicePipes struct {
	reply, request *os.File
	send, receive  *os.File
	conn           ControlConn
	wg             sync.WaitGroup
}

func pipeService(c ControlConn) (*servicePipes, error) {
	r, w, e := os.Pipe()
	if e != nil {
		return nil, ErrUnavailable
	}
	input, output, e := os.Pipe()
	if e != nil {
		r.Close()
		w.Close()
		return nil, ErrUnavailable
	}
	p := &servicePipes{reply: r, send: w, request: output, receive: input, conn: c}
	p.wg.Add(2)
	go func() { defer p.wg.Done(); defer w.Close(); _, _ = io.Copy(w, c) }()
	go func() { defer p.wg.Done(); defer c.CloseWrite(); _, _ = io.Copy(c, input) }()
	return p, nil
}
func (p *servicePipes) releaseChild() { p.reply.Close(); p.request.Close() }
func (p *servicePipes) close() {
	p.releaseChild()
	p.send.Close()
	p.receive.Close()
	p.conn.Close()
	p.wg.Wait()
}
