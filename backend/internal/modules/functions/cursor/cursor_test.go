package cursor

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestSignedPaginationIntegrity(t *testing.T) {
	s, e := New(bytes.Repeat([]byte{1}, 32))
	if e != nil {
		t.Fatal(e)
	}
	token, e := s.Seal([]byte(`{"boundary":"trusted"}`))
	if e != nil {
		t.Fatal(e)
	}
	out, e := s.Open(token)
	if e != nil || string(out) != `{"boundary":"trusted"}` {
		t.Fatal(e)
	}
	other, _ := New(bytes.Repeat([]byte{2}, 32))
	for _, v := range []string{token + "x", strings.Replace(token, ".", ".A", 1), "eyJmb3JnZWQiOnRydWV9." + strings.Split(token, ".")[1]} {
		if _, e := s.Open(v); e == nil {
			t.Fatal("forgery accepted")
		}
	}
	if _, e := other.Open(token); e == nil {
		t.Fatal("crossstage key accepted")
	}
	if _, e := ((*Signer)(nil)).Seal([]byte("x")); !errors.Is(e, ErrUnavailable) {
		t.Fatal("missing signer allowed")
	}
}
