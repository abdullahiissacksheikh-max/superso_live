package logcapture

import (
	"bytes"
	"testing"
)

func TestFilterBoundaries(t *testing.T) {
	pattern := bytes.Repeat([]byte{'x'}, 16384)
	f, e := NewFilter([][]byte{pattern})
	if e != nil {
		t.Fatal(e)
	}
	prefix := bytes.Repeat([]byte{'z'}, 64000)
	raw := append(bytes.Clone(prefix), pattern...)
	raw = append(raw, []byte("✨\n")...)
	clear(pattern)
	var output bytes.Buffer
	send := func(v []byte) error {
		if len(v) > 65536 || bytes.Contains(v, []byte{'x'}) {
			t.Fatal("unsafe chunk")
		}
		output.Write(v)
		return nil
	}
	for len(raw) > 0 {
		n := min(len(raw), 1701)
		if f.Feed(raw[:n], false, send) != nil {
			t.Fatal("feed")
		}
		raw = raw[n:]
	}
	if f.Feed(nil, true, send) != nil || !bytes.Equal(output.Bytes(), append(prefix, []byte("✨\n")...)) {
		t.Fatal("boundary")
	}
	if f.Feed(nil, true, send) == nil {
		t.Fatal("reuse")
	}
}
func TestFilterRescansAndLimits(t *testing.T) {
	send := func([]byte) error { t.Fatal("unsafe publication"); return nil }
	for _, raw := range [][]byte{[]byte("abREMOVEcd"), []byte("ending-ab"), bytes.Repeat([]byte{'z'}, 65537)} {
		f, e := NewFilter([][]byte{[]byte("REMOVE"), []byte("abcd")})
		if e != nil {
			t.Fatal(e)
		}
		if f.Feed(raw, false, send) == nil && f.Feed(nil, true, send) == nil {
			t.Fatal("expected rejection")
		}
	}
}
