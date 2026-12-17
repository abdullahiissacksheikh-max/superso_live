package httpingress

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func TestSignedEventInputClosedSchema(t *testing.T) {
	for name, raw := range map[string]string{
		"empty": "", "null": "null", "array": "[]", "missing_type": `{"data":null}`,
		"missing_data": `{"event_type":"tick"}`, "null_type": `{"event_type":null,"data":null}`,
		"number_type": `{"event_type":1,"data":null}`, "wrong_case": `{"EVENT_TYPE":"tick","data":null}`,
		"extra":             `{"event_type":"tick","data":null,"other":1}`,
		"duplicate":         `{"event_type":"tick","data":null,"data":1}`,
		"escaped_duplicate": `{"event_type":"tick","data":null,"\u0064ata":1}`,
		"nested_duplicate":  `{"event_type":"tick","data":{"a":1,"a":2}}`,
		"trailing":          `{"event_type":"tick","data":null} null`,
		"nonfinite":         `{"event_type":"tick","data":1e400}`,
		"bad_unicode":       `{"event_type":"\ud800","data":null}`,
		"bad_utf8":          "{\"event_type\":\"\xff\",\"data\":null}",
	} {
		t.Run(name, func(t *testing.T) {
			out, err := MapSignedEvent([]byte(raw))
			if !errors.Is(err, ErrInvalid) || len(out.Input) != 0 || out.EventType != "" {
				t.Fatal("invalid envelope returned data")
			}
		})
	}
}

func TestSignedEventInputValuesAndPrecision(t *testing.T) {
	for _, value := range []string{"null", "true", `"text"`, "9007199254740993", "1e0", `[null,1]`, `{"z":0,"a":9007199254740993}`} {
		raw := []byte(`{"event_type":"tick","data":` + value + `}`)
		out, err := MapSignedEvent(raw)
		if err != nil || out.EventType != "tick" || !bytes.Contains(out.Input, []byte("tick")) {
			t.Fatal("valid envelope rejected")
		}
		if strings.Contains(value, "9007199254740993") && !bytes.Contains(out.Input, []byte("9007199254740993")) {
			t.Fatal("integer precision changed")
		}
		if value == "1e0" && !bytes.Contains(out.Input, []byte("1e0")) {
			t.Fatal("number spelling changed")
		}
		before := append([]byte(nil), out.Input...)
		clear(raw)
		if !bytes.Equal(before, out.Input) {
			t.Fatal("input aliases original body")
		}
	}
	// The canonical schema has maxLength but no minLength: empty is valid.
	if _, err := MapSignedEvent([]byte(`{"event_type":"","data":null}`)); err != nil {
		t.Fatal("schema-valid empty event type rejected")
	}
}

func TestSignedEventInputUnicodeLength(t *testing.T) {
	for _, n := range []int{100, 101} {
		raw, _ := json.Marshal(map[string]any{"event_type": strings.Repeat("🙂", n), "data": nil})
		_, err := MapSignedEvent(raw)
		if (err == nil) != (n == 100) {
			t.Fatal("event type character bound differs from schema")
		}
	}
}

func TestSignedEventInputIndependentByteBounds(t *testing.T) {
	base := []byte(`{"event_type":"","data":""}`)
	for _, extra := range []int{0, 1} {
		raw := []byte(`{"event_type":"","data":"` + strings.Repeat("a", fnruntime.MaxValueBytes-len(base)+extra) + `"}`)
		out, err := MapSignedEvent(raw)
		if (err == nil) != (extra == 0) || extra == 0 && len(out.Input) != fnruntime.MaxValueBytes {
			t.Fatal("complete input byte bound changed")
		}
	}
	for _, extra := range []int{0, 1} {
		raw := append(append([]byte(nil), base...), bytes.Repeat([]byte(" "), MaxEventEnvelopeBytes-len(base)+extra)...)
		_, err := MapSignedEvent(raw)
		if (err == nil) != (extra == 0) {
			t.Fatal("raw envelope byte bound changed")
		}
	}
	// Whitespace inside the data value still counts toward its own raw cap.
	raw := []byte(`{"event_type":"","data":[` + strings.Repeat(" ", fnruntime.MaxValueBytes) + `]}`)
	if _, err := MapSignedEvent(raw); !errors.Is(err, ErrInvalid) {
		t.Fatal("oversized data value accepted")
	}
}

func TestSignedEventInputDepth(t *testing.T) {
	for _, n := range []int{31, 32} {
		raw := []byte(`{"event_type":"tick","data":` + strings.Repeat("[", n) + `null` + strings.Repeat("]", n) + `}`)
		_, err := MapSignedEvent(raw)
		if (err == nil) != (n == 31) {
			t.Fatal("full-envelope depth bound changed")
		}
	}
}
