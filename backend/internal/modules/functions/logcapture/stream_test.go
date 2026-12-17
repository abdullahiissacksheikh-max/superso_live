package logcapture

import (
	"superso.io/core/internal/modules/functions/logpolicy"
	"testing"
)

func TestStreamRedactsEveryByteSplitAndUTF8Boundary(t *testing.T) {
	input := []byte("prefix🙂 PASSWORD 秘密 suffix\n")
	for split := 0; split <= len(input); split++ {
		p, e := logpolicy.NewLiteralMatcher([][]byte{[]byte("PASSWORD"), []byte("秘密")})
		if e != nil {
			t.Fatal(e)
		}
		s := stream{policy: p}
		if s.feed(input[:split], false) != nil || s.feed(input[split:], false) != nil || s.feed(nil, true) != nil {
			t.Fatal("split failed", split)
		}
		if string(s.output) != "prefix🙂   suffix\n" || p.Validate(s.output) != nil {
			t.Fatal("split leaked or changed retained content", split)
		}
		s.destroy()
		p.Destroy()
	}
}
func TestStreamDoesNotInventReplacementSafety(t *testing.T) {
	p, e := logpolicy.NewLiteralMatcher([][]byte{[]byte("abc"), []byte("X")})
	if e != nil {
		t.Fatal(e)
	}
	defer p.Destroy()
	s := stream{policy: p}
	defer s.destroy()
	if s.feed([]byte("abXc"), true) != nil {
		t.Fatal("scanner")
	}
	if p.Validate(s.output) == nil {
		t.Fatal("removing one secret created another without rescan denial")
	}
}
func TestStreamHoldsIncompleteUTF8AndRejectsInvalidFinalTail(t *testing.T) {
	p, e := logpolicy.NewLiteralMatcher(nil)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Destroy()
	s := stream{policy: p}
	defer s.destroy()
	if s.feed([]byte{0xf0, 0x9f}, false) != nil || len(s.output) != 0 {
		t.Fatal("partial UTF8 emitted")
	}
	if s.feed(nil, true) == nil {
		t.Fatal("invalid final tail accepted")
	}
}
