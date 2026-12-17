package workerconfig

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
	"unicode/utf8"
)

// Decode checks the approved pool-worker-plan/1 disabled declaration. The byte
// bound precedes all scanning and decoding. Errors do not contain input values.
func Decode(input []byte) (Plan, error) {
	if len(input) == 0 || len(input) > MaxBytes {
		return Plan{}, invalid("input size")
	}
	if !utf8.Valid(input) || !validEscapes(input) {
		return Plan{}, invalid("unicode encoding")
	}
	d := json.NewDecoder(bytes.NewReader(input))
	d.UseNumber()
	v, err := value(d, 1)
	if err != nil {
		return Plan{}, err
	}
	if _, err = d.Token(); err != io.EOF {
		return Plan{}, invalid("trailing data")
	}
	m, ok := v.(map[string]any)
	if !ok {
		return Plan{}, invalid("root object")
	}
	return validate(m)
}

func value(d *json.Decoder, depth int) (any, error) {
	if depth > 4 {
		return nil, invalid("nesting depth")
	}
	t, err := d.Token()
	if err != nil {
		return nil, invalid("JSON syntax")
	}
	if t == nil {
		return nil, invalid("null value")
	}
	if delim, ok := t.(json.Delim); ok {
		switch delim {
		case '{':
			m := make(map[string]any)
			for d.More() {
				k, err := d.Token()
				if err != nil {
					return nil, invalid("JSON syntax")
				}
				s, ok := k.(string)
				if !ok {
					return nil, invalid("object key")
				}
				if _, exists := m[s]; exists {
					return nil, invalid("duplicate key")
				}
				x, err := value(d, depth+1)
				if err != nil {
					return nil, err
				}
				m[s] = x
			}
			end, err := d.Token()
			if err != nil || end != json.Delim('}') {
				return nil, invalid("JSON syntax")
			}
			return m, nil
		case '[':
			a := make([]any, 0)
			for d.More() {
				if len(a) >= 64 {
					return nil, invalid("array length")
				}
				x, err := value(d, depth+1)
				if err != nil {
					return nil, err
				}
				a = append(a, x)
			}
			end, err := d.Token()
			if err != nil || end != json.Delim(']') {
				return nil, invalid("JSON syntax")
			}
			return a, nil
		default:
			return nil, invalid("JSON syntax")
		}
	}
	return t, nil
}

// encoding/json replaces invalid UTF-16 escapes with U+FFFD. Reject those
// encodings before decoding instead of silently repairing the declaration.
func validEscapes(b []byte) bool {
	in := false
	for i := 0; i < len(b); i++ {
		if b[i] == '"' {
			in = !in
			continue
		}
		if !in || b[i] != '\\' {
			continue
		}
		i++
		if i >= len(b) {
			return false
		}
		if b[i] != 'u' {
			continue
		}
		if i+4 >= len(b) {
			return false
		}
		n, err := strconv.ParseUint(string(b[i+1:i+5]), 16, 16)
		if err != nil {
			return false
		}
		i += 4
		if n >= 0xdc00 && n <= 0xdfff {
			return false
		}
		if n >= 0xd800 && n <= 0xdbff {
			if i+6 >= len(b) || b[i+1] != '\\' || b[i+2] != 'u' {
				return false
			}
			low, err := strconv.ParseUint(string(b[i+3:i+7]), 16, 16)
			if err != nil || low < 0xdc00 || low > 0xdfff {
				return false
			}
			i += 6
		}
	}
	return true
}
