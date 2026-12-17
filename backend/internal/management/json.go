package management

import (
	"bytes"
	"encoding/json"
	"io"
)

// Reject duplicate keys before decoding. Go's usual decoder otherwise silently
// accepts substitutions which could make a displayed plan differ from a digest.
func decodeStrict(raw []byte, target any) error {
	if len(raw) > 1<<20 {
		return fault(413, "VALIDATION_FAILED")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var walk func(int) error
	walk = func(depth int) error {
		if depth > 64 {
			return fault(400, "VALIDATION_FAILED")
		}
		t, e := d.Token()
		if e != nil {
			return fault(400, "VALIDATION_FAILED")
		}
		switch v := t.(type) {
		case json.Delim:
			switch v {
			case '{':
				seen := map[string]bool{}
				for d.More() {
					k, e := d.Token()
					if e != nil {
						return fault(400, "VALIDATION_FAILED")
					}
					s, ok := k.(string)
					if !ok || seen[s] {
						return fault(400, "VALIDATION_FAILED")
					}
					seen[s] = true
					if e = walk(depth + 1); e != nil {
						return e
					}
				}
			case '[':
				for d.More() {
					if e := walk(depth + 1); e != nil {
						return e
					}
				}
			default:
				return fault(400, "VALIDATION_FAILED")
			}
			if _, e := d.Token(); e != nil {
				return fault(400, "VALIDATION_FAILED")
			}
		}
		return nil
	}
	if e := walk(0); e != nil {
		return e
	}
	if _, e := d.Token(); e != io.EOF {
		return fault(400, "VALIDATION_FAILED")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if e := decoder.Decode(target); e != nil {
		return fault(400, "VALIDATION_FAILED")
	}
	return nil
}

// DecodeJSON shares Core's strict decoding with resource adapters.
func DecodeJSON(raw []byte, target any) error { return decodeStrict(raw, target) }

// CanonicalJSON is the shared digest representation for exported state/baselines.
func CanonicalJSON(raw []byte) ([]byte, error) { return canonical(raw) }
