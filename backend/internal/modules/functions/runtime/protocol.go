// Package runtime defines the trusted supervisor protocol. It cannot execute
// workloads: a separately qualified Linux/KVM supervisor is mandatory.
package runtime

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strconv"
	"unicode/utf8"
)

const Protocol = "superso.functions/1"
const MaxFrameBytes = 320 << 10
const MaxValueBytes = 256 << 10

var ErrProtocol = errors.New("invalid functions protocol frame")

// ValidateJSON rejects duplicate keys, trailing values, excessive nesting,
// malformed Unicode and nonfinite numbers before typed decoding.
func ValidateJSON(b []byte, max int) error {
	if len(b) == 0 || len(b) > max || !utf8.Valid(b) || !validUnicodeEscapes(b) {
		return ErrProtocol
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if err := value(d, 0); err != nil {
		return ErrProtocol
	}
	if _, err := d.Token(); err != io.EOF {
		return ErrProtocol
	}
	return nil
}

// encoding/json replaces lone surrogate escapes with U+FFFD. Protocol frames
// reject them instead, keeping the bytes' meaning unambiguous across adapters.
func validUnicodeEscapes(b []byte) bool {
	inString := false
	for i := 0; i < len(b); i++ {
		if b[i] == '"' {
			inString = !inString
			continue
		}
		if !inString || b[i] != '\\' {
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
		n, e := strconv.ParseUint(string(b[i+1:i+5]), 16, 16)
		if e != nil {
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
			low, e := strconv.ParseUint(string(b[i+3:i+7]), 16, 16)
			if e != nil || low < 0xdc00 || low > 0xdfff {
				return false
			}
			i += 6
		}
	}
	return true
}
func value(d *json.Decoder, depth int) error {
	if depth > 32 {
		return ErrProtocol
	}
	t, err := d.Token()
	if err != nil {
		return err
	}
	if n, ok := t.(json.Number); ok {
		f, err := n.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return ErrProtocol
		}
	}
	delim, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return err
			}
			s, ok := k.(string)
			if !ok || seen[s] {
				return ErrProtocol
			}
			seen[s] = true
			if err = value(d, depth+1); err != nil {
				return err
			}
		}
		t, err = d.Token()
		if err != nil || t != json.Delim('}') {
			return ErrProtocol
		}
	case '[':
		for d.More() {
			if err = value(d, depth+1); err != nil {
				return err
			}
		}
		t, err = d.Token()
		if err != nil || t != json.Delim(']') {
			return ErrProtocol
		}
	default:
		return ErrProtocol
	}
	return nil
}

// ReadFrame is for a single bounded control stream that the supervisor closes
// at deadline. A peer must close its write side after the one response; trailing
// bytes/frames are rejected. stdout and stderr never enter this authority channel.
func ReadFrame(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, ErrProtocol
	}
	n := binary.BigEndian.Uint32(header[:])
	if n == 0 || n > MaxFrameBytes {
		return nil, ErrProtocol
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return nil, ErrProtocol
	}
	var extra [1]byte
	if n, err := r.Read(extra[:]); n != 0 || err != io.EOF {
		return nil, ErrProtocol
	}
	if err := ValidateJSON(b, MaxFrameBytes); err != nil {
		return nil, err
	}
	return b, nil
}
func WriteFrame(w io.Writer, b []byte) error {
	if err := ValidateJSON(b, MaxFrameBytes); err != nil {
		return err
	}
	var header [4]byte
	// #nosec G115 -- frame length is bounded by MaxFrameBytes above
	binary.BigEndian.PutUint32(header[:], uint32(len(b)))
	if err := writeAll(w, header[:]); err != nil {
		return err
	}
	return writeAll(w, b)
}
func writeAll(w io.Writer, b []byte) error {
	for len(b) > 0 {
		n, err := w.Write(b)
		if err != nil {
			return err
		}
		if n <= 0 || n > len(b) {
			return io.ErrShortWrite
		}
		b = b[n:]
	}
	return nil
}
