package api

import (
	"net"
	"testing"
	"time"
)

type pooledRelayConn struct {
	net.Conn
	readDone chan struct{}
}

func (c *pooledRelayConn) Close() error { return nil }
func (c *pooledRelayConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	if err != nil {
		close(c.readDone)
	}
	return n, err
}
func TestRelayJoinsBeforePoolRelease(t *testing.T) {
	for _, remoteClose := range []bool{true, false} {
		client, peer := net.Pipe()
		defer client.Close()
		defer peer.Close()
		up, server := net.Pipe()
		defer server.Close()
		c := &pooledRelayConn{client, make(chan struct{})}
		returned := make(chan struct{})
		go func() { relayDuplex(c, up); close(returned) }()
		if remoteClose {
			server.Close()
		} else {
			peer.Close()
		}
		select {
		case <-returned:
		case <-time.After(time.Second):
			t.Fatal("other direction still blocked")
		}
		select {
		case <-c.readDone:
		default:
			t.Fatal("read outlived pooled client")
		}
	}
}
