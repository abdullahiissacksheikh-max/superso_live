package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"strings"
	"testing"
)

func TestCall(t *testing.T) {
	for _, variant := range []string{"accepted", "denied", "foreign"} {
		a, b := net.Pipe()
		id := "eeeeeeee-aaaa-4444-8888-000000000001"
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer b.Close()
			var h [4]byte
			if _, e := io.ReadFull(b, h[:]); e != nil {
				t.Error(e)
				return
			}
			raw := make([]byte, binary.BigEndian.Uint32(h[:]))
			var op map[string]any
			if _, e := io.ReadFull(b, raw); e != nil || json.Unmarshal(raw, &op) != nil || len(op) != 4 || op["operation_id"] != id || op["action"] != "ai.chat" {
				t.Error("request")
				return
			}
			target := id
			if variant == "foreign" {
				target = "other"
			}
			reply, _ := json.Marshal(map[string]any{"operation_id": target, "ok": variant != "denied", "output": 42})
			binary.BigEndian.PutUint32(h[:], uint32(len(reply)))
			b.Write(h[:])
			b.Write(reply)
		}()
		call := newCaller(context.Background(), a)
		out, e := call(strings.ToUpper(id), "ai.chat", "ai/chat", map[string]any{})
		a.Close()
		<-done
		if (e == nil) != (variant == "accepted") || e == nil && string(out) != "42" {
			t.Fatal("scope")
		}
	}
}
