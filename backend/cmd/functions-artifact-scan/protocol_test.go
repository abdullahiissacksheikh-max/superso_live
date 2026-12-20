package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

type duplex struct {
	io.Reader
	io.Writer
}

func TestScannerProtocol(t *testing.T) {
	p := policy{Version: "ClamAV fixture"}
	for _, test := range []struct {
		reply       string
		version, ok bool
	}{
		{"ClamAV fixture\x00", true, true}, {"ClamAV other\x00", true, false},
		{"stream: OK\x00", false, true}, {"stream: OK", false, false}, {"stream: OK\x00extra", false, false},
		{"stream: test FOUND\x00", false, false}, {"stream: error ERROR\x00", false, false},
	} {
		var req bytes.Buffer
		var r io.Reader
		want := "zVERSION\x00"
		if !test.version {
			r = strings.NewReader("abc")
			want = "zINSTREAM\x00\x00\x00\x00\x03abc\x00\x00\x00\x00"
		}
		err := protocol(duplex{strings.NewReader(test.reply), &req}, p, r)
		if (err == nil) != test.ok || req.String() != want {
			t.Fatal("response or framing mismatch", test.reply)
		}
	}
}
