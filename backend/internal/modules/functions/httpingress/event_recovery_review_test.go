package httpingress

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestRecoverySignedEventCanonicalEnvelopeAndDetachedType(t *testing.T) {
	raw := []byte(` { "event_type":"\u2028", "data":{"small":1e-10,"n":-0,"big":9007199254740993,"amp":"<&>"} } `)
	want := []byte(`{"data":{"amp":"\u003c\u0026\u003e","big":9007199254740993,"n":-0,"small":1e-10},"event_type":"\u2028"}`)
	out, err := MapSignedEvent(raw)
	if err != nil || out.EventType != "\u2028" || !bytes.Equal(out.Input, want) {
		t.Fatal("full canonical event envelope or number spelling changed", err)
	}
	clear(raw)
	if out.EventType != "\u2028" || !bytes.Equal(out.Input, want) {
		t.Fatal("event type or input aliases caller bytes")
	}
	// Escaped property spellings are JSON semantics; authentication must still
	// cover the distinct raw body before this pure mapping helper is called.
	other, err := MapSignedEvent([]byte(`{"\u0064ata":{"amp":"\u003c\u0026\u003e","big":9007199254740993,"n":-0,"small":1e-10},"event_type":"\u2028"}`))
	if err != nil || !bytes.Equal(other.Input, want) {
		t.Fatal("equivalent valid JSON did not map consistently", err)
	}
	clear(out.Input)
	if !bytes.Equal(other.Input, want) {
		t.Fatal("mapped calls share mutable output")
	}
}

func TestRecoverySignedEventRejectsCanonicalEscapeAmplification(t *testing.T) {
	// The raw envelope and raw data each fit their limits, but default JSON
	// escaping expands this input beyond the complete canonical input cap.
	raw := []byte(`{"event_type":"tick","data":"` + strings.Repeat("&", 45000) + `"}`)
	out, err := MapSignedEvent(raw)
	if !errors.Is(err, ErrInvalid) || len(out.Input) != 0 || out.EventType != "" {
		t.Fatal("canonical escape expansion released an oversized/partial input")
	}
}
